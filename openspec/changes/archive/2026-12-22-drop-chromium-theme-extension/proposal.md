# Drop companion Chromium theme extension in favor of Omarchy BrowserThemeColor

## Why

Omarchy's `omarchy-theme-set-browser` writes `/etc/chromium/policies/managed/color.json` with `{"BrowserThemeColor": "#000000", "BrowserColorScheme": "device"}` and immediately calls `chromium --refresh-platform-policy --no-startup-window` before `theme-set.d` hooks run. In Chromium, an active `BrowserThemeColor` policy unconditionally blocks all `TYPE_THEME` extensions (`DISABLE_BLOCKED_BY_POLICY = 65536`), popping up *"tesseract-chromium-extension Black Theme was blocked by administrator"* on every `omarchy theme set`, `omarchy update`, and `tesseract` install.

Meanwhile, `tesseract-chromium-extension` itself (keyboard shortcuts and pure-black `chrome://` page layer) is a regular Manifest V3 extension and is never blocked by `BrowserThemeColor`.

## What Changes

- Remove the companion `chromium/extension/theme/` theme extension from `tesseract` and from `--load-extension`.
- Stop removing `/etc/chromium/policies/managed/color.json` in `tesseract-ensure-chromium` so Omarchy's `BrowserThemeColor: "#000000"` cleanly owns the Chromium browser frame and toolbar color without policy conflict.
- Clean up any previously materialized `~/.tesseract/app/chromium/extension/theme` directory on upgrade (`install.sh` and `internal/assets.WriteChromium`).
- Update `tesseract-extension-settings.json`, `chromium/extension` tests/scripts/README, `internal/desktop/chromium_test.go`, `README.md`, and `openspec/specs/desktop/spec.md`.

## Scope

- `chromium/extension/theme/manifest.json` (removed)
- `chromium/policies/managed/tesseract-extension-settings.json`
- `chromium/bin/tesseract-ensure-chromium`
- `chromium/extension/scripts/launch-chromium`, `chromium/extension/tests/static-check.mjs`, `chromium/extension/tests/runtime-smoke.mjs`, `chromium/extension/README.md`
- `assets.go`, `internal/assets/assets.go`, `internal/desktop/chromium.go`, `internal/desktop/chromium_test.go`
- `theme/hooks/tesseract-theme`, `install.sh`, `README.md`

## Non-goals

- Do not alter Chromium keyboard shortcuts, content scripts, or the pure-black `chrome://` page layer in `tesseract-chromium-extension`.
- Do not modify Omarchy scripts under `/usr/bin/` or `~/.local/share/omarchy/`.

## Affected capabilities

- `desktop`
