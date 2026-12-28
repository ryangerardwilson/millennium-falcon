# Proposal: Enforce 1Password-only password management in Google Chrome via managed policies

## Why
Google Chrome's built-in password manager and Google Account password sync can silently re-enable or save credentials alongside 1Password, and the 1Password extension can be manually or accidentally disabled. Managing this declaratively through `mf`'s Chrome policy pipeline guarantees that every `mf apply desktop`, theme hook run, and fresh `./install.sh` enforces 1Password as Chrome's sole password manager.

## What Changes
- Add a managed Chrome policy template `chromium/policies/managed/tesseract-password-manager.json` that disables Chrome's built-in password manager (`PasswordManagerEnabled: false`), built-in passkey saving (`PasswordManagerPasskeysEnabled: false`), password leak detection (`PasswordLeakDetectionEnabled: false`), password sharing (`PasswordSharingEnabled: false`), and Google Account password/passkey sync (`SyncTypesListDisabled: ["passwords"]`).
- Update `chromium/policies/managed/tesseract-extension-settings.json` to force-install the 1Password Chrome extension (`aeblfdkhhhdcdjpifhhbdiojplfjncoa`) from the Chrome Web Store alongside `tesseract-chromium-extension`.
- Update `internal/desktop/chromium_test.go` and `install_test.go` to verify both policies are installed and valid.
