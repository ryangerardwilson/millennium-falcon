## Why

The first Tab after Super+T opens the space navigator, a workspace menu the operator no longer wants in that menu. The planet picture should appear only while Super+Shift+H or Super+Shift+L is held, move to the workspace those keys select, and leave when the keys are released.

## What Changes

- The Super+T tmux view no longer opens the space navigator. Tab walks the tmux sessions, Musica, and the Slack desk.
- The space navigator can follow the active workspace: it opens on a named workspace, then moves its selection as the active workspace changes, and the stage animates that move.
- A follow overlay hosts that picture with no keyboard focus, so the workspace keys still reach Hyprland.
- `tesseract open space` stays the interactive navigator.

## Non-goals

- No change to `space list`, `space focus`, `space move`, `space new`, or `space close`.
- No change to the planet drawing itself.
- The Hyprland hold bindings live in the home repository.

## Capabilities

### New Capabilities

- `space`: the navigator can follow the active workspace for a hold overlay, and the Super+T menu does not host it.

### Modified Capabilities

None.

## Impact

- `quickshell/space-navigator/SpaceNavigator.qml` and `shell.qml`
- `desktop/quickshell/omarchy-launcher/shell.qml`
- README
- Version: 6.1.0
