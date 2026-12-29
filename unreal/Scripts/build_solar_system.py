"""Build the photorealistic GoStarMapUE level in Unreal Engine 5.8.3 and render
offscreen verification PNGs via SceneCapture2D (zero mouse/cursor grabbing).

Run headless via:
    UnrealEditor-Cmd.exe x:/Sandbox/GoStarMap/unreal/GoStarMapUE.uproject \
        -ExecutePythonScript=x:/Sandbox/GoStarMap/unreal/Scripts/build_solar_system.py \
        -unattended -nop4 -nosplash -nullrhi=false
"""
import json
import math
import subprocess
import sys
import time
import urllib.request
from pathlib import Path

import unreal

SCRIPT_DIR = Path(__file__).resolve().parent
REPO_ROOT = SCRIPT_DIR.parent.parent
TEX_DIR = REPO_ROOT / "assets" / "textures"
MESH_DIR = REPO_ROOT / "assets" / "meshes"
SERVER_EXE = REPO_ROOT / "cmd" / "ephemeris-server" / "ephemeris-server.exe"
OUT_DIR = Path(r"C:\Users\Clayton\.gemini\antigravity\brain\b22c0968-aa60-4ea1-816a-d0b58b9c636e\scratch")
OUT_DIR.mkdir(parents=True, exist_ok=True)

KM_TO_UE = 0.01  # 100 km = 1 UE cm (true 1:1 uniform scale)
AU_KM = 149597870.7
AU_TO_UE = AU_KM * KM_TO_UE  # 1,495,978.707 cm (~14.96 km / AU)
SERVER_URL = "http://127.0.0.1:18423"

asset_tools = unreal.AssetToolsHelpers.get_asset_tools()
eal = unreal.EditorAssetLibrary
mel = unreal.MaterialEditingLibrary
eas = unreal.get_editor_subsystem(unreal.EditorActorSubsystem)
les = unreal.get_editor_subsystem(unreal.LevelEditorSubsystem)


def log(msg):
    unreal.log(f"[GoStarMapUE] {msg}")


def ecl_to_ue(pos_au):
    return unreal.Vector(float(pos_au[0]) * AU_TO_UE, float(-pos_au[1]) * AU_TO_UE, float(pos_au[2]) * AU_TO_UE)


def vec_norm(v):
    ln = math.sqrt(v.x * v.x + v.y * v.y + v.z * v.z)
    if ln < 1e-12:
        return unreal.Vector(1.0, 0.0, 0.0)
    return unreal.Vector(v.x / ln, v.y / ln, v.z / ln)


def vec_to_rot(v):
    d = vec_norm(v)
    return unreal.MathLibrary.make_rot_from_x(d)


def start_server():
    proc = subprocess.Popen(
        [str(SERVER_EXE), "--addr", "127.0.0.1:18423"],
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
        creationflags=getattr(subprocess, "CREATE_NO_WINDOW", 0),
    )
    for _ in range(40):
        time.sleep(0.1)
        try:
            with urllib.request.urlopen(f"{SERVER_URL}/health", timeout=0.5) as r:
                if r.status == 200:
                    return proc
        except Exception:
            pass
    proc.terminate()
    raise RuntimeError("ephemeris-server failed to start")


def fetch_json(path):
    with urllib.request.urlopen(f"{SERVER_URL}{path}", timeout=5.0) as r:
        return json.loads(r.read().decode("utf-8"))


def import_asset(src_path: Path, dest_folder: str, asset_name: str):
    target_path = f"{dest_folder}/{asset_name}"
    if eal.does_asset_exist(target_path):
        return eal.load_asset(target_path)
    task = unreal.AssetImportTask()
    task.filename = str(src_path)
    task.destination_path = dest_folder
    task.destination_name = asset_name
    task.replace_existing = True
    task.automated = True
    task.save = True
    asset_tools.import_asset_tasks([task])
    obj = eal.load_asset(target_path)
    if obj is None:
        raise RuntimeError(f"Failed to import {src_path} -> {target_path}")
    log(f"Imported {target_path}")
    return obj


def import_textures():
    names = [
        "2k_sun.jpg", "2k_mercury.jpg", "2k_venus_surface.jpg", "2k_venus_atmosphere.jpg",
        "2k_earth_daymap.jpg", "2k_earth_nightmap.jpg", "2k_earth_clouds.jpg",
        "2k_earth_normal_map.png", "2k_earth_specular_map.png",
        "2k_moon.jpg", "2k_mars.jpg", "2k_jupiter.jpg",
        "2k_saturn.jpg", "2k_saturn_ring_alpha.png",
        "2k_uranus.jpg", "2k_neptune.jpg", "8k_stars_milky_way.jpg",
    ]
    tex = {}
    for fn in names:
        stem = "T_" + Path(fn).stem
        t = import_asset(TEX_DIR / fn, "/Game/Textures", stem)
        if "normal" in fn:
            try:
                t.set_editor_property("compression_settings", unreal.TextureCompressionSettings.TC_NORMALMAP)
                t.set_editor_property("srgb", False)
            except Exception:
                pass
        elif "specular" in fn:
            try:
                t.set_editor_property("srgb", False)
            except Exception:
                pass
        elif "stars_milky_way" in fn:
            try:
                t.set_editor_property("lod_group", unreal.TextureGroup.TEXTUREGROUP_SKYBOX)
            except Exception:
                pass
        try:
            t.set_editor_property("never_stream", True)
        except Exception:
            pass
        eal.save_loaded_asset(t)
        tex[fn] = t
    return tex


def disable_nanite(mesh):
    try:
        ns = mesh.get_editor_property("nanite_settings")
        ns.set_editor_property("enabled", False)
        smes = unreal.get_editor_subsystem(unreal.StaticMeshEditorSubsystem)
        smes.set_nanite_settings(mesh, ns, True)
        log(f"Disabled Nanite on {mesh.get_name()} (full mesh triangles active)")
    except Exception as exc:
        log(f"Warning disabling Nanite on {mesh.get_name()}: {exc}")


