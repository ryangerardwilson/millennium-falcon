# Proposal: tesseract-align-space-navigator

## Why

The desktop background (`musica-underlay`), Musica center (`omarchy-launcher`), and screensaver (`omarchy-screensaver`) now share a unified monochrome GPU **4D rotating tesseract** visual language with precessing orbital hairlines and no dark-glass circles, while the workspace switch overlay (`quickshell/space-navigator`, triggered on `Super+Shift+H/L` and `tesseract open space`) still draws round planetary glass spheres with crescent highlights, solar-flare wisps, and round moons. Replacing the planetary visuals with GPU 4D tesseract hypercubes, geometric diamond window nodes, and gyroscopic orbital hairlines makes workspace switching feel visually and kinetically consistent with the rest of Tesseract.

## What Changes

- Replace the planetary sphere in `quickshell/space-navigator/SpaceSphere.qml` with a GPU-batched 4D rotating hypercube (16 vertices, 32 dual-pass glowing edges, 4D→3D→2D double perspective projection, bloom-driven 4D eversion twist, and zero dark-glass circles or software `Canvas`).
- Update `quickshell/space-navigator/SpaceBody.qml` to remove solar-flare `Wisp` filaments and planetary rim corona, instead framing the selected workspace's 4D hypercube with delicate precessing 3D gyroscopic orbital hairlines, centered plain-text workspace numeral, and a geometric diamond active marker.
- Update `quickshell/space-navigator/SpaceSatellite.qml` to render each window node as a luminous 45°-rotated geometric diamond vertex (with a concentric diamond frame when carried) instead of a round moon sphere, while preserving trails, rush streaks, and plain-text labels.
- Add a single shared `FrameAnimation`-driven `phase` clock in `quickshell/space-navigator/SpaceStage.qml` passed to `SpaceBody` so all workspace hypercubes tumble smoothly at 60 FPS with minimal overhead, while preserving follow-mode snap timing, transparent void clearing, and every `internal/assets/assets_test.go` invariant.

## Non-goals

- Changing Hyprland keybindings, `hold-workspace-planets.sh`, `SpaceNavigator.qml` data/IPC/keys, or `shell.qml` layer-shell rules.
- Introducing Qt Quick 3D or adding/removing files from the 9-file `quickshell/space-navigator/` manifest.

## Affected Capabilities

- `space`
