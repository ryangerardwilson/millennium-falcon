# Proposal: Power-aware animations, tabbed Apps in Super+T, radial Musica menu, and <10% battery red shader

## Why
1. Continuous GPU animations in the desktop background (`musica-underlay`) and screensaver (`omarchy-screensaver`) should only run while AC power is connected so battery life is preserved when unplugged.
2. Having a separate `Super+A` launcher duplicates the `Super+T` radial interface. Making `Apps` a tabbable view inside `Super+T` unifies `TMUX`, `APPS`, `MUSICA`, and `SLACK` under one shortcut (`Super+T` + `Tab`/`Shift+Tab`).
3. In `Musica`, the cassette and song menu currently renders as a single-line terminal box across the visualizer rather than matching the orbital radial set (`RingField` + `OrbitTile`) used by `TMUX` sessions and `APPS`.
4. When battery drops below 10%, activating the exact red screen shader used by the Shader app (`apply-screen-shader.sh apply red`) provides an unmistakable system-wide visual warning.

## What Changes
- **AC-gated animations**: Add `property bool animating: true` to `TesseractField.qml` and `MatrixRain.qml` (kept byte-identical across all 3 surfaces), poll AC power via `desktop/quickshell/omarchy-bar/power-state.sh` in `musica-underlay/shell.qml` and via `omarchy-screensaver/status.sh` in `omarchy-screensaver/shell.qml`, and pause/hide continuous animations when unplugged.
- **Low-battery `< 10%` red shader**: `power-state.sh` (invoked continuously by `omarchy-bar/status.sh` and `musica-underlay/shell.qml`) applies `red` via `~/.config/hypr/apply-screen-shader.sh apply red` whenever battery capacity is `< 10%`, persists the prior shader in `~/.local/state/hypr/low-battery-red-shader`, keeps it enforced across workspace switches (`launch-or-focus.sh`), and restores the prior shader once battery reaches `>= 10%`.
- **Tabbable Apps in `Super+T`, remove `Super+A`**: Add `"apps"` to `centers` (`["tmux", "apps", "musica", "slack"]`) in `omarchy-launcher/shell.qml`, enable `Tab`/`Shift+Tab` switching across all 4 tabs, add a clean top-center tab bar (`TMUX · APPS · MUSICA · SLACK`), remove the `Super+A` shortcut in `shell.qml`, `hypr/tesseract.lua` (`hl.unbind("SUPER + A")`), and Hyprland bindings.
- **Radial Musica menu**: Update `omarchy-launcher/MusicaCenter.qml` so the cassette and track menu (`dialShown`) renders using the exact same `RingField` + `OrbitTile` radial set and centered title stack as `TMUX` sessions and `APPS`, with click/hover selection and arrow/hjkl navigation.
