## Why

The personal Omarchy desktop is still edited in `~/.config`. Tesseract should keep that rig under `~/.tesseract` and be the writer of the applied desktop. The clock and notify widgets should be tesseract widgets. A personal overlay such as Genie Metrics should be a tesseract plugin, not a customization stored in the public repo.

## What Changes

- `tesseract snapshot rig` SHALL copy the live Hyprland config and `shell.json` into `~/.tesseract/rig`, and personal plugins into `~/.tesseract/plugins`.
- `tesseract apply rig` SHALL write that rig back to `~/.config`, install the tesseract clock, notify, and bar widgets, install the recorded plugins, and then match the desktop record.
- The product clock SHALL be `tesseract.clock`. Its left click SHALL run the rig's `click` setting.
- The product notify overlay SHALL be `tesseract.notify`.
- The bar widgets SHALL be `tesseract.workspace`, `tesseract.activity`, and `tesseract.meters`.
- The post-update, theme-set, and font-set hooks SHALL run `tesseract apply rig`.
- Version: minor. The new commands are behavior an existing caller can ignore.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `desktop`: the rig lives in `~/.tesseract`, and apply writes the desktop config.

## Impact

- Code: `internal/desktop`, hooks, product widgets, CLI help.
