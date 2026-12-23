# Tasks: Add DOOM to the app radial

- [x] Validate `add-doom-to-app-radial` with `npm exec -- openspec validate add-doom-to-app-radial --strict --no-interactive`.
- [x] Add `DOOM` entry to `desktop/quickshell/omarchy-launcher/apps.json`.
- [x] Add `doom` target, matcher, and launcher case to `desktop/quickshell/omarchy-launcher/launch-or-focus.sh`.
- [x] Add unit test in `install_test.go` verifying `DOOM` in `apps.json` and `doom` in `launch-or-focus.sh`.
- [x] Run `GOWORK=off go test ./...` and confirm all tests pass.
