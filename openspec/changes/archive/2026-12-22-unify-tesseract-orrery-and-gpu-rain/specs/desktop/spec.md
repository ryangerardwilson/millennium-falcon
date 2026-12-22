## ADDED Requirements

### Requirement: Background, Super+T launcher, Musica center, and screensaver share the GPU 4D tesseract orrery, GPU matrix rain, and aligned central nucleus

`desktop/quickshell/omarchy-screensaver`, `desktop/quickshell/musica-underlay`, and `desktop/quickshell/omarchy-launcher` SHALL all use the GPU scene-graph `MatrixRain.qml` (translating cached glyph-atlas columns via `FrameAnimation` with zero software `Canvas`) and the GPU scene-graph `TesseractField.qml` (using cached GPU sprites and batched quads with zero software `Canvas`). `musica-underlay/shell.qml` and `omarchy-launcher/MusicaCenter.qml` SHALL render `TesseractField` centered on the screen at `(width / 2, height / 2)` with the same resting central glass circle radius (`0.056 * min(width, height)`) as `omarchy-launcher/shell.qml`'s `MusicaNucleus` and `omarchy-screensaver`'s `TesseractField`. When live Musica audio frames arrive, `TesseractField` SHALL animate the 4D tesseract polygon itself from the beat and 32-band spectrum—driving 4D perspective `wDist` telescoping and scale on kicks, 32-edge width/opacity modulation from the 32 bands, 16-vertex radial elastic displacement, frequency-coupled 4D rotation surges, and kick vertex sparks—in addition to the precessing orbital shells and central nucleus.

#### Scenario: All three Quickshell surfaces install GPU MatrixRain and TesseractField

- **GIVEN** the tesseract repository
- **WHEN** `install.sh` installs `omarchy-screensaver`, `musica-underlay`, and `omarchy-launcher`
- **THEN** each installed directory MUST contain GPU `MatrixRain.qml` and `TesseractField.qml` with no software `Canvas {`
- **AND** `musica-underlay/shell.qml` and `omarchy-launcher/MusicaCenter.qml` MUST render `TesseractField`

#### Scenario: Central glass circle aligns in position and size across all surfaces

- **GIVEN** `omarchy-launcher/shell.qml`, `omarchy-launcher/MusicaCenter.qml`, `musica-underlay/shell.qml`, and `omarchy-screensaver/shell.qml`
- **WHEN** the central nucleus geometry is inspected
- **THEN** `omarchy-launcher/shell.qml` MUST size `nucleusRadius` as `0.056 * shortSide`
- **AND** `TesseractField.qml` MUST default its resting nucleus radius to `0.056` of the stage short side centered at `(width * 0.5, height * 0.5)`

#### Scenario: Musica beats and 32-band spectrum drive the 4D tesseract polygon

- **GIVEN** `TesseractField.qml` receives live `playing: true`, `kick`, `bass`, `energy`, `levels`, and `peaks`
- **WHEN** `step()` advances a frame
- **THEN** the 4D projection distance `wDist`, hypercube `cubeScale`, 32 edges, and 16 vertices MUST respond to the beat and frequency bands alongside the orbital shells and nucleus
