# Design: Power-aware animations, tabbed Apps, radial Musica, and low-battery red shader

## Power State & Low-Battery Red Shader
- `desktop/quickshell/omarchy-bar/power-state.sh` inspects `/sys/class/power_supply` (overridable via `POWER_SUPPLY_DIR` for tests):
  - `on_ac`: `true` if no `BAT*` exists, or if any `type == "Mains"` supply has `online == 1` (falling back to `battery_status != "Discharging"` if no `Mains` supply is present).
  - `low_battery`: `true` iff a battery exists and numeric `capacity < 10`.
  - When `POWER_STATE_APPLY_SHADER=1` (default) and `SHADER_HELPER` (`~/.config/hypr/apply-screen-shader.sh`) is executable:
    - If `low_battery` is true: save current shader to `${SHADER_STATE_DIR}/low-battery-red-shader` (if absent) and apply `red` whenever current shader != `red`.
    - If `low_battery` is false and the marker exists: remove the marker and restore the saved previous shader if current shader is still `red`.
- Both `omarchy-bar/status.sh` (3s poll) and `musica-underlay/shell.qml` (2s poll) invoke `power-state.sh`. `omarchy-launcher/launch-or-focus.sh` skips clearing `screen_shader` while `${SHADER_STATE_DIR}/low-battery-red-shader` exists.

## AC-Gated Continuous Animations
- `MatrixRain.qml` and `TesseractField.qml` both expose `property bool animating: true` gating their `FrameAnimation`/`Timer` blocks (all 3 copies stay byte-identical).
- `musica-underlay/shell.qml` binds `PanelWindow.visible`, `MatrixRain.animating`, `Loader.active`, `layoutTick` timer, and `kick` `FrameAnimation` to `root.onAC`.
- `omarchy-screensaver/status.sh` emits `"on_ac"`, and `omarchy-screensaver/shell.qml` binds `MatrixRain` (`visible` & `animating`), `TesseractField` (`visible` & `animating`), backdrop opacity animation, and `kick` `FrameAnimation` to `root.onAC` while keeping static clock/vitals visible on battery.

## Unified Tabbable `Super+T` (No `Super+A`)
- `hypr/tesseract.lua` unbinds `SUPER + A` (`hl.unbind("SUPER + A")`), and live `~/.config/hypr/bindings.{lua,conf}` drop the `SUPER + A` binding.
- `omarchy-launcher/shell.qml` defines `centers: ["tmux", "apps", "musica", "slack"]`, handles `Tab`/`Shift+Tab` in `tmux`, `apps`, `shaders`, `musica` (outside prompts), and `slack`, drops `Key_A` from `modeForKey`, and displays a subtle clickable tab bar at top-center.

## Radial Musica Cassette & Song Menu
- `MusicaCenter.qml` receives `orbitRadius`, `tileSize`, and `stageSize` from `shell.qml` (with matching fallback formulas) and renders `center.frame.rows` (up to 9 cassettes or tracks) around `RingField` using `OrbitTile` and the same centered title/divider/subtitle stack as `TMUX` and `APPS`, layered over `TesseractField`.
- Clicking a tile steps `musica serve` to that index or sends `enter` if already selected; prompts and downloads stay in a compact bottom-aligned overlay box clear of the ring.
