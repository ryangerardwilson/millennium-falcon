# Tasks

- [x] Create `desktop/omarchy/plugins/tesseract.audio/` (`manifest.json`, `Model.js`, `Panel.qml`) cloned from Omarchy 4.6.0 `omarchy.audio` with hidden 0x0 bar button, screen-centered `KeyboardPanel`, and multi-port sink rows (`Headphones` / `Speakers`).
- [x] Update `install.sh` to install `desktop/omarchy/plugins/tesseract.*` into `~/.config/omarchy/plugins/` and rescan plugins.
- [x] Add tests in `install_test.go` covering `tesseract.audio` manifest/panel contract and installation.
- [x] Bump `internal/version/version.go`, validate & archive OpenSpec, run `GOWORK=off go test ./...`, commit, push, install, switch bar from `omarchy.audio` to `tesseract.audio`, re-snapshot rig, and verify live centering & headphone detection.
