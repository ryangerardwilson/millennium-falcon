# Tasks

- [x] Create `chromium/policies/managed/tesseract-password-manager.json` disabling Chrome's built-in password manager, passkey saving, leak detection, password sharing, and `passwords` sync type
- [x] Update `chromium/policies/managed/tesseract-extension-settings.json` to force-install 1Password (`aeblfdkhhhdcdjpifhhbdiojplfjncoa`) alongside `tesseract-chromium-extension`
- [x] Update `internal/desktop/chromium_test.go` and `install_test.go` to assert the new password manager policy and 1Password force-install entry
- [x] Run `GOWORK=off go test ./...`, archive this OpenSpec change, bump version, commit, push, install via `./install.sh from "$PWD"`, and verify in live `chrome://policy`
