# Tasks: style-system-vitals-like-world-clock

- [x] 1. Restyle `desktop/quickshell/omarchy-launcher/SystemVitals.qml` to match `WorldClock.qml` with no border or background fill.
- [x] 2. Pass `accent: root.accent` and match `anchors.bottomMargin: 22` in `desktop/quickshell/omarchy-launcher/shell.qml`.
- [x] 3. Update `system_vitals_test.go` to assert the borderless `WorldClock`-style layout.
- [x] 4. Run `GOWORK=off go test ./...`, archive OpenSpec change, bump patch version, push, and install `tesseract`.
