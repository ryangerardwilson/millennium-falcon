# Proposal: Manage Google Chrome instead of Chromium

## Why
Omarchy 4.6.0 switched its default browser from unsigned `omarchy/chromium` to official `omarchy/google-chrome` (which ships Google's signed Widevine CDM/VMP required by Netflix and other DRM sites). `tesseract` still manages Chromium paths (`~/.config/chromium-flags.conf`, `~/.config/chromium/Local State`, `/etc/chromium/policies/managed/`, `/usr/bin/chromium`), relies on `--load-extension` (ignored by Google Chrome), and declares `chrome://` content script matches alongside `--extensions-on-chrome-urls` (both rejected by Google Chrome).

## What Changes
- Update `tesseract-ensure-chromium` and managed policy templates to manage Google Chrome:
  - Write `~/.config/chrome-flags.conf` (without `--load-extension`, including `--no-first-run`, preserving durable user flags).
  - Pack `chromium/extension/` into a locally signed CRX3 (`~/.tesseract/app/chromium/crx/tesseract-extension.crx`) with a persistent local RSA-2048 key (`extension.pem`, never committed to git) and `updates.xml`.
  - Install managed policies (`tesseract-chromium-extension.json`, `tesseract-extension-settings.json`, `tesseract-notifications.json`) into `/etc/opt/chrome/policies/managed/` owned by `root:root` mode `0644`, using `PolicyDictionaryMultipleSourceMergeList: ["ExtensionSettings"]` + `ExtensionSettings.<id>` (`force_installed`, `file://.../updates.xml`) so Omarchy's `omarchy-extensions.json`, `omarchy.json`, and `color.json` are preserved untouched.
  - Stop mutating Chromium `Local State` for `extensions-on-chrome-urls` (which Google Chrome ignores).
- Update `chromium/extension/` (`manifest.json` v0.2.0 + `src/newtab.html`) so Google Chrome accepts the CRX3 cleanly (`content_scripts[0].matches = ["<all_urls>"]`) while providing a pure `#000000` new tab page via `chrome_url_overrides.newtab` and keeping all keyboard commands and content shortcuts.
- Switch browser launchers and defaults to `/usr/bin/google-chrome-stable`:
  - `hypr/launch-chromium-devtools.sh` (`CHROMIUM="/usr/bin/google-chrome-stable"`, `pgrep -x chrome`).
  - `desktop/quickshell/omarchy-launcher/tabs.sh` fallback launch.
  - `internal/slack/app` default browser (`/usr/bin/google-chrome-stable`) and Hyprland handoff/focus matching for both `google-chrome` and `chromium`.

## Impact
- `chromium/bin/tesseract-ensure-chromium`
- `chromium/extension/manifest.json`, `chromium/extension/src/newtab.html`, extension tests
- `chromium/policies/managed/tesseract-extension-settings.json`
- `hypr/launch-chromium-devtools.sh`
- `desktop/quickshell/omarchy-launcher/tabs.sh`
- `internal/slack/app/app.go`, `config.go`, tests
- `install.sh`, `install_test.go`, `internal/desktop/chromium_test.go`, `internal/desktop/env_test.go`, `README.md`
