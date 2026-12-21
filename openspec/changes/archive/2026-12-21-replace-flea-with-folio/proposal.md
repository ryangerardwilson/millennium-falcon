# Open Folio instead of Flea

## Why

Omarchy's file manager is Folio. The tesseract launcher still opens Flea for `files` and for the Apps tile.

## What Changes

- `launch-or-focus.sh files` focuses or opens Folio.
- The Apps tile is Files and runs `launch-or-focus.sh files`.
- Flea is no longer a launcher target.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `desktop`: the files launcher opens Folio.

## Impact

- `desktop/quickshell/omarchy-launcher/launch-or-focus.sh`
- `desktop/quickshell/omarchy-launcher/apps.json`
