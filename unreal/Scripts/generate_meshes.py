"""Generate clean UV-mapped .obj meshes for GoStarMapUE.

1. unit_sphere.obj — high-density UV sphere (radius 100 UE cm = 1 m default
   unit sphere when scaled uniformly in cm) with exact equirectangular UVs
   matching NASA / Solar System Scope textures (U: longitude 0..1, V: 0 top..1 bottom).
2. saturn_ring.obj — flat annulus in the XY plane with inner=74500/60268=1.2361
   and outer=136775/60268=2.2695 normalized to Saturn's equatorial radius (100 cm),
   with radial U coordinate in [0, 1] matching 2k_saturn_ring_alpha.png.
"""
import math
from pathlib import Path

OUT_DIR = Path(r"x:\Sandbox\GoStarMap\assets\meshes")
OUT_DIR.mkdir(parents=True, exist_ok=True)


def write_sphere(path: Path, radius: float = 100.0, stacks: int = 64, slices: int = 128) -> None:
    verts = []
    norms = []
    uvs = []
    faces = []

    for i in range(stacks + 1):
        v = i / stacks
        phi = v * math.pi  # 0 at north pole (+Z), pi at south pole (-Z)
        sin_p = math.sin(phi)
        cos_p = math.cos(phi)
        for j in range(slices + 1):
            u = j / slices
            theta = u * 2.0 * math.pi
            nx = sin_p * math.cos(theta)
            ny = -sin_p * math.sin(theta)  # LH Z-up matches astronomical prograde
            nz = cos_p
            verts.append((nx * radius, ny * radius, nz * radius))
            norms.append((nx, ny, nz))
            # OBJ V=1 is top of texture; Unreal flips V on import appropriately.
            uvs.append((u, 1.0 - v))

    stride = slices + 1
    for i in range(stacks):
        for j in range(slices):
            a = i * stride + j + 1
            b = a + 1
            c = (i + 1) * stride + j + 1
            d = c + 1
            if i != 0:
                faces.append((a, c, b))
            if i != stacks - 1:
                faces.append((b, c, d))

    with path.open("w", encoding="utf-8") as f:
        f.write("# Equirectangular unit sphere (r=100 cm, LH Z-up)\n")
        for x, y, z in verts:
            f.write(f"v {x:.6f} {y:.6f} {z:.6f}\n")
        for u, v in uvs:
            f.write(f"vt {u:.6f} {v:.6f}\n")
        for nx, ny, nz in norms:
            f.write(f"vn {nx:.6f} {ny:.6f} {nz:.6f}\n")
        for i1, i2, i3 in faces:
            f.write(f"f {i1}/{i1}/{i1} {i2}/{i2}/{i2} {i3}/{i3}/{i3}\n")


def write_ring(path: Path, inner_ratio: float, outer_ratio: float, base_radius: float = 100.0, segs: int = 180) -> None:
    r_in = inner_ratio * base_radius
    r_out = outer_ratio * base_radius
    verts = []
    uvs = []
    faces = []

    for i in range(segs + 1):
        t = i / segs
        ang = t * 2.0 * math.pi
        ca, sa = math.cos(ang), math.sin(ang)
        verts.append((r_in * ca, r_in * sa, 0.0))
        uvs.append((0.0, t))
        verts.append((r_out * ca, r_out * sa, 0.0))
        uvs.append((1.0, t))

    for i in range(segs):
        a = i * 2 + 1
        b = a + 1
        c = a + 2
        d = a + 3
        faces.append((a, b, c))
        faces.append((b, d, c))

    with path.open("w", encoding="utf-8") as f:
        f.write("# Radial UV planetary ring annulus (XY plane, Z normal)\n")
        for x, y, z in verts:
            f.write(f"v {x:.6f} {y:.6f} {z:.6f}\n")
        for u, v in uvs:
            f.write(f"vt {u:.6f} {v:.6f}\n")
        f.write("vn 0.0 0.0 1.0\n")
        for i1, i2, i3 in faces:
            f.write(f"f {i1}/{i1}/1 {i2}/{i2}/1 {i3}/{i3}/1\n")


if __name__ == "__main__":
    sphere_path = OUT_DIR / "unit_sphere.obj"
    ring_path = OUT_DIR / "saturn_ring.obj"
    write_sphere(sphere_path)
    # Saturn: inner C-ring 74,500 km, outer A-ring 136,775 km, R_eq 60,268 km
    write_ring(ring_path, 74500.0 / 60268.0, 136775.0 / 60268.0)
    # Generic ring for Uranus / Neptune / Jupiter faint rings
    write_ring(OUT_DIR / "uranus_ring.obj", 41837.0 / 25559.0, 51149.0 / 25559.0)
    print(f"Generated {sphere_path} ({sphere_path.stat().st_size:,} bytes)")
    print(f"Generated {ring_path} ({ring_path.stat().st_size:,} bytes)")
