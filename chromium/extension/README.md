# tesseract-chromium-extension

Tesseract Chromium keyboard, page-layer, and monochrome theme customizations.

Browser frame and toolbar colors are left to Omarchy's managed
`BrowserThemeColor` policy (`color.json`) so Chromium never rejects a companion
theme extension as administrator-blocked, while this extension keeps keyboard
shortcuts and the pure-black `#000000` page layer on `chrome://` pages.

Tesseract installs and repairs this stack under `~/.tesseract/app/chromium/`
and `~/.tesseract/bin/tesseract-ensure-chromium`:

- live flags: `~/.config/chromium-flags.conf` (absolute `--load-extension`
  paths for Omarchy `copy-url` and `~/.tesseract/app/chromium/extension`)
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
