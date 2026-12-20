## Why

`tesseract reboot` saves the sessions and kept databases, then reboots. The operator also needs the same save before a shutdown, and there is no `tesseract shutdown` command.

## What Changes

- `tesseract shutdown` runs the same save as `tesseract reboot`, then `sync` and `systemctl poweroff`.
- A failed save, a lagging keep name, or a refused poweroff stops it the same way a failed reboot does.
- `tesseract reboot` stays as it is.

## Non-goals

- No change to the save steps, the keep wait, or session restore.
- No force flag, and no `tesseract halt` alias.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tesseract`: `tesseract shutdown` saves, then powers off.

## Impact

- `internal/reboot`
- `internal/cli`
- README
- Version: 6.3.0
