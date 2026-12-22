## MODIFIED Requirements

### Requirement: Background, Super+T launcher, Musica center, and screensaver share the GPU 4D tesseract orrery, GPU matrix rain, and aligned central nucleus

`desktop/quickshell/omarchy-screensaver`, `desktop/quickshell/musica-underlay`, and `desktop/quickshell/omarchy-launcher` SHALL all use the GPU scene-graph `MatrixRain.qml` (translating cached glyph-atlas columns via `FrameAnimation` with zero software `Canvas`) and the GPU scene-graph `TesseractField.qml` (using cached GPU sprites and batched quads with zero software `Canvas`). `musica-underlay/shell.qml`, `omarchy-launcher/MusicaCenter.qml`, and `omarchy-screensaver/shell.qml` SHALL render `TesseractField` centered on the screen at `(width / 2, height / 2)` without a central dark-glass circle (`nucleus`). `omarchy-launcher/shell.qml` SHALL NOT render `MusicaNucleus` in the `tmux` radial, instead displaying the centered title and status stack directly in the center of the radial ring. When live Musica audio frames arrive, `TesseractField` SHALL animate the 4D tesseract polygon itself from the beat and 32-band spectrum—driving 4D perspective `wDist` telescoping and scale on kicks, 32-edge width/opacity modulation from the 32 bands, 16-vertex radial elastic displacement, frequency-coupled 4D rotation surges, and kick vertex sparks—in addition to the precessing orbital shells.

#### Scenario: All three Quickshell surfaces install GPU MatrixRain and TesseractField

- **GIVEN** the tesseract repository
- **WHEN** `install.sh` installs `omarchy-screensaver`, `musica-underlay`, and `omarchy-launcher`
- **THEN** each installed directory MUST contain identical GPU `MatrixRain.qml` and `TesseractField.qml` with no software `Canvas {` and no `id: nucleus` circle
- **AND** `musica-underlay/shell.qml` and `omarchy-launcher/MusicaCenter.qml` MUST render `TesseractField`

#### Scenario: Central glass circle aligns in position and size across all surfaces

- **GIVEN** `omarchy-launcher/shell.qml`, `omarchy-launcher/MusicaCenter.qml`, `musica-underlay/shell.qml`, and `omarchy-screensaver/shell.qml`
- **WHEN** the center of each surface is inspected
- **THEN** `omarchy-launcher/shell.qml` MUST NOT instantiate `MusicaNucleus` and `centerStack` MUST display the session title and status centered inside the radial ring
- **AND** `TesseractField.qml` MUST center the 4D hypercube at `(width * 0.5, height * 0.5)` without a dark-glass central circle

#### Scenario: Musica beats and 32-band spectrum drive the 4D tesseract polygon

- **GIVEN** `TesseractField.qml` receives live `playing: true`, `kick`, `bass`, `energy`, `levels`, and `peaks`
- **WHEN** `step()` advances a frame
- **THEN** the 4D projection distance `wDist`, hypercube `cubeScale`, 32 edges, and 16 vertices MUST respond to the beat and frequency bands alongside the orbital shells
