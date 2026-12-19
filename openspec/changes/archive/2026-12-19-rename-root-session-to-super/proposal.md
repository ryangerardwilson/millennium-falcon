# Rename the root session to super

## Why
The permanent session where an agent runs as the operator is named `root`. That name reads as Unix root. The operator is not root. The session is named `super`.

## What Changes
- The permanent session is named `super`, kind `super`. `tesseract ensure super` and `tesseract enforce super` replace `ensure root` and `enforce root`.
- `root` is no longer reserved. `super` is reserved.
- Panes in `super` get peers from `k2so harness peer open --super`.
- A live session still named `root` that is the permanent operator session is renamed to `super`.
- The version becomes 6.0.0, because `ensure root` used to succeed.

## Non-goals
- Renaming the tmux root key table.
- Changing the red pane borders of the operator session.

## Capabilities
- `managed-sessions`
- `tesseract`
