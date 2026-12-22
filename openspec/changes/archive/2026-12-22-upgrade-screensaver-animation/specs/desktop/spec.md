## ADDED Requirements

### Requirement: The Quickshell screensaver renders an interactive 4D tesseract orrery across every screen

`desktop/quickshell/omarchy-screensaver/shell.qml` SHALL render a fullscreen `PanelWindow` (`WlrLayer.Top`, `WlrKeyboardFocus.Exclusive`, `WlrLayershell.namespace: "omarchy-screensaver"`) for every screen in `Quickshell.screens` via `Variants`. Each screen SHALL display `TesseractField` (a monochrome 4D rotating hypercube with 16 vertices, 32 depth-sorted edges, edge-traveling light pulses, a 3D perspective starfield, precessing 3D orbital shells with electrons, warm core bloom, and expanding harmonic ripples) layered over music-reactive `MatrixRain`. The screensaver SHALL passively watch `$XDG_RUNTIME_DIR/musica/control.sock` (`watch\n`) without sending playback keys or starting/stopping `musica serve`, driving both `TesseractField` and `MatrixRain` from live playback frames and kicks while keeping continuous autonomous motion when no track is playing. Time, date, AI activity, optional now-playing title, and `CPU`/`MEM`/`DSK`/`BAT` vitals SHALL float unobstructed in borderless typographic HUD blocks outside the center stage, and any key press, pointer motion, click, or wheel event after the arming delay SHALL dismiss the screensaver.

#### Scenario: Screensaver installs all animation and HUD components

- **GIVEN** the tesseract repository
- **WHEN** `install.sh` installs `desktop/quickshell/omarchy-screensaver` into `~/.config/quickshell/omarchy-screensaver`
- **THEN** `shell.qml`, `TesseractField.qml`, `MatrixRain.qml`, `CornerTicks.qml`, and executable `status.sh` MUST be installed
- **AND** `shell.qml` MUST instantiate `PanelWindow` per screen via `Variants { model: Quickshell.screens }`
- **AND** `shell.qml` MUST render `TesseractField` and `MatrixRain` and watch `control.sock` passively

#### Scenario: Screensaver animates continuously without active music

- **GIVEN** `musica serve` is not running or no track is playing
- **WHEN** `omarchy-screensaver` runs
- **THEN** `TesseractField` MUST continue rotating the 4D hypercube, precessing the 3D orbital shells, advancing edge pulses, drifting the starfield, and emitting periodic subtle ripples
- **AND** `shell.qml` MUST NOT start `musica serve` or send playback control commands

#### Scenario: Screensaver reacts to live musica frames and dismisses on input

- **GIVEN** `omarchy-screensaver` is armed and `musica serve` streams audio frames with `state: "playing"`
- **WHEN** a frame arrives with `thump`, `levels`, `peaks`, `bass`, and `energy`
- **THEN** `TesseractField` and `MatrixRain` MUST receive the live kick and band signal
- **AND** any key press, mouse movement, click, or wheel input MUST quit the screensaver
