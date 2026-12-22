# Tasks: drop-chromium-theme-extension

## 1. Remove companion theme extension and update Chromium assets
- [x] 1.1 Delete `chromium/extension/theme/manifest.json` and update `assets.go` and `internal/assets/assets.go` (cleaning up any stale `extension/theme` dir)
- [x] 1.2 Update `chromium/policies/managed/tesseract-extension-settings.json` to keep only `@TESSERACT_EXT_ID@`
- [x] 1.3 Update `chromium/bin/tesseract-ensure-chromium` to load only `<copy-url>,<ext>`, preserve `/etc/chromium/policies/managed/color.json`, and remove retired `rgwos-*.json` policies
- [x] 1.4 Update `chromium/extension/scripts/launch-chromium`, `chromium/extension/tests/static-check.mjs`, `chromium/extension/tests/runtime-smoke.mjs`, and `chromium/extension/README.md`

## 2. Update installer, theme hook, Go tests, and docs
- [x] 2.1 Update `install.sh` (`install_chromium`) to remove stale `$APP_DIR/chromium/extension/theme` instead of installing it, and update `theme/hooks/tesseract-theme` comment
- [x] 2.2 Update `internal/desktop/chromium.go`, `internal/desktop/chromium_test.go`, and `README.md`

## 3. Verify and archive
- [x] 3.1 Run `npm exec -- openspec validate drop-chromium-theme-extension --strict --no-interactive`
- [x] 3.2 Run `node chromium/extension/tests/static-check.mjs` and `GOWORK=off go test -count=1 ./internal/assets/... ./internal/desktop/... .`
- [x] 3.3 Archive the OpenSpec change and verify all specs pass
