## ADDED Requirements

### Requirement: Continuous background and screensaver animations are contingent on AC power
`TesseractField.qml` and `MatrixRain.qml` SHALL expose `property bool animating: true` gating their `FrameAnimation` and `Timer` loops while remaining byte-identical across `omarchy-screensaver`, `musica-underlay`, and `omarchy-launcher`.

`musica-underlay/shell.qml` and `omarchy-screensaver/shell.qml` SHALL determine AC charger presence (`on_ac`: `true` on desktop hosts with no `BAT*`, `true` when any `Mains` power supply has `online == 1`, `false` when unplugged/discharging):
- On AC power (`on_ac == true`), continuous background and screensaver animations (`TesseractField`, `MatrixRain`, and screensaver backdrop pulse) SHALL run.
- On battery (`on_ac == false`), continuous animations SHALL pause/hide so background and screensaver surfaces do not run continuous GPU animation loops while unplugged (the screensaver SHALL continue showing static time, date, and vitals).

#### Scenario: Unplugged laptop pauses background and screensaver animations
- **GIVEN** a laptop with a battery and `Mains` `online == 0` (`Discharging`)
- **WHEN** `power-state.sh` and `omarchy-screensaver/status.sh` report power state
- **THEN** both MUST report `"on_ac":false`
- **AND** `musica-underlay/shell.qml` and `omarchy-screensaver/shell.qml` MUST bind their `TesseractField` and `MatrixRain` animation loops to `root.onAC`

### Requirement: Low battery below 10% activates the red screen shader throughout
`desktop/quickshell/omarchy-bar/power-state.sh` (invoked periodically by `omarchy-bar/status.sh` and `musica-underlay/shell.qml`) SHALL monitor battery capacity:
- Whenever a battery is present and its capacity is strictly below `10` (`0..9`), `power-state.sh` SHALL activate the `red` shader via `~/.config/hypr/apply-screen-shader.sh apply red`, record the prior shader in `~/.local/state/hypr/low-battery-red-shader`, and keep `red` applied.
- While `~/.local/state/hypr/low-battery-red-shader` exists, `desktop/quickshell/omarchy-launcher/launch-or-focus.sh` MUST NOT clear `decoration:screen_shader` on workspace switches.
- Once battery capacity returns to `>= 10`, `power-state.sh` SHALL remove `~/.local/state/hypr/low-battery-red-shader` and restore the saved prior shader if `red` is still active.

#### Scenario: Battery below 10% activates red shader and restores once >= 10%
- **GIVEN** a fake `POWER_SUPPLY_DIR` with `BAT0/capacity = 9` and a shader helper recording calls
- **WHEN** `power-state.sh` runs
- **THEN** it MUST invoke `<shader-helper> apply red` and create `low-battery-red-shader`
- **AND** when `BAT0/capacity` rises to `10` and `power-state.sh` runs again, it MUST remove `low-battery-red-shader` and restore the previous shader

### Requirement: Apps live inside Super+T as a tabbable view with no standalone Super+A menu
`hypr/tesseract.lua` SHALL unbind `SUPER + A` (`hl.unbind("SUPER + A")`).
`desktop/quickshell/omarchy-launcher/shell.qml` SHALL include `"apps"` in its tabbable `centers` list (`["tmux", "apps", "musica", "slack"]`), SHALL allow `Tab` and `Shift+Tab` to cycle across all four views (`tmux`, `apps`/`shaders`, `musica` outside prompts, and `slack`), SHALL display a top tab strip for those centers, and SHALL NOT map `Super+A` inside `modeForKey`.

#### Scenario: Super+T cycles TMUX, APPS, MUSICA, and SLACK via Tab
- **GIVEN** `omarchy-launcher/shell.qml` and `hypr/tesseract.lua` are installed
- **WHEN** inspecting `centers`, `tabCenter`, and `hypr/tesseract.lua`
- **THEN** `centers` MUST be `["tmux", "apps", "musica", "slack"]`
- **AND** `Tab`/`Shift+Tab` MUST cycle from `apps` as well as `tmux`, `musica`, and `slack`
- **AND** `hypr/tesseract.lua` MUST unbind `SUPER + A`

### Requirement: Musica cassette and song menu aligns with the launcher radial set
`desktop/quickshell/omarchy-launcher/MusicaCenter.qml` SHALL render its open cassette and song menu (`dialShown`) using `RingField` and `OrbitTile` arranged on the same radial orbit geometry (`stageSize`, `orbitRadius`, `tileSize`) and centered title/divider/subtitle stack as the `TMUX` session and `APPS` radials, layered over `TesseractField`.

#### Scenario: Musica menu uses RingField and OrbitTile on matching radial geometry
- **GIVEN** `desktop/quickshell/omarchy-launcher/MusicaCenter.qml` is installed
- **WHEN** inspecting the cassette/track menu UI
- **THEN** it MUST render `RingField` and `OrbitTile` over `center.frame.rows` with matching `orbitRadius` and `tileSize` geometry passed from `shell.qml`
