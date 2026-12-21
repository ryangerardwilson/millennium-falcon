## Why

`tesseract apply rig` installs new bar modules and only asks the shell to reload its config. The running shell can keep an empty slot, so the workspace, activity, and meter widgets stay off the bar until the shell is restarted.

## What Changes

- `tesseract apply rig` SHALL restart the Omarchy shell after it writes the rig.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `desktop`: apply rig restarts the shell so the new bar widgets load.

## Impact

- `internal/desktop/rig.go`
