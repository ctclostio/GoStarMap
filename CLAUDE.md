# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build / run

```bash
go run .                              # NOT `go run main.go` — sources span multiple files
go build -o gostarmap
./gostarmap                           # run from the repo root; shaders load via relative paths
./gostarmap --width 2560 --height 1440 --stars 250000 --fullscreen
go vet ./...
go test ./orbital/... ./internal/...  # only the headless-friendly subpackages
```

Dependency: `github.com/gen2brain/raylib-go/raylib` v0.55.1 via **cgo** (on Linux it compiles both X11 and Wayland GLFW backends unless `-tags x11` is set, so `libwayland-dev` and `libxkbcommon-dev` are needed alongside the X11/GL dev headers). Requires a C compiler. Go 1.21.

## Architecture

One Go module with three packages:

- **`package main`** (root): `main.go` (~1300 lines) holds types (`Star` / `Planet` / `Galaxy`), `GenerateGalaxy(targetStars int)` (procedural 100k-star galactic disk + bulge + spiral arms, plus 8 planets and 9 hand-placed named stars), the Sun and planet shader renderers, star LOD, camera/input via yaw+pitch scalars, `CheckTargeting` reticle hit-testing, the `teleport` helper, and the main game loop. `lighting_config.go` holds `LightingConfig`, the `lightingPresets` map, keyboard hot-reload, and `ApplyToShader` (which uses uniform locations cached on `PlanetRenderData`).
- **`orbital`**: Pure-Go astrophysics & ephemerides: exact IAU constants (`constants.go`), Newton-Raphson Kepler solver (`kepler.go`), JPL Standish Table 1 secular elements + analytical velocity + retarded light-time correction (`jpl_secular.go`), 4th-order Yoshida symplectic barycentric N-body integrator (`nbody.go`), Solar System body/moon/ring/atmosphere catalog + apparent magnitude (`bodies.go`), `TimeScaleInfo`, and `PositionToRenderUnits`.
- **`internal/celestial`**: Pure-Go stellar & minor-body physics: `SpectralType` + `RandomType`, Planckian blackbody RGB (`blackbody.go`), Pogson/Stefan-Boltzmann math (`magnitude.go`), 30 real J2000 stars + galactocentric barred-spiral Milky Way generator (`catalog.go`), Main Belt (with Kirkwood gaps) & Kuiper Belt (`belts.go`), `FormatNumber`.
- **`cmd/ephemeris-server`**: Zero-dependency localhost HTTP+JSON daemon (`/health`, `/catalog`, `/state`, `/belts`, `/milkyway`) exposing the Go physics engine to Unreal Engine 5.8 and other frontends.
- **`unreal/` (`GoStarMapUE.uproject`)**: Photorealistic Unreal Engine 5.8.3 frontend (no C++/MSVC needed — Python material/level builder `Scripts/build_solar_system.py`, custom UV meshes via `Scripts/generate_meshes.py`, live Go bridge `Scripts/live_bridge.py`). True 1:1 uniform scale (`KM_TO_UE = 0.01`, i.e., `100 km = 1 UE cm`) with Nanite disabled on imported spheres/rings so `SceneCapture2D` renders full-resolution geometry.

`shaders/` contains GLSL: `sun.vs/fs` (LDR-mapped procedural granulation/sunspots/chromosphere), `planet.vs/fs`, `planet_enhanced.fs` (preferred — `InitPlanetRenderer` falls back to `planet.fs` if it fails to load), `default.vs`. The `bloom_*.fs` files exist but their loader was removed when the dead bloom pipeline was deleted; they're staged for a future re-implementation.

## Coordinate and scale conventions (easy to break)

- Astronomy uses **Z-up**, raylib uses **Y-up**. `orbital.PositionToRenderUnits` swaps Y↔Z on output. Anything that bridges orbital math and raylib coordinates must go through it.
- `AUScale = 150.0` render units per AU. Stars are scaled by `LYScale = 50.0` units per light-year. The Sun sits at the origin with radius `SunRadiusUnits = 32.7` — *not* physically self-consistent with the AU scale, deliberately, for navigability. Note that because of this dual scale, nearby named stars (`4.24–11.9 ly` → `212–646` units) sit closer to the origin than the outer planets (`Jupiter`–`Neptune`).
- Simulation time is days since the **J2000.0 epoch** (Jan 1 2000, 12:00 TT). `TimeScale.TimeScale` is sim-days per real-second and may be **negative** (reverse time). The `[/]` clamp uses `|TimeScale|`. The `J` key resets `SimulationDays` to 0.

## Camera

Yaw and pitch are tracked as scalars (`yaw`, `pitch` locals in `main`). Each frame: mouse delta → update yaw/pitch → clamp pitch to ±~89.4° → derive `forward` (full 3D) and `right` (horizontal-only, derived from yaw alone). WASD moves `Position`; `Target` is rebuilt from `Position + forward` afterwards. This avoids the cross-product gimbal lock at zenith/nadir and keeps strafe motion level regardless of pitch.

## Performance shape

60 FPS budget at 1920×1080. The galaxy holds up to 100k stars but `MaxStarsPerFrame = 15000` and `MaxRenderDistance = 20000` cull aggressively in the main loop. Star LOD has four bands (full sphere → smaller sphere → tiny sphere → `DrawPoint3D`). `Star.Color` is precomputed at generation, so the per-frame star path doesn't do map lookups. Planet LOD reuses three pre-built sphere meshes (32/24/16 rings·slices) cached on `PlanetRenderData`. Per-frame planet shader uniforms split: globals (sunPosition, cameraPosition, lighting config) are written once before the per-planet loop; only color/radius/rotation are per-planet. Planet position/rotation updates are skipped while paused.

## CI

- `.github/workflows/lint.yml` runs `golangci-lint` (config in `.golangci.yml`) and `go test ./orbital/... ./internal/...` on push/PR.
- `.github/workflows/sonarcloud.yml` runs `go test -coverprofile=coverage.out` (with `continue-on-error`) and uploads to SonarCloud. Tests in `package main` won't run in CI because of the raylib loader; only the subpackage tests contribute to coverage.

## When extending

- New testable helpers that don't need raylib should live in `internal/celestial` (or a sibling `internal/...` package) so they stay testable in CI.
- New orbital-math features go in `orbital`. Keep that package raylib-free.
- New time-system features must respect that `TimeScale` can be negative.
- New camera features must update both `yaw`/`pitch` and `camera.Target`/`Position` (the `teleport` helper is the model).
