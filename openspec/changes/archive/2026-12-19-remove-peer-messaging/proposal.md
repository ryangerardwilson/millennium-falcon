# Remove peer messaging

## Why
tesseract grants links, shows message notices, and types asks into agent panes. That path exists only for k2so peer messaging, which is being removed.

## What Changes
- Remove `tesseract notice peer`, `ask peer`, `grant link`, `revoke link`, and `list links`.
- `tesseract list peers` no longer prints inbox or task counts.
- Peer ids, `list peers`, `locate peer`, and fork stay.
- The version becomes 5.0.0, because those commands used to succeed.

## Non-goals
- Removing managed sessions, peer stamps, or restart sessions.

## Capabilities
- `managed-sessions`