def import_meshes():
    meshes = {}
    for fn, name in [
        ("unit_sphere.obj", "SM_UnitSphere"),
        ("saturn_ring.obj", "SM_SaturnRing"),
        ("uranus_ring.obj", "SM_UranusRing"),
    ]:
        m = import_asset(MESH_DIR / fn, "/Game/Meshes", name)
        disable_nanite(m)
        eal.save_loaded_asset(m)
        meshes[fn] = m
    return meshes


def new_or_reset_material(pkg_path: str, name: str):
    full = f"{pkg_path}/{name}"
    if eal.does_asset_exist(full):
        eal.delete_asset(full)
    mat = asset_tools.create_asset(name, pkg_path, unreal.Material, unreal.MaterialFactoryNew())
    return mat


def expr(mat, cls, x, y):
    return mel.create_material_expression(mat, cls, x, y)


def connect(src, src_out, dst, dst_in):
    mel.connect_material_expressions(src, src_out, dst, dst_in)


def build_materials(tex):
    mats = {}

    # 1. M_Sun — NASA 2K photosphere + Fresnel limb darkening + orange chromosphere + HDR emissive
    m_sun = new_or_reset_material("/Game/Materials", "M_Sun")
    m_sun.set_editor_property("shading_model", unreal.MaterialShadingModel.MSM_UNLIT)
    ts = expr(m_sun, unreal.MaterialExpressionTextureSample, -600, -100)
    ts.set_editor_property("texture", tex["2k_sun.jpg"])
    fr = expr(m_sun, unreal.MaterialExpressionFresnel, -600, 180)
    fr_exp = expr(m_sun, unreal.MaterialExpressionConstant, -800, 180)
    fr_exp.set_editor_property("r", 2.6)
    connect(fr_exp, "", fr, "ExponentIn")

    limb_col = expr(m_sun, unreal.MaterialExpressionConstant3Vector, -600, 320)
    limb_col.set_editor_property("constant", unreal.LinearColor(1.0, 0.24, 0.03, 1.0))
    core_tint = expr(m_sun, unreal.MaterialExpressionConstant3Vector, -600, -280)
    core_tint.set_editor_property("constant", unreal.LinearColor(1.0, 0.96, 0.85, 1.0))

    # Darken slightly toward limb while blending warm orange chromosphere at grazing angle
    one_m = expr(m_sun, unreal.MaterialExpressionOneMinus, -420, 180)
    connect(fr, "", one_m, "")
    limb_scale = expr(m_sun, unreal.MaterialExpressionLinearInterpolate, -240, -60)
    c_limb = expr(m_sun, unreal.MaterialExpressionConstant, -420, 20)
    c_limb.set_editor_property("r", 0.45)
    c_core = expr(m_sun, unreal.MaterialExpressionConstant, -420, 100)
    c_core.set_editor_property("r", 1.0)
    connect(c_limb, "", limb_scale, "A")
    connect(c_core, "", limb_scale, "B")
    connect(one_m, "", limb_scale, "Alpha")

    tex_tinted = expr(m_sun, unreal.MaterialExpressionMultiply, -240, -200)
    connect(ts, "RGB", tex_tinted, "A")
    connect(core_tint, "", tex_tinted, "B")

    sun_darkened = expr(m_sun, unreal.MaterialExpressionMultiply, -60, -120)
    connect(tex_tinted, "", sun_darkened, "A")
    connect(limb_scale, "", sun_darkened, "B")

    chromo = expr(m_sun, unreal.MaterialExpressionMultiply, -240, 260)
    connect(limb_col, "", chromo, "A")
    connect(fr, "", chromo, "B")

    combined = expr(m_sun, unreal.MaterialExpressionAdd, 100, -40)
    connect(sun_darkened, "", combined, "A")
    connect(chromo, "", combined, "B")

    hdr = expr(m_sun, unreal.MaterialExpressionMultiply, 260, -40)
    hdr_val = expr(m_sun, unreal.MaterialExpressionScalarParameter, 80, 120)
    hdr_val.set_editor_property("parameter_name", "SunEmissive")
    hdr_val.set_editor_property("default_value", 5.5)
    connect(combined, "", hdr, "A")
    connect(hdr_val, "", hdr, "B")
    mel.connect_material_property(hdr, "", unreal.MaterialProperty.MP_EMISSIVE_COLOR)
    mel.recompile_material(m_sun)
    eal.save_loaded_asset(m_sun)
    mats["Sun"] = m_sun

    # 2. M_Earth — Day, Normal, Specular->Roughness, Night city lights masked by SunDirection
    m_earth = new_or_reset_material("/Game/Materials", "M_Earth")
    m_earth.set_editor_property("shading_model", unreal.MaterialShadingModel.MSM_DEFAULT_LIT)
    t_day = expr(m_earth, unreal.MaterialExpressionTextureSample, -600, -300)
    t_day.set_editor_property("texture", tex["2k_earth_daymap.jpg"])
    t_norm = expr(m_earth, unreal.MaterialExpressionTextureSample, -600, 0)
    t_norm.set_editor_property("texture", tex["2k_earth_normal_map.png"])
    t_norm.set_editor_property("sampler_type", unreal.MaterialSamplerType.SAMPLERTYPE_NORMAL)
    t_spec = expr(m_earth, unreal.MaterialExpressionTextureSample, -600, 260)
    t_spec.set_editor_property("texture", tex["2k_earth_specular_map.png"])
    t_spec.set_editor_property("sampler_type", unreal.MaterialSamplerType.SAMPLERTYPE_LINEAR_COLOR)
    t_night = expr(m_earth, unreal.MaterialExpressionTextureSample, -600, 560)
    t_night.set_editor_property("texture", tex["2k_earth_nightmap.jpg"])
    t_cloud = expr(m_earth, unreal.MaterialExpressionTextureSample, -600, -560)
    t_cloud.set_editor_property("texture", tex["2k_earth_clouds.jpg"])

    # Soften cloud mask so ocean/continents read crisply beneath weather systems
    cloud_alpha = expr(m_earth, unreal.MaterialExpressionSmoothStep, -360, -520)
    ca_min = expr(m_earth, unreal.MaterialExpressionConstant, -520, -640)
    ca_min.set_editor_property("r", 0.14)
    ca_max = expr(m_earth, unreal.MaterialExpressionConstant, -520, -440)
    ca_max.set_editor_property("r", 0.92)
    connect(ca_min, "", cloud_alpha, "Min")
    connect(ca_max, "", cloud_alpha, "Max")
    connect(t_cloud, "R", cloud_alpha, "Value")

    cloud_strength = expr(m_earth, unreal.MaterialExpressionMultiply, -180, -520)
    cs_c = expr(m_earth, unreal.MaterialExpressionConstant, -360, -400)
    cs_c.set_editor_property("r", 0.82)
    connect(cloud_alpha, "", cloud_strength, "A")
    connect(cs_c, "", cloud_strength, "B")

    day_with_clouds = expr(m_earth, unreal.MaterialExpressionLinearInterpolate, -20, -320)
    cloud_col = expr(m_earth, unreal.MaterialExpressionConstant3Vector, -200, -360)
    cloud_col.set_editor_property("constant", unreal.LinearColor(0.95, 0.96, 0.98, 1.0))
    connect(t_day, "RGB", day_with_clouds, "A")
    connect(cloud_col, "", day_with_clouds, "B")
    connect(cloud_strength, "", day_with_clouds, "Alpha")

    # Invert specular mask -> roughness (oceans glossy 0.30, continents/clouds matte 0.90)
    rough_base = expr(m_earth, unreal.MaterialExpressionLinearInterpolate, -240, 240)
    r_land = expr(m_earth, unreal.MaterialExpressionConstant, -420, 180)
    r_land.set_editor_property("r", 0.90)
    r_ocean = expr(m_earth, unreal.MaterialExpressionConstant, -420, 260)
    r_ocean.set_editor_property("r", 0.32)
    connect(r_land, "", rough_base, "A")
    connect(r_ocean, "", rough_base, "B")
    connect(t_spec, "R", rough_base, "Alpha")

    rough_lerp = expr(m_earth, unreal.MaterialExpressionLinearInterpolate, -40, 240)
    r_cloud = expr(m_earth, unreal.MaterialExpressionConstant, -200, 340)
    r_cloud.set_editor_property("r", 0.95)
    connect(rough_base, "", rough_lerp, "A")
    connect(r_cloud, "", rough_lerp, "B")
    connect(cloud_strength, "", rough_lerp, "Alpha")

    # Night-side mask: dot(VertexNormalWS, SunDirection) -> smoothstep(0.10, -0.20)
    vn = expr(m_earth, unreal.MaterialExpressionVertexNormalWS, -600, 820)
    sdir = expr(m_earth, unreal.MaterialExpressionVectorParameter, -600, 960)
    sdir.set_editor_property("parameter_name", "SunDirection")
    sdir.set_editor_property("default_value", unreal.LinearColor(1.0, 0.0, 0.0, 0.0))
    dp = expr(m_earth, unreal.MaterialExpressionDotProduct, -360, 860)
    connect(vn, "", dp, "A")
    connect(sdir, "", dp, "B")
    neg = expr(m_earth, unreal.MaterialExpressionMultiply, -200, 860)
    neg_c = expr(m_earth, unreal.MaterialExpressionConstant, -360, 980)
    neg_c.set_editor_property("r", -1.0)
    connect(dp, "", neg, "A")
    connect(neg_c, "", neg, "B")
    ss = expr(m_earth, unreal.MaterialExpressionSmoothStep, -40, 860)
    ss_min = expr(m_earth, unreal.MaterialExpressionConstant, -200, 760)
    ss_min.set_editor_property("r", -0.05)
    ss_max = expr(m_earth, unreal.MaterialExpressionConstant, -200, 960)
    ss_max.set_editor_property("r", 0.25)
    connect(ss_min, "", ss, "Min")
    connect(ss_max, "", ss, "Max")
    connect(neg, "", ss, "Value")

    night_em = expr(m_earth, unreal.MaterialExpressionMultiply, 140, 620)
    night_gain = expr(m_earth, unreal.MaterialExpressionMultiply, -240, 560)
    ng_c = expr(m_earth, unreal.MaterialExpressionConstant, -420, 620)
    ng_c.set_editor_property("r", 3.2)
    connect(t_night, "RGB", night_gain, "A")
    connect(ng_c, "", night_gain, "B")
    connect(night_gain, "", night_em, "A")
    connect(ss, "", night_em, "B")

    # Veil night city lights realistically behind dense cloud cover
    clear_sky = expr(m_earth, unreal.MaterialExpressionOneMinus, 0, -480)
    connect(cloud_strength, "", clear_sky, "")
    night_veiled = expr(m_earth, unreal.MaterialExpressionMultiply, 280, 620)
    connect(night_em, "", night_veiled, "A")
    connect(clear_sky, "", night_veiled, "B")

    mel.connect_material_property(day_with_clouds, "", unreal.MaterialProperty.MP_BASE_COLOR)
    mel.connect_material_property(t_norm, "RGB", unreal.MaterialProperty.MP_NORMAL)
    mel.connect_material_property(rough_lerp, "", unreal.MaterialProperty.MP_ROUGHNESS)
    mel.connect_material_property(night_veiled, "", unreal.MaterialProperty.MP_EMISSIVE_COLOR)
    mel.recompile_material(m_earth)
    eal.save_loaded_asset(m_earth)
    mats["Earth"] = m_earth

    # 3. M_CloudShell — Translucent lit clouds for Earth & Venus
    m_cloud = new_or_reset_material("/Game/Materials", "M_CloudShell")
    m_cloud.set_editor_property("blend_mode", unreal.BlendMode.BLEND_TRANSLUCENT)
    m_cloud.set_editor_property("shading_model", unreal.MaterialShadingModel.MSM_DEFAULT_LIT)
    m_cloud.set_editor_property("translucency_lighting_mode", unreal.TranslucencyLightingMode.TLM_SURFACE)
    tc = expr(m_cloud, unreal.MaterialExpressionTextureSampleParameter2D, -520, 0)
    tc.set_editor_property("parameter_name", "CloudMap")
    tc.set_editor_property("texture", tex["2k_earth_clouds.jpg"])
    op_mul = expr(m_cloud, unreal.MaterialExpressionMultiply, -180, 140)
    op_s = expr(m_cloud, unreal.MaterialExpressionScalarParameter, -420, 220)
    op_s.set_editor_property("parameter_name", "OpacityScale")
    op_s.set_editor_property("default_value", 0.85)
    connect(tc, "R", op_mul, "A")
    connect(op_s, "", op_mul, "B")
    cr = expr(m_cloud, unreal.MaterialExpressionConstant, -180, -100)
    cr.set_editor_property("r", 0.92)
    mel.connect_material_property(tc, "RGB", unreal.MaterialProperty.MP_BASE_COLOR)
    mel.connect_material_property(cr, "", unreal.MaterialProperty.MP_ROUGHNESS)
    mel.connect_material_property(op_mul, "", unreal.MaterialProperty.MP_OPACITY)
    mel.recompile_material(m_cloud)
    eal.save_loaded_asset(m_cloud)
    mats["CloudShell"] = m_cloud

    # 4. M_Atmosphere — Sunlit additive Rayleigh/Mie scattering limb halo
    m_atmo = new_or_reset_material("/Game/Materials", "M_Atmosphere")
    m_atmo.set_editor_property("blend_mode", unreal.BlendMode.BLEND_ADDITIVE)
    m_atmo.set_editor_property("shading_model", unreal.MaterialShadingModel.MSM_UNLIT)
    a_col = expr(m_atmo, unreal.MaterialExpressionVectorParameter, -560, -160)
    a_col.set_editor_property("parameter_name", "AtmoColor")
    a_col.set_editor_property("default_value", unreal.LinearColor(0.24, 0.56, 1.0, 1.0))
    a_int = expr(m_atmo, unreal.MaterialExpressionScalarParameter, -560, 0)
    a_int.set_editor_property("parameter_name", "AtmoIntensity")
    a_int.set_editor_property("default_value", 2.6)
    a_fr = expr(m_atmo, unreal.MaterialExpressionFresnel, -560, 140)
    a_fexp = expr(m_atmo, unreal.MaterialExpressionConstant, -740, 140)
    a_fexp.set_editor_property("r", 4.8)
    connect(a_fexp, "", a_fr, "ExponentIn")
    a_vn = expr(m_atmo, unreal.MaterialExpressionVertexNormalWS, -560, 340)
    a_sd = expr(m_atmo, unreal.MaterialExpressionVectorParameter, -560, 480)
    a_sd.set_editor_property("parameter_name", "SunDirection")
    a_sd.set_editor_property("default_value", unreal.LinearColor(1.0, 0.0, 0.0, 0.0))
    a_dp = expr(m_atmo, unreal.MaterialExpressionDotProduct, -340, 380)
    connect(a_vn, "", a_dp, "A")
    connect(a_sd, "", a_dp, "B")
    a_mask = expr(m_atmo, unreal.MaterialExpressionSmoothStep, -160, 380)
    am_min = expr(m_atmo, unreal.MaterialExpressionConstant, -340, 500)
    am_min.set_editor_property("r", -0.18)
    am_max = expr(m_atmo, unreal.MaterialExpressionConstant, -340, 580)
    am_max.set_editor_property("r", 0.40)
    connect(am_min, "", a_mask, "Min")
    connect(am_max, "", a_mask, "Max")
    connect(a_dp, "", a_mask, "Value")

    a_m1 = expr(m_atmo, unreal.MaterialExpressionMultiply, -200, -40)
    connect(a_col, "", a_m1, "A")
    connect(a_int, "", a_m1, "B")
    a_m2 = expr(m_atmo, unreal.MaterialExpressionMultiply, 0, 80)
    connect(a_m1, "", a_m2, "A")
    connect(a_fr, "", a_m2, "B")
    a_m3 = expr(m_atmo, unreal.MaterialExpressionMultiply, 180, 140)
    connect(a_m2, "", a_m3, "A")
    connect(a_mask, "", a_m3, "B")
    mel.connect_material_property(a_m3, "", unreal.MaterialProperty.MP_EMISSIVE_COLOR)
    mel.recompile_material(m_atmo)
    eal.save_loaded_asset(m_atmo)
    mats["Atmosphere"] = m_atmo

    # 5. M_Planet_Textured — Parametric master material for other planets & moons
    m_pl = new_or_reset_material("/Game/Materials", "M_Planet_Textured")
    m_pl.set_editor_property("shading_model", unreal.MaterialShadingModel.MSM_DEFAULT_LIT)
    pt = expr(m_pl, unreal.MaterialExpressionTextureSampleParameter2D, -520, -100)
    pt.set_editor_property("parameter_name", "BaseMap")
    pt.set_editor_property("texture", tex["2k_mars.jpg"])
    pt_tint = expr(m_pl, unreal.MaterialExpressionVectorParameter, -520, 160)
    pt_tint.set_editor_property("parameter_name", "Tint")
    pt_tint.set_editor_property("default_value", unreal.LinearColor(1.0, 1.0, 1.0, 1.0))
    pt_mul = expr(m_pl, unreal.MaterialExpressionMultiply, -220, -20)
    connect(pt, "RGB", pt_mul, "A")
    connect(pt_tint, "", pt_mul, "B")
    pr = expr(m_pl, unreal.MaterialExpressionScalarParameter, -220, 180)
    pr.set_editor_property("parameter_name", "Roughness")
    pr.set_editor_property("default_value", 0.85)
    mel.connect_material_property(pt_mul, "", unreal.MaterialProperty.MP_BASE_COLOR)
    mel.connect_material_property(pr, "", unreal.MaterialProperty.MP_ROUGHNESS)
    mel.recompile_material(m_pl)
    eal.save_loaded_asset(m_pl)
    mats["Planet"] = m_pl

    # 6. M_SaturnRing — Masked two-sided so VSM casts real Cassini-Division shadows onto Saturn!
    m_ring = new_or_reset_material("/Game/Materials", "M_SaturnRing")
    m_ring.set_editor_property("blend_mode", unreal.BlendMode.BLEND_MASKED)
    m_ring.set_editor_property("two_sided", True)
    m_ring.set_editor_property("opacity_mask_clip_value", 0.12)
    m_ring.set_editor_property("shading_model", unreal.MaterialShadingModel.MSM_DEFAULT_LIT)
    rt = expr(m_ring, unreal.MaterialExpressionTextureSample, -480, 0)
    rt.set_editor_property("texture", tex["2k_saturn_ring_alpha.png"])
    rr = expr(m_ring, unreal.MaterialExpressionConstant, -220, 200)
    rr.set_editor_property("r", 0.72)
    mel.connect_material_property(rt, "RGB", unreal.MaterialProperty.MP_BASE_COLOR)
    mel.connect_material_property(rt, "A", unreal.MaterialProperty.MP_OPACITY_MASK)
    mel.connect_material_property(rr, "", unreal.MaterialProperty.MP_ROUGHNESS)
    mel.recompile_material(m_ring)
    eal.save_loaded_asset(m_ring)
    mats["SaturnRing"] = m_ring

    # 7. M_UranusRing — faint icy/dust ring
    m_uring = new_or_reset_material("/Game/Materials", "M_UranusRing")
    m_uring.set_editor_property("blend_mode", unreal.BlendMode.BLEND_TRANSLUCENT)
    m_uring.set_editor_property("two_sided", True)
    m_uring.set_editor_property("shading_model", unreal.MaterialShadingModel.MSM_DEFAULT_LIT)
    uc = expr(m_uring, unreal.MaterialExpressionConstant3Vector, -300, -80)
    uc.set_editor_property("constant", unreal.LinearColor(0.42, 0.48, 0.54, 1.0))
    uo = expr(m_uring, unreal.MaterialExpressionConstant, -300, 80)
    uo.set_editor_property("r", 0.18)
    mel.connect_material_property(uc, "", unreal.MaterialProperty.MP_BASE_COLOR)
    mel.connect_material_property(uo, "", unreal.MaterialProperty.MP_OPACITY)
    mel.recompile_material(m_uring)
    eal.save_loaded_asset(m_uring)
    mats["UranusRing"] = m_uring

    # 8. M_SkyMilkyWay — 8K Milky Way panorama (unlit two-sided sky dome)
    m_sky = new_or_reset_material("/Game/Materials", "M_SkyMilkyWay")
    m_sky.set_editor_property("shading_model", unreal.MaterialShadingModel.MSM_UNLIT)
    m_sky.set_editor_property("two_sided", True)
    ms = expr(m_sky, unreal.MaterialExpressionTextureSample, -480, 0)
    ms.set_editor_property("texture", tex["8k_stars_milky_way.jpg"])
    sg = expr(m_sky, unreal.MaterialExpressionConstant, -480, 220)
    sg.set_editor_property("r", 0.95)
    sm = expr(m_sky, unreal.MaterialExpressionMultiply, -200, 40)
    connect(ms, "RGB", sm, "A")
    connect(sg, "", sm, "B")
    mel.connect_material_property(sm, "", unreal.MaterialProperty.MP_EMISSIVE_COLOR)
    mel.recompile_material(m_sky)
    eal.save_loaded_asset(m_sky)
    mats["Sky"] = m_sky

    # 9. M_StarEmissive — real J2000 catalog stars colored by Planckian blackbody RGB
    m_star = new_or_reset_material("/Game/Materials", "M_StarEmissive")
    m_star.set_editor_property("shading_model", unreal.MaterialShadingModel.MSM_UNLIT)
    sc = expr(m_star, unreal.MaterialExpressionVectorParameter, -400, -40)
    sc.set_editor_property("parameter_name", "StarColor")
    sc.set_editor_property("default_value", unreal.LinearColor(1.0, 0.95, 0.9, 1.0))
    si = expr(m_star, unreal.MaterialExpressionScalarParameter, -400, 120)
    si.set_editor_property("parameter_name", "Intensity")
    si.set_editor_property("default_value", 4.0)
    st_m = expr(m_star, unreal.MaterialExpressionMultiply, -140, 20)
    connect(sc, "", st_m, "A")
    connect(si, "", st_m, "B")
    mel.connect_material_property(st_m, "", unreal.MaterialProperty.MP_EMISSIVE_COLOR)
    mel.recompile_material(m_star)
    eal.save_loaded_asset(m_star)
    mats["Star"] = m_star

    # 10. M_Asteroid — matte carbonaceous/silicate rock
    m_ast = new_or_reset_material("/Game/Materials", "M_Asteroid")
    m_ast.set_editor_property("shading_model", unreal.MaterialShadingModel.MSM_DEFAULT_LIT)
    ac = expr(m_ast, unreal.MaterialExpressionConstant3Vector, -300, -60)
    ac.set_editor_property("constant", unreal.LinearColor(0.28, 0.25, 0.22, 1.0))
    ar = expr(m_ast, unreal.MaterialExpressionConstant, -300, 80)
    ar.set_editor_property("r", 0.95)
    mel.connect_material_property(ac, "", unreal.MaterialProperty.MP_BASE_COLOR)
    mel.connect_material_property(ar, "", unreal.MaterialProperty.MP_ROUGHNESS)
    mel.recompile_material(m_ast)
    eal.save_loaded_asset(m_ast)
    mats["Asteroid"] = m_ast

    return mats


