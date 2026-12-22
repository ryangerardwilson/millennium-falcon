# Tasks: unify-tesseract-orrery-and-gpu-rain

- [x] 1. Upgrade `TesseractField.qml` with unified `(width/2, height/2)` center, `0.056 * side` resting nucleus radius, `refSide`/`driftEnabled` controls, and 32-band / beat-driven 4D polygon animation.
- [x] 2. Install identical GPU `TesseractField.qml` and GPU `MatrixRain.qml` into `omarchy-screensaver`, `musica-underlay`, and `omarchy-launcher`.
- [x] 3. Update `musica-underlay/shell.qml`, `omarchy-launcher/MusicaCenter.qml`, and `omarchy-launcher/shell.qml` to use `TesseractField`, unified `0.056 * shortSide` nucleus geometry, and full-bleed center alignment.
- [x] 4. Update `screensaver_test.go` to verify all three surfaces, run `GOWORK=off go test ./...`, and validate OpenSpec strictly.
- [x] 5. Visually verify idle/beat renders and live Wayland smoothness, archive the OpenSpec change, bump version, commit in `OpenSource/tesseract`, sync live configs, and restart `musica-underlay`.
