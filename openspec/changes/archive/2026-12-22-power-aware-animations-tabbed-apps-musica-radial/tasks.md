# Tasks

- [x] Add `desktop/quickshell/omarchy-bar/power-state.sh` and wire it into `omarchy-bar/status.sh`, `musica-underlay/shell.qml`, and `launch-or-focus.sh`.
- [x] Add `property bool animating: true` to `TesseractField.qml` and `MatrixRain.qml` across all 3 surfaces, and gate continuous animations on AC power in `musica-underlay/shell.qml`, `omarchy-screensaver/status.sh`, and `omarchy-screensaver/shell.qml`.
- [x] Remove `Super+A` from `hypr/tesseract.lua`, `~/.config/hypr/bindings.{lua,conf}`, and `omarchy-launcher/shell.qml`; add `"apps"` to `centers` (`["tmux", "apps", "musica", "slack"]`) with a tabbable top strip in `omarchy-launcher/shell.qml`.
- [x] Align `omarchy-launcher/MusicaCenter.qml` cassette and song menu with the `RingField` + `OrbitTile` radial set.
- [x] Add Go tests covering `power-state.sh` (AC detection, `< 10%` red shader activate/enforce/restore), AC-gated animations, `Super+T` tabbed apps / `Super+A` removal, and radial Musica menu.
- [x] Validate & archive OpenSpec, run `GOWORK=off go test ./...`, bump version, commit, push, install, re-snapshot rig, and visually verify live surfaces.
