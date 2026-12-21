# tesseract-chromium-extension

Tesseract Chromium keyboard, page-layer, and monochrome theme customizations.

It ships a companion theme extension at `theme/` so browser frame, toolbar, and
new-tab colors are owned by extension manifests instead of Chromium color
policy files. Do not keep a managed `BrowserThemeColor` policy (`color.json`)
active for Chromium while using this theme; Chromium can reject the theme as
administrator-blocked.

Tesseract installs and repairs this stack under `~/.tesseract/app/chromium/`
and `~/.tesseract/bin/tesseract-ensure-chromium`:

- live flags: `~/.config/chromium-flags.conf` (absolute `--load-extension`
  paths for Omarchy `copy-url`, `~/.tesseract/app/chromium/extension`, and
  `~/.tesseract/app/chromium/extension/theme`)
- policy templates: `~/.tesseract/app/chromium/policies/managed/`
- repair entrypoint: `~/.tesseract/bin/tesseract-ensure-chromium` (also invoked
  by `tesseract apply desktop`, `install.sh`, and the `tesseract-theme` hook)

## Keyboard Mappings

- `Alt+t` to open a new tab through a browser-level shortcut
- `Alt+w` to close the current tab through a browser-level shortcut
- `j` to scroll down
- `k` to scroll up
- `Ctrl+i` to move focus to the next tabbable element
- `Ctrl+m` to act as Enter on the focused page element
- `Alt+s` to cycle the selected scrollable region
- `Alt+h` to activate the previous tab
- `Alt+l` to activate the next tab
- `Ctrl+n` / `Ctrl+p` to select scroll regions when Chromium does not consume them

## Verify

```bash
npm test
```
