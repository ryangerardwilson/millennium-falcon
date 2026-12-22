# Tasks: upgrade-screensaver-animation

- [x] 1. Upgrade `desktop/quickshell/omarchy-screensaver/MatrixRain.qml` with music-driven `drive` support and add `CornerTicks.qml`.
- [x] 2. Implement `desktop/quickshell/omarchy-screensaver/TesseractField.qml` with the 4D rotating hypercube, depth-sorted edges/vertices, edge-traveling pulses, 3D starfield, precessing 3D orbital shells, core bloom, and harmonic ripples.
- [x] 3. Redesign `desktop/quickshell/omarchy-screensaver/shell.qml` with multi-screen `Variants`, passive `musica` socket reactivity, `TesseractField`, and borderless floating HUD.
- [x] 4. Add `screensaver_test.go` and run `GOWORK=off go test ./...` and `npm exec -- openspec validate upgrade-screensaver-animation --strict --no-interactive`.
- [x] 5. Visually verify the live screensaver render and CPU profile, archive the OpenSpec change, bump version, commit in `OpenSource/tesseract`, and sync `~/.config/quickshell/omarchy-screensaver/`.