def make_mic(parent, name, textures=None, scalars=None, vectors=None):
    full = f"/Game/Materials/{name}"
    if eal.does_asset_exist(full):
        eal.delete_asset(full)
    mic = asset_tools.create_asset(name, "/Game/Materials", unreal.MaterialInstanceConstant, unreal.MaterialInstanceConstantFactoryNew())
    mel.set_material_instance_parent(mic, parent)
    for k, v in (textures or {}).items():
        mel.set_material_instance_texture_parameter_value(mic, k, v)
    for k, v in (scalars or {}).items():
        mel.set_material_instance_scalar_parameter_value(mic, k, float(v))
    for k, v in (vectors or {}).items():
        mel.set_material_instance_vector_parameter_value(mic, k, v)
    eal.save_loaded_asset(mic)
    return mic


def spawn_mesh_actor(label, mesh, material, loc, scale, rot=unreal.Rotator(), cast_shadow=True):
    act = eas.spawn_actor_from_class(unreal.StaticMeshActor, loc, rot)
    act.set_actor_label(label)
    smc = act.static_mesh_component
    smc.set_editor_property("mobility", unreal.ComponentMobility.MOVABLE)
    smc.set_static_mesh(mesh)
    smc.set_material(0, material)
    smc.set_editor_property("cast_shadow", cast_shadow)
    act.set_actor_scale3d(scale)
    return act


