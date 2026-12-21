# Tasks: own-chromium-stack-and-grok-launcher

- [x] 1. Validate this OpenSpec change strictly (`npm exec -- openspec validate own-chromium-stack-and-grok-launcher --strict --no-interactive`).
- [x] 2. Add `chromium/extension/` (renamed `tesseract-chromium-extension` and companion `tesseract-chromium-extension Black Theme`), `chromium/policies/managed/` (`tesseract-*.json`), and `chromium/bin/tesseract-ensure-chromium`, and embed runtime Chromium assets in `assets.go` / `internal/assets/assets.go`.
- [x] 3. Add `internal/desktop/chromium.go` and wire `applyChromium` into `applySteps`, update `theme/hooks/tesseract-theme` to call `~/.tesseract/bin/tesseract-ensure-chromium`, and wire `install_chromium` into `install.sh`.
- [x] 4. Add single-Grok launcher/account-shim management in `internal/tool` (`grok_launcher.go`), `internal/desktop/grok.go` (wired into `applySteps`), and `install.sh`.
- [x] 5. Update `architecture_test.go`, `install_test.go`, `internal/desktop/*_test.go`, `internal/tool/tool_test.go`, and `README.md`, and run `GOWORK=off go test ./...` and `npm test` in `chromium/extension`.
- [x] 6. Archive `own-chromium-stack-and-grok-launcher` and re-run strict OpenSpec validation.
