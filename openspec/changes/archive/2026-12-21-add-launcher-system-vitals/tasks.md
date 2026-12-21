## Tasks

- [x] Validate the OpenSpec change with `npm exec -- openspec validate add-launcher-system-vitals --strict --no-interactive`.
- [x] Implement `desktop/quickshell/omarchy-launcher/system-vitals.py` with CPU, memory, disk, and battery exact readings and percentages, plus graceful fallbacks.
- [x] Implement `desktop/quickshell/omarchy-launcher/SystemVitals.qml` matching the Super+T dark-glass panel chrome and wire it above `SlackNotifications` in `desktop/quickshell/omarchy-launcher/shell.qml`.
- [x] Add automated Go tests covering `system-vitals.py` (with battery, without battery, energy vs charge sysfs) and launcher wiring/install, and run `GOWORK=off go test ./...`.
- [x] Verify QML syntax with `qmllint`, sync the updated launcher files to `~/.config/quickshell/omarchy-launcher/`, and verify live rendering.