def set_sun_dir_param(mics, sun_pos, target_pos):
    d = vec_norm(sun_pos - target_pos)
    col = unreal.LinearColor(d.x, d.y, d.z, 0.0)
    for mic in mics:
        mel.set_material_instance_vector_parameter_value(mic, "SunDirection", col)


def render_shot(world, out_name, cam_pos, look_at, fov=40.0, width=1280, height=720, exposure_bias=0.0):
    rt = unreal.RenderingLibrary.create_render_target2d(
        world, width, height, unreal.TextureRenderTargetFormat.RTF_RGBA8_SRGB
    )
    cap = eas.spawn_actor_from_class(unreal.SceneCapture2D, cam_pos, vec_to_rot(look_at - cam_pos))
    comp = cap.capture_component2d
    comp.texture_target = rt
    comp.capture_source = unreal.SceneCaptureSource.SCS_FINAL_COLOR_LDR
    comp.fov_angle = fov
    comp.capture_every_frame = False
    comp.capture_on_movement = False
    pps = comp.post_process_settings
    pps.set_editor_property("override_bloom_intensity", True)
    pps.set_editor_property("bloom_intensity", 0.65)
    pps.set_editor_property("override_auto_exposure_method", True)
    pps.set_editor_property("auto_exposure_method", unreal.AutoExposureMethod.AEM_MANUAL)
    pps.set_editor_property("override_auto_exposure_bias", True)
    pps.set_editor_property("auto_exposure_bias", float(exposure_bias))
    pps.set_editor_property("override_motion_blur_amount", True)
    pps.set_editor_property("motion_blur_amount", 0.0)

    # Flush twice for crisp texture streaming & shaders
    comp.capture_scene()
    comp.capture_scene()
    unreal.RenderingLibrary.export_render_target(world, rt, str(OUT_DIR), out_name)
    eas.destroy_actor(cap)
    log(f"Rendered {OUT_DIR / out_name}")


