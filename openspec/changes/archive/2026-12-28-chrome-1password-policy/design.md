# Design: Chrome 1Password-only managed policies

## Decisions
1. **Dedicated policy file `tesseract-password-manager.json`:** Matches the existing per-concern managed policy layout (`tesseract-chromium-extension.json`, `tesseract-extension-settings.json`, `tesseract-notifications.json`). Both `assets.go` (`//go:embed chromium/policies/managed/*.json`), `install.sh`, and `tesseract-ensure-chromium` pick up all `*.json` templates automatically without extra wiring.
2. **Disable built-in password manager and password sync at policy level:**
   - `PasswordManagerEnabled: false` prevents Chrome from offering to save passwords or enabling its built-in password service.
   - `PasswordManagerPasskeysEnabled: false` blocks Chrome from saving new passkeys into Google Password Manager.
   - `PasswordLeakDetectionEnabled: false` and `PasswordSharingEnabled: false` disable remaining Chrome password manager features.
   - `SyncTypesListDisabled: ["passwords"]` blocks Chrome from syncing Google Account passwords and passkeys into the browser profile, keeping Google Account passkeys hidden from Chrome without requiring cloud passkey deletion.
3. **Force-install 1Password in `tesseract-extension-settings.json`:** Adding `aeblfdkhhhdcdjpifhhbdiojplfjncoa` (`installation_mode: "force_installed"`, `update_url: "https://clients2.google.com/service/update2/crx"`) ensures 1Password is always installed and enabled on every `mf`-managed workstation while continuing to merge cleanly with `omarchy-extensions.json` via `PolicyDictionaryMultipleSourceMergeList: ["ExtensionSettings"]`.
