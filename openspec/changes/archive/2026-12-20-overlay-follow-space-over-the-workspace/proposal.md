## Why

Follow mode paints the navigator's black void, so the hold overlay covers the workspace with a black screen. The operator wants the planet picture to sit over the live workspace.

## What Changes

- Follow mode clears the black void so the desktop behind the overlay stays visible.
- `tesseract open space` keeps the black void.

## Non-goals

- No change to the planet drawing, follow selection, or keyboard handling.
- The Hyprland hold bindings stay in the home repository.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `space`: follow mode leaves the workspace visible behind the planet picture.

## Impact

- `quickshell/space-navigator/shell.qml`
- README
- Version: 6.2.0
