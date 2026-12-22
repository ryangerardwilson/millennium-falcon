# Design: upgrade-screensaver-animation

## Visual & Motion Language

- Matches `MusicaOrbit.qml` and `SpaceStage.qml` monochrome palette: pure obsidian `#000000` backdrop with faint breathing wallpaper (`@HOME@/.config/omarchy/current/background`), warm white (`rgba(255, 244, 230)`) toward energetic cores/near geometry, cool white (`rgba(222, 236, 255)`) toward outer rims/far depth, and muted `#707070` / `#ffffff` tabular `JetBrainsMono Nerd Font` typography.
- **TesseractField.qml** renders in a single hardware/2D QtQuick `Canvas` driven by `FrameAnimation` (avoiding per-frame `QtQuick.Shapes` curve re-tessellation CPU spikes):
  1. Slow Lissajous center drift (`±18px` x, `±10px` y) to prevent static burn-in.
  2. Multi-stop warm radial core aura modulated by continuous `breath`, `glow`, and `kick`.
  3. 3D perspective starfield (72 depth-cycled particles) that subtly streaks radially during `kick`.
  4. Expanding harmonic shockwave rings triggered by `musica` kicks or periodic idle breathing (~5.5s).
  5. Six precessing 3D tilted orbital shells with back-half (`z < 0`) rendering behind the tesseract and front-half (`z >= 0`) rendering in front, each carrying a glowing electron with a 5-dot fading comet trail.
  6. True 4D hypercube (16 vertices `(±1, ±1, ±1, ±1)`, 32 edges differing by 1 bit) rotating continuously in four planes (`XW`, `YZ`, `ZW`, `XY`) at irrational speed ratios, projected 4D→3D→2D with double perspective. Ultra-subtle smoked-glass cell facets (`alpha <= 0.038`), depth-sorted dual-pass luminous edges (halo + crisp core), 8 autonomous edge-hopping light pulses with comet trails and arrival vertex sparks, depth-sorted glowing glass vertices, and a delicate dark-glass inner core.
- **MatrixRain.qml** adopts `musica-underlay/MatrixRain.qml`'s `drive` parameter so music kicks stretch tails, increase speed, and brighten glyphs.
- **Floating Borderless HUD**:
  - `CornerTicks` frames the viewport at subtle opacity (`0.22`).
  - Bottom-left: large tabular `HH:mm` with dimmed inline `:ss`, crisp hairline rule, date + `AI working/total`, and optional `♪ <title>` when music is playing.
  - Bottom-right: four borderless typographic columns (`Cpu`, `Mem`, `Disk`, `Bat`) separated by `1px` `rgba(255, 255, 255, 0.15)` vertical hairlines with subtle `2px` bottom progress hairlines, matching `WorldClock`/`SystemVitals`.

## Socket & Lifecycle Safety

- Uses the same passive `Socket` + `SplitParser` + `Qt.callLater(root.drop)` error teardown as `musica-underlay/shell.qml` so closing an unreachable socket never crashes Quickshell.
- `Variants { model: Quickshell.screens }` ensures every monitor is covered and shares a single `root` socket/status/timer state.
- Arming delay (`700ms`) prevents launch keystrokes or initial pointer hover events from immediately exiting.
