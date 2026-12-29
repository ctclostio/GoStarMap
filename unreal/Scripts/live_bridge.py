"""Live Go -> Unreal Engine 5.8 ephemeris bridge.

Usage inside Unreal Editor 5.8 Python console:
    import sys; sys.path.append(r"x:/Sandbox/GoStarMap/unreal/Scripts")
    import live_bridge
    live_bridge.start(speed_days_per_sec=1.0, mode="nbody", light_time=True)
    # live_bridge.set_time_scale(30.0)
    # live_bridge.set_mode("kepler")
    # live_bridge.jump_to_jd(2451545.0)
    # live_bridge.focus("Saturn")
    # live_bridge.stop()

Never disables or locks the user's mouse cursor.
"""
import json
import math
import subprocess
import time
import urllib.request
from pathlib import Path

import unreal

KM_TO_UE = 0.01  # 100 km = 1 UE cm (true 1:1 uniform scale across the entire Solar System)
AU_KM = 149597870.7
AU_TO_UE = AU_KM * KM_TO_UE  # 1,495,978.707 UE cm (~14.96 km per AU)
J2000_JD = 2451545.0

SERVER_EXE = Path(r"x:\Sandbox\GoStarMap\cmd\ephemeris-server\ephemeris-server.exe")
SERVER_URL = "http://127.0.0.1:18420"

_state = {
    "proc": None,
    "tick_handle": None,
    "sim_jd": J2000_JD + 9860.0,  # ~late Dec 2026
    "speed_days_per_sec": 0.0,
    "mode": "nbody",
    "light_time": True,
    "paused": False,
    "last_poll": 0.0,
    "poll_interval": 0.05,  # 20 Hz ephemeris updates
    "actors": {},
    "sun_light": None,
    "focus_body": "Earth",
}


def ecl_to_ue(pos_au):
    """Right-handed J2000 ecliptic (AU) -> Left-handed UE Z-up (cm)."""
    return unreal.Vector(
        float(pos_au[0]) * AU_TO_UE,
        float(-pos_au[1]) * AU_TO_UE,
        float(pos_au[2]) * AU_TO_UE,
    )


def ensure_server():
    try:
        with urllib.request.urlopen(f"{SERVER_URL}/health", timeout=0.5) as resp:
            if resp.status == 200:
                return True
    except Exception:
        pass
    if SERVER_EXE.exists() and _state["proc"] is None:
        _state["proc"] = subprocess.Popen(
            [str(SERVER_EXE), "--addr", "127.0.0.1:18420"],
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
            creationflags=getattr(subprocess, "CREATE_NO_WINDOW", 0),
        )
        for _ in range(30):
            time.sleep(0.1)
            try:
                with urllib.request.urlopen(f"{SERVER_URL}/health", timeout=0.5) as resp:
                    if resp.status == 200:
                        return True
            except Exception:
                continue
    return False


def fetch_json(path):
    with urllib.request.urlopen(f"{SERVER_URL}{path}", timeout=2.0) as resp:
        return json.loads(resp.read().decode("utf-8"))


def _index_actors():
    eas = unreal.get_editor_subsystem(unreal.EditorActorSubsystem)
    _state["actors"] = {}
    _state["sun_light"] = None
    for act in eas.get_all_level_actors():
        label = act.get_actor_label()
        if label.startswith("Body_"):
            _state["actors"][label[5:]] = act
        elif label == "SunKeyLight":
            _state["sun_light"] = act


