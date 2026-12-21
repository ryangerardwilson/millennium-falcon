## Why

Tesseract config currently sits in `~/.config/tesseract`. The desktop config under `~/.config` is what tesseract applies. The operator's tesseract config belongs with the tesseract install, in `~/.tesseract`.

## What Changes

- Tesseract config SHALL live in `~/.tesseract/config`.
- `desks.json` and `slack.toml` SHALL be read from that directory.
- Install SHALL move a file left in `~/.config/tesseract` into `~/.tesseract/config` when the new file is absent.
- `TESSERACT_DESKS` SHALL still override the desk file.
- Version: major. The config path changes, so a caller that writes the old path has to change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tesseract`: tesseract config lives in `~/.tesseract/config`.

## Impact

- Code: Slack config, desk count scripts, installer, README.
