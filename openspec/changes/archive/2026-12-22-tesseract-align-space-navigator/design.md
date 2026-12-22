# Design: tesseract-align-space-navigator

## Visual Language Alignment

- Uses the exact monochrome palette and GPU rendering technique of `TesseractField.qml`: warm white (`#fff4e6`) at center / active focus, cool white (`#deecff`) in the periphery, batched `Rectangle` quads for 32 dual-pass 4D edges (halo + crisp core), and cached base64 SVG radial glow sprites for luminous vertices and soft ambient bloom.
- **SpaceSphere.qml** keeps its exact filename and public property surface (`radius`, `light`, `glow`, `core`, `rim`, `content`, plus `phase` and `seed` for continuous 4D rotation) so the 9-file asset manifest (`internal/assets/assets_test.go`) stays unchanged while visually replacing the glass planet sphere with a true 4D rotating hypercube:
  - 16 vertices `(±0.5, ±0.5, ±0.5, ±0.5)` rotated continuously in `XW`, `YZ`, `ZW`, `XY` planes from `phase + seed`, plus an extra 4D twist impulse driven by `glow` (`bloom`) on workspace switch!
  - Double perspective projection (`wDist = 2.45 - 0.42 * bloomFactor`, `zDist = 3.6`), scaled cleanly to `radius * 0.88` so the hypercube fills the exact footprint previously occupied by the planet sphere without colliding with inner window shells.
  - Vertex pearl dots rendered as batched GPU `Rectangle`s, with cached radial glow halos enabled only on the focused/central hypercube (`glow > 0.25`) to keep peripheral nodes ultra-lightweight.
- **SpaceBody.qml**: removes `Wisp` solar-flare `PathPolyline` shapes and planetary rim corona; adds two sleek precessing tilted orbital hairline arcs (cached base64 SVG rings transformed by GPU `Scale` + `Rotation` from `phase`) around the central workspace hypercube, a subtle soft dark radial contrast scrim strictly behind the centered workspace numeral (`Text.PlainText`) so digits stay crisp over bright desktop windows in follow mode, and a 45°-rotated diamond active indicator.
- **SpaceSatellite.qml**: replaces the round `SpaceSphere` moon and round carried circle with a 45°-rotated luminous diamond core + cached radial halo + rotated diamond outline when carried, keeping `Ribbon` trails/streaks and `Text.PlainText` labels.
- **SpaceStage.qml**: adds a single shared `FrameAnimation` advancing `property real phase: 0` (passed to every `SpaceBody`), replacing per-item timers and keeping locked 60 FPS with minimal CPU.