def apply_state(data):
    if not _state["actors"]:
        _index_actors()
    sun_pos = unreal.Vector(0, 0, 0)
    for b in data.get("bodies", []):
        name = b["name"]
        pos_ue = ecl_to_ue(b["pos_au"])
        if name == "Sun":
            sun_pos = pos_ue
        act = _state["actors"].get(name)
        if act is not None:
            act.set_actor_location(pos_ue, False, False)
            # Axial obliquity (Roll around X) + sidereal spin (Yaw around tilted Z)
            rot = unreal.Rotator(roll=float(b["obliquity_deg"]), pitch=0.0, yaw=float(-b["rotation_deg"]))
            act.set_actor_rotation(rot, False)

    # Orient SunKeyLight toward the currently focused body with true 1/r^2 irradiance scaling.
    light = _state["sun_light"]
    focus_name = _state["focus_body"]
    if light is not None:
        focus_act = _state["actors"].get(focus_name)
        if focus_act is not None and focus_name != "Sun":
            fpos = focus_act.get_actor_location()
            direction = fpos - sun_pos
            dist_au = max(direction.length() / AU_TO_UE, 0.1)
            light.set_actor_rotation(unreal.MathLibrary.make_rot_from_x(direction), False)
            lc = light.get_component_by_class(unreal.DirectionalLightComponent)
            if lc is not None:
                # Real angular diameter of the Sun as seen from dist_au (~0.53 deg at 1 AU)
                lc.set_editor_property("light_source_angle", max(0.01, min(10.0, 0.533 / dist_au)))
                # Scale relative to 1 AU (base 10 lux for clear dynamic range with Auto-Exposure)
                lc.set_editor_property("intensity", float(10.0 / (dist_au * dist_au)))


def _on_tick(delta_time):
    now = time.monotonic()
    if not _state["paused"]:
        _state["sim_jd"] += float(delta_time) * float(_state["speed_days_per_sec"])
    if now - _state["last_poll"] < _state["poll_interval"]:
        return
    _state["last_poll"] = now
    try:
        lt = "1" if _state["light_time"] else "0"
        data = fetch_json(f"/state?jd={_state['sim_jd']:.8f}&mode={_state['mode']}&lighttime={lt}")
        apply_state(data)
    except Exception as exc:
        unreal.log_warning(f"GoStarMap live_bridge poll failed: {exc}")


def start(speed_days_per_sec=1.0, mode="nbody", light_time=True, start_jd=None):
    if not ensure_server():
        raise RuntimeError(f"Could not start or reach {SERVER_EXE} at {SERVER_URL}")
    if start_jd is not None:
        _state["sim_jd"] = float(start_jd)
    else:
        health = fetch_json("/health")
        _state["sim_jd"] = float(health["now_jd"])
    _state["speed_days_per_sec"] = float(speed_days_per_sec)
    _state["mode"] = mode
    _state["light_time"] = bool(light_time)
    _state["paused"] = False
    _index_actors()
    stop_tick_only()
    _state["tick_handle"] = unreal.register_slate_post_tick_callback(_on_tick)
    unreal.log(f"GoStarMap live_bridge started (mode={mode}, speed={speed_days_per_sec} d/s, light_time={light_time})")


def stop_tick_only():
    if _state["tick_handle"] is not None:
        unreal.unregister_slate_post_tick_callback(_state["tick_handle"])
        _state["tick_handle"] = None


def stop():
    stop_tick_only()
    proc = _state["proc"]
    if proc is not None:
        proc.terminate()
        _state["proc"] = None
    unreal.log("GoStarMap live_bridge stopped")


def set_time_scale(days_per_sec):
    _state["speed_days_per_sec"] = float(days_per_sec)


def set_paused(paused):
    _state["paused"] = bool(paused)


def set_mode(mode):
    _state["mode"] = "nbody" if mode == "nbody" else "kepler"


def jump_to_jd(jd):
    _state["sim_jd"] = float(jd)


def focus(body_name, distance_radii=4.5):
    _index_actors()
    act = _state["actors"].get(body_name)
    if act is None:
        unreal.log_warning(f"Unknown body: {body_name}")
        return
    _state["focus_body"] = body_name
    pos = act.get_actor_location()
    scale = act.get_actor_scale3d()
    radius_ue = max(scale.x, scale.y, scale.z) * 100.0
    cam_pos = pos + unreal.Vector(radius_ue * distance_radii, radius_ue * distance_radii * 0.5, radius_ue * distance_radii * 0.35)
    cam_rot = unreal.MathLibrary.make_rot_from_x(pos - cam_pos)
    les = unreal.get_editor_subsystem(unreal.UnrealEditorSubsystem)
    les.set_level_viewport_camera_info(cam_pos, cam_rot)
