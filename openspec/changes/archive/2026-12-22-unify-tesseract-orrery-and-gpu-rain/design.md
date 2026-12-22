# Design: unify-tesseract-orrery-and-gpu-rain

## Unified Geometry

- Reference scale: `side = field.refSide > 0 ? field.refSide : Math.min(width, height)`.
- Center: `(width * 0.5, height * 0.5)` when `driftEnabled` is `false` (default across `musica-underlay`, `MusicaCenter`, and `omarchy-screensaver`); optional gentle Lissajous drift (`±12px` x, `±7px` y) when `driftEnabled` is `true`.
- Resting central glass circle radius: `nucleusRatio = 0.056` (`0.056 * side`, matching `panel.nucleusRadius = 0.056 * shortSide` in `omarchy-launcher/shell.qml` so the `MusicaNucleus` in the Super+T tmux radial matches the exact position and diameter of `TesseractField`'s nucleus in the background, Musica center, and screensaver).

## 4D Tesseract Polygon Beat & Spectrum Reactivity

- Smooth 32 per-edge bands (`edgeBand[0..31]`, `edgePeak[0..31]`) directly from `levels[0..31]` and `peaks[0..31]` (perfect 1-to-1 match with the 32 hypercube edges).
- **Kick 4D Eversion Punch**: `wDist = Math.max(1.62, 2.45 - 0.12 * breath - 0.22 * swell - 0.52 * kick)` and `cubeScale = side * 0.215 * (1 + 0.035 * breath + 0.14 * swell + 0.30 * kick)`.
- **16-Vertex Elastic Radial Flex**: Each vertex `i` pairs bands `2*i` and `2*i+1`, displacing its 4D position radially by `1 + 0.18 * vBand + 0.14 * kick * (0.6 + 0.4 * vPeak)` before 4D→3D→2D projection.
- **Per-Edge Spectrum Modulation**: Edge `i` modulates core width, core opacity, and halo opacity from `edgeBand[i]` and `edgePeak[i]` plus global `kick`.
- **Frequency-Coupled 4D Rotation & Kick Spark Cascade**: Sub-bass/kick surges `XW`, low-mids drive `YZ`, mids drive `ZW`, highs drive `XY` and edge-hopping photons; rising kicks inject spark bursts into vertices.

## Performance Architecture

- Identical GPU-batched `TesseractField.qml` and GPU glyph-atlas `MatrixRain.qml` across `omarchy-screensaver`, `musica-underlay`, and `omarchy-launcher` (zero `Canvas`, zero per-frame `Shape.CurveRenderer` tessellation, zero per-frame `QColor` allocations).
- `musica-underlay` stays calm when `panel.covered` is true (`kick: 0`, `drive: 0`, `playing: root.playing && !panel.covered`).
