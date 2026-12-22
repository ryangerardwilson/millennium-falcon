# Design: Manage Google Chrome instead of Chromium

## CRX3 Packaging & Policy Merging in Google Chrome
Google Chrome differs from Omarchy's Chromium in three ways verified empirically on `google-chrome 158.0.8127.107-1`:
1. Google Chrome ignores `--load-extension`. Extensions must be installed via managed policy pointing at a signed CRX3 and local `updates.xml`.
2. Omarchy owns `/etc/opt/chrome/policies/managed/omarchy-extensions.json`, which sets `ExtensionSettings` for its 3 extensions (`copy-url`, `whatsapp-slim`, `yt-dlp`), and `omarchy-install-browser-extensions --check chrome` compares that file byte-for-byte. By placing `"PolicyDictionaryMultipleSourceMergeList": ["ExtensionSettings"]` alongside our single-entry `"ExtensionSettings"` in `/etc/opt/chrome/policies/managed/tesseract-extension-settings.json`, Chrome merges both dictionaries without conflict and `omarchy-extensions.json` stays untouched.
3. Google Chrome rejects `--extensions-on-chrome-urls` and refuses any CRX whose `content_scripts[].matches` includes `chrome://` schemes (`Invalid value for 'content_scripts[0].matches[1]': Invalid scheme`). Moving `content_scripts[0].matches` to `["<all_urls>"]` and adding `"chrome_url_overrides": { "newtab": "src/newtab.html" }` gives a pure `#000000` new tab page (with `content.js` loaded for keyboard navigation) while letting Chrome install and enable the CRX3 with zero errors.

## Local Signing Key Strategy
- No private key is ever committed to git.
- `tesseract-ensure-chromium` generates a 2048-bit RSA key once at `$CRX_DIR/extension.pem` (`0600`, default `~/.tesseract/app/chromium/crx/extension.pem`) using `openssl genrsa`.
- Re-runs reuse the existing key so the derived 32-char `a-p` extension ID stays stable across refreshes, themes, and upgrades.
- Python + `openssl` packs the extension files (`manifest.json`, `src/background.js`, `src/content.js`, `src/newtab.html`) into a deterministic zip, computes the CRX3 `CrxFileHeader` (`sha256_with_rsa` proof + `signed_header_data` `crx_id`), writes `tesseract-extension.crx` (`0644`) and `updates.xml` (`0644`).
- Policy files installed via `sudo -n` use `install -m 0644 -o root -g root` so Omarchy's `browser_policy_purge_dir` (which deletes non-root files in `/etc/opt/chrome/policies/managed/`) preserves all `tesseract-*.json` files.

## Browser Launch & Window Matching
- `hypr/launch-chromium-devtools.sh` uses `/usr/bin/google-chrome-stable` and checks `pgrep -x chrome` (matching `/opt/google/chrome/chrome`'s process `comm`).
- `desktop/quickshell/omarchy-launcher/tabs.sh` falls back to `/usr/bin/google-chrome-stable about:blank` when CDP is off (its active window and title logic already handle `google-chrome` / ` - Google Chrome`).
- `internal/slack/app` defaults to `/usr/bin/google-chrome-stable` and recognizes both `/usr/bin/google-chrome-stable` / `google-chrome` and `/usr/bin/chromium` / `chromium` for `omarchy-cmd-browser-handoff` and Hyprland window focusing.
