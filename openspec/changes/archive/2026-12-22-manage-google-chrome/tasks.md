# Tasks

- [x] Update `chromium/extension/manifest.json` (v0.2.0, `<all_urls>` content match, `chrome_url_overrides.newtab`), add `chromium/extension/src/newtab.html`, and update `install.sh` and extension static checks.
- [x] Update `chromium/policies/managed/tesseract-extension-settings.json` to merge `ExtensionSettings` via `PolicyDictionaryMultipleSourceMergeList` and force-install `@TESSERACT_EXT_ID@` from `file://@TESSERACT_UPDATES_XML@`.
- [x] Update `chromium/bin/tesseract-ensure-chromium` to target Google Chrome (`~/.config/chrome-flags.conf`, CRX3 + `updates.xml` generation, `/etc/opt/chrome/policies/managed/` with root ownership via `sudo -n`, preserving `color.json`, `omarchy.json`, and `omarchy-extensions.json`).
- [x] Update `hypr/launch-chromium-devtools.sh` and `desktop/quickshell/omarchy-launcher/tabs.sh` to target `/usr/bin/google-chrome-stable` and `pgrep -x chrome`.
- [x] Update `internal/slack/app/config.go`, `app.go`, and tests to default to `/usr/bin/google-chrome-stable` and support both Google Chrome and Chromium handoff/focus.
- [x] Update `internal/desktop/chromium_test.go`, `internal/desktop/env_test.go`, `install_test.go`, and `README.md`.
- [x] Run `GOWORK=off go test ./...` and extension static check, archive OpenSpec change, bump version, commit, push, install with `./install.sh from "$PWD"`, and verify live Google Chrome loads `tesseract-chromium-extension` alongside Omarchy extensions.
