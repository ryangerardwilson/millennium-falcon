# Design: drop-chromium-theme-extension

- **Browser chrome color ownership**: Omarchy's `omarchy-theme-set-browser` writes `/etc/chromium/policies/managed/color.json` (`BrowserThemeColor: "#000000"`) for the `tesseract` theme. Rather than racing Omarchy by deleting `color.json` after Chromium has already refreshed policy and blocked `TYPE_THEME` extensions, `tesseract` stops shipping a `TYPE_THEME` extension and leaves `color.json` untouched.
- **Extension ownership**: `tesseract` keeps `tesseract-chromium-extension` (`chromium/extension/manifest.json` + `src/`), which is a standard Manifest V3 extension providing keyboard shortcuts and the pure-black `#000000` layer on `chrome://` pages.
- **Upgrade cleanup**: Both `install.sh` (`install_chromium`) and `internal/assets.WriteChromium` remove any leftover `~/.tesseract/app/chromium/extension/theme` directory so upgrading machines drop the retired theme directory cleanly.
- **Policy template**: `tesseract-extension-settings.json` renders only `@TESSERACT_EXT_ID@`. `tesseract-ensure-chromium` writes `--load-extension=<copy-url>,<ext>` and removes only retired `rgwos-*.json` policies, preserving `color.json`.