def main():
    proc = start_server()
    try:
        catalog = fetch_json("/catalog")
        state = fetch_json("/state?days=9860&mode=nbody&lighttime=1")
        belts = fetch_json("/belts?main=1500&kuiper=800&seed=42&days=9860")

        log("Importing textures & meshes...")
        tex = import_textures()
        meshes = import_meshes()
        sphere = meshes["unit_sphere.obj"]
        saturn_ring_mesh = meshes["saturn_ring.obj"]
        uranus_ring_mesh = meshes["uranus_ring.obj"]

        log("Building PBR materials...")
        mats = build_materials(tex)

        # Create clean level (delete existing first so re-runs don't duplicate actors)
        level_path = "/Game/Maps/SolarSystem"
        if eal.does_asset_exist(level_path):
            eal.delete_asset(level_path)
        if not les.new_level(level_path):
            log("new_level returned False; clearing existing actors before rebuilding")
            for existing in list(eas.get_all_level_actors()):
                eas.destroy_actor(existing)
        world = unreal.get_editor_subsystem(unreal.UnrealEditorSubsystem).get_editor_world()

        # Post-Process Volume (unbound, ACES Filmic + HDR Bloom)
        ppv = eas.spawn_actor_from_class(unreal.PostProcessVolume, unreal.Vector(0, 0, 0))
        ppv.set_actor_label("GlobalPostProcess")
        ppv.set_editor_property("unbound", True)
        pps = ppv.get_editor_property("settings")
        pps.set_editor_property("override_bloom_intensity", True)
        pps.set_editor_property("bloom_intensity", 0.65)
        pps.set_editor_property("override_bloom_threshold", True)
        pps.set_editor_property("bloom_threshold", 1.0)
        pps.set_editor_property("override_motion_blur_amount", True)
        pps.set_editor_property("motion_blur_amount", 0.0)

        # Sun directional key light (re-aimed per hero shot & live_bridge with exact 1/r^2 irradiance)
        sun_light = eas.spawn_actor_from_class(unreal.DirectionalLight, unreal.Vector(0, 0, 0))
        sun_light.set_actor_label("SunKeyLight")
        lc = sun_light.get_component_by_class(unreal.DirectionalLightComponent)
        lc.set_editor_property("mobility", unreal.ComponentMobility.MOVABLE)
        lc.set_editor_property("intensity", 12.0)
        lc.set_editor_property("light_color", unreal.Color(r=255, g=248, b=235, a=255))
        lc.set_editor_property("light_source_angle", 0.533)
        lc.set_editor_property("dynamic_shadow_distance_movable_light", 60000.0)

        # 8K Milky Way Sky Dome centered at origin (radius 2e8 cm, beyond Kuiper Belt)
        sky = spawn_mesh_actor(
            "Sky_MilkyWay", sphere, mats["Sky"],
            unreal.Vector(0, 0, 0), unreal.Vector(2.0e6, 2.0e6, 2.0e6),
            rot=unreal.Rotator(roll=60.2, pitch=0.0, yaw=0.0), cast_shadow=False,
        )
        sky.static_mesh_component.set_collision_enabled(unreal.CollisionEnabled.NO_COLLISION)

        # Lookup specs & states
        spec_by_name = {b["name"]: b for b in catalog["bodies"]}
        for m in catalog["moons"]:
            spec_by_name[m["name"]] = m
        state_by_name = {b["name"]: b for b in state["bodies"]}
        sun_pos = ecl_to_ue(state_by_name["Sun"]["pos_au"])

        # Material instances
        earth_mic = make_mic(mats["Earth"], "MI_Earth")
        earth_clouds_mic = make_mic(
            mats["CloudShell"], "MI_EarthClouds",
            textures={"CloudMap": tex["2k_earth_clouds.jpg"]},
            scalars={"OpacityScale": 0.80},
        )
        venus_clouds_mic = make_mic(
            mats["CloudShell"], "MI_VenusClouds",
            textures={"CloudMap": tex["2k_venus_atmosphere.jpg"]},
            scalars={"OpacityScale": 0.92},
        )
        atmo_mics = {}
        body_actors = {}

        # Spawn Sun, planets, Pluto, and major moons at TRUE 1:1 scale
        for name, st in state_by_name.items():
            spec = spec_by_name[name]
            pos = ecl_to_ue(st["pos_au"])
            r_ue = float(spec["equatorial_radius_km"]) * KM_TO_UE
            flat = float(spec.get("flattening", 0.0))
            s = r_ue / 100.0
            scale = unreal.Vector(s, s, s * (1.0 - flat))
            rot = unreal.Rotator(roll=float(spec["obliquity_deg"]), pitch=0.0, yaw=float(-st["rotation_deg"]))

            if name == "Sun":
                mat = make_mic(mats["Sun"], "MI_Sun", scalars={"SunEmissive": 4.2})
                cast_sh = False
            elif name == "Earth":
                mat = earth_mic
                cast_sh = True
            else:
                tex_key = spec.get("texture_day", "")
                if tex_key in tex:
                    mat = make_mic(
                        mats["Planet"], f"MI_{name}",
                        textures={"BaseMap": tex[tex_key]},
                        scalars={"Roughness": 0.90 if name in ("Mercury", "Mars", "Moon") else 0.78},
                        vectors={"Tint": unreal.LinearColor(1, 1, 1, 1)},
                    )
                    log(f"Bound {name} -> {tex_key}")
                else:
                    c = spec["base_color_rgb"]
                    mat = make_mic(
                        mats["Planet"], f"MI_{name}",
                        textures={"BaseMap": tex["2k_moon.jpg"]},
                        scalars={"Roughness": 0.88},
                        vectors={"Tint": unreal.LinearColor(float(c[0]), float(c[1]), float(c[2]), 1.0)},
                    )
                cast_sh = True

            act = spawn_mesh_actor(f"Body_{name}", sphere, mat, pos, scale, rot=rot, cast_shadow=cast_sh)
            body_actors[name] = act

            # Cloud shell for Venus (Earth clouds are composited cleanly inside M_Earth
            # so they cast/modulate ocean glint and veil night city lights reliably)
            if name == "Venus":
                spawn_mesh_actor(
                    "Clouds_Venus", sphere, venus_clouds_mic, pos,
                    unreal.Vector(s * 1.008, s * 1.008, s * 1.008),
                    rot=rot, cast_shadow=False,
                )

            # Atmospheric scattering limb halo (hug close to the planet limb to avoid hard shell border)
            atmo = spec.get("atmosphere", {})
            if atmo.get("has_atmosphere") and name in ("Earth", "Venus", "Mars", "Jupiter", "Saturn", "Uranus", "Neptune", "Titan"):
                rc = atmo["rayleigh_rgb"]
                top = 1.006 if name == "Earth" else 1.004
                intensity = 1.9 if name == "Earth" else (0.9 if name in ("Venus", "Titan") else (0.55 if name in ("Uranus", "Neptune") else 0.35))
                a_mic = make_mic(
                    mats["Atmosphere"], f"MI_Atmo_{name}",
                    scalars={"AtmoIntensity": intensity},
                    vectors={"AtmoColor": unreal.LinearColor(float(rc[0]), float(rc[1]), float(rc[2]), 1.0)},
                )
                set_sun_dir_param([a_mic], sun_pos, pos)
                atmo_mics[name] = a_mic
                spawn_mesh_actor(
                    f"Atmo_{name}", sphere, a_mic, pos,
                    unreal.Vector(s * top, s * top, s * (1.0 - flat) * top),
                    rot=rot, cast_shadow=False,
                )

            # Rings (Saturn exact Cassini Division + Uranus faint rings)
            if name == "Saturn":
                spawn_mesh_actor(
                    "Ring_Saturn", saturn_ring_mesh, mats["SaturnRing"],
                    pos, unreal.Vector(s, s, s), rot=rot, cast_shadow=True,
                )
            elif name == "Uranus":
                spawn_mesh_actor(
                    "Ring_Uranus", uranus_ring_mesh, mats["UranusRing"],
                    pos, unreal.Vector(s, s, s), rot=rot, cast_shadow=False,
                )

        # Spawn real J2000 catalog stars at true unit directions on celestial shell (r = 1.2e8 cm)
        for s_info in catalog["stars"]:
            if s_info["name"] == "Sun":
                continue
            d = s_info["ecliptic_ly"]
            norm = math.sqrt(d[0] * d[0] + d[1] * d[1] + d[2] * d[2])
            if norm < 1e-6:
                continue
            shell_r = 1.2e8
            s_pos = unreal.Vector(d[0] / norm * shell_r, -d[1] / norm * shell_r, d[2] / norm * shell_r)
            mag = float(s_info["app_mag_v"])
            if mag > 6.5:
                continue
            rgb = s_info["color_rgb"]
            lum = max(2.0, min(40.0, 12.0 * math.pow(2.512, -mag * 0.45)))
            st_mic = make_mic(
                mats["Star"], f"MI_Star_{s_info['name'].replace(' ', '_').replace(chr(39), '')}",
                vectors={"StarColor": unreal.LinearColor(float(rgb[0]), float(rgb[1]), float(rgb[2]), 1.0)},
                scalars={"Intensity": lum},
            )
            star_scale = max(1400.0, min(5500.0, 3200.0 - mag * 350.0))
            spawn_mesh_actor(
                f"Star_{s_info['name']}", sphere, st_mic, s_pos,
                unreal.Vector(star_scale, star_scale, star_scale), cast_shadow=False,
            )

        # Spawn Main Asteroid Belt & Kuiper Belt via InstancedStaticMeshComponent
        belt_actor = eas.spawn_actor_from_class(unreal.Actor, unreal.Vector(0, 0, 0))
        belt_actor.set_actor_label("MinorBelts")
        subsys = unreal.get_engine_subsystem(unreal.SubobjectDataSubsystem)
        handles = subsys.k2_gather_subobject_data_for_instance(belt_actor)
        params = unreal.AddNewSubobjectParams(
            parent_handle=handles[0],
            new_class=unreal.InstancedStaticMeshComponent,
        )
        ism_handle, _fail = subsys.add_new_subobject(params)
        ismc = unreal.SubobjectDataBlueprintFunctionLibrary.get_object(
            unreal.SubobjectDataBlueprintFunctionLibrary.get_data(ism_handle)
        )
        if ismc is not None:
            ismc.set_static_mesh(sphere)
            ismc.set_material(0, mats["Asteroid"])
            ismc.set_editor_property("cast_shadow", False)
            for bb in belts["bodies"]:
                p = ecl_to_ue(bb["pos_au"])
                rs = max(25.0, float(bb["radius_km"]) * KM_TO_UE * 40.0) / 100.0
                ismc.add_instance(unreal.Transform(location=p, rotation=unreal.Rotator(), scale=unreal.Vector(rs, rs, rs)))
            log(f"Spawned {len(belts['bodies'])} asteroid/Kuiper belt instances")
        else:
            log(f"Warning: could not attach InstancedStaticMeshComponent: {_fail}")

        # Set Earth sun direction for night lights & render photorealistic hero verification shots!
        def aim_sun_light(target_name, base_intensity=12.0, exposure_bias=0.0):
            tpos = body_actors[target_name].get_actor_location()
            direction = tpos - sun_pos
            dist_au = max(direction.length() / AU_TO_UE, 0.1)
            sun_light.set_actor_rotation(vec_to_rot(direction), False)
            lc.set_editor_property("light_source_angle", max(0.05, min(5.0, 0.533 / dist_au)))
            lc.set_editor_property("intensity", float(base_intensity))
            if target_name == "Earth":
                set_sun_dir_param([earth_mic, atmo_mics["Earth"]], sun_pos, tpos)
            elif target_name in atmo_mics:
                set_sun_dir_param([atmo_mics[target_name]], sun_pos, tpos)
            return tpos, vec_norm(direction), exposure_bias

        # 1. Earth hero shot (full globe, clouds, ocean glint, night city lights, subtle blue limb)
        epos, s_to_e, _ = aim_sun_light("Earth", base_intensity=3.8)
        up = unreal.Vector(0, 0, 1)
        side = vec_norm(unreal.Vector(s_to_e.y * up.z - s_to_e.z * up.y, s_to_e.z * up.x - s_to_e.x * up.z, s_to_e.x * up.y - s_to_e.y * up.x))
        e_cam = epos + side * 340.0 + s_to_e * 110.0 + up * 65.0
        render_shot(world, "ue_earth_hero.png", e_cam, epos, fov=36.0, exposure_bias=0.0)

        # 2. Saturn hero shot (oblate gas giant + full Cassini-Division rings + ring shadows!)
        spos, s_to_s, _ = aim_sun_light("Saturn", base_intensity=3.2)
        s_side = vec_norm(unreal.Vector(s_to_s.y * up.z - s_to_s.z * up.y, s_to_s.z * up.x - s_to_s.x * up.z, s_to_s.x * up.y - s_to_s.y * up.x))
        s_cam = spos - s_to_s * 2400.0 + s_side * 3800.0 + up * 1650.0
        render_shot(world, "ue_saturn_hero.png", s_cam, spos, fov=38.0, exposure_bias=-0.1)

        # 3. Jupiter hero shot (full banded gas giant + Great Red Spot + subtle atmosphere)
        jpos, s_to_j, _ = aim_sun_light("Jupiter", base_intensity=3.2)
        j_side = vec_norm(unreal.Vector(s_to_j.y * up.z - s_to_j.z * up.y, s_to_j.z * up.x - s_to_j.x * up.z, s_to_j.x * up.y - s_to_j.y * up.x))
        j_cam = jpos - s_to_j * 2850.0 + j_side * 2850.0 + up * 680.0
        render_shot(world, "ue_jupiter_hero.png", j_cam, jpos, fov=38.0, exposure_bias=-0.1)

        # 4. Sun hero shot (full fiery photosphere + Fresnel limb darkening + corona bloom)
        sun_cam = sun_pos + unreal.Vector(34000.0, 16000.0, 8800.0)
        render_shot(world, "ue_sun_hero.png", sun_cam, sun_pos, fov=36.0, exposure_bias=-2.1)

        # 5. Mars hero shot (full red planet + south polar cap + thin dusty limb)
        mpos, s_to_m, _ = aim_sun_light("Mars", base_intensity=3.6)
        m_side = vec_norm(unreal.Vector(s_to_m.y * up.z - s_to_m.z * up.y, s_to_m.z * up.x - s_to_m.x * up.z, s_to_m.x * up.y - s_to_m.y * up.x))
        m_cam = mpos - s_to_m * 155.0 + m_side * 165.0 + up * 42.0
        render_shot(world, "ue_mars_hero.png", m_cam, mpos, fov=36.0, exposure_bias=0.0)

        # 6. Uranus hero shot (97.77 deg axial tilt + faint icy rings + cyan methane glow)
        upos, s_to_u, _ = aim_sun_light("Uranus", base_intensity=3.2)
        u_side = vec_norm(unreal.Vector(s_to_u.y * up.z - s_to_u.z * up.y, s_to_u.z * up.x - s_to_u.x * up.z, s_to_u.x * up.y - s_to_u.y * up.x))
        u_cam = upos - s_to_u * 950.0 + u_side * 1200.0 + up * 260.0
        render_shot(world, "ue_uranus_hero.png", u_cam, upos, fov=38.0, exposure_bias=0.0)

        # Reset viewport camera to Earth hero shot and save level
        aim_sun_light("Earth", base_intensity=3.8)
        les.save_current_level()
        log("Saved /Game/Maps/SolarSystem and finished rendering all hero shots!")
    finally:
        proc.terminate()


if __name__ == "__main__":
    main()
