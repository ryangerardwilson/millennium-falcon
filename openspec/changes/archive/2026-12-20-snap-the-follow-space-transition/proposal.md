## Why

The hold overlay opens with the interactive navigator's long camera fall, slow spin, and 400 ms orbit. The workspace move then feels late. The operator wants that transition cooler and snappier.

## What Changes

- Follow mode opens with a short snap: a brief fade, a short camera settle, and a small spin.
- A workspace change turns the orbit quickly and settles with a sharp ease.
- Follow mode reads the space again sooner, so the turn starts with the workspace change.
- `tesseract open space` keeps the longer interactive opening.

## Non-goals

- No change to the planet drawing, follow selection, or keyboard handling.
- The Hyprland hold bindings stay in the home repository.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `space`: follow mode opens and turns quickly.

## Impact

- `quickshell/space-navigator/SpaceStage.qml` and `SpaceNavigator.qml`
- README
- Version: 6.2.0
