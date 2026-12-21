# Add tesseract continue for cross-agent continuation in the same managed session

## Why

Today `tesseract fork <session> <position>` replaces the operator's current shell pane with a same-agent fork (`claude`, `codex`, or `grok` only). Operators working in a managed tmux session need to continue a live `grok`, `claude`, `codex`, or `agy` conversation in any of those four CLIs inside that same tmux session—either from the active pane (including via a tmux binding) or from another shell pane—without stopping the source pane or creating a new tmux session.

## What Changes

- Add `tesseract continue <agent>` and `tesseract continue <session> <position> <agent>`, where `<agent>` is `grok`, `claude`, `codex`, or `agy`.
- Validate arguments, managed session membership, non-`super` source, and live conversation availability via `k2so continue --check <session> <position> <agent>` before creating any tmux pane or peer.
- Add a new pane at the right of the source managed session's row using the existing `add pane` / `enforce row` behavior and start `k2so continue <session> <position> <agent>` in that new pane while leaving the source pane running untouched.
- Add a tmux prefix menu binding (`bind f`) in `tmux/tmux.conf.d/40-pane-controls.conf` so the operator can continue the current pane's conversation as `claude`, `codex`, `grok`, or `agy` without typing into the agent prompt.
- Leave `tesseract fork <session> <position>` unchanged.
- Bump tesseract version to 8.7.0.

## Non-goals

- Do not alter `tesseract fork <session> <position>`.
- Do not create a new tmux session or take over the source pane.
- Do not allow `super` as a source session or modify live `~/.config/tmux` directly.

## Impact

Capability: `managed-sessions`. Operators can branch or hand off any live agent conversation to any supported agent CLI in a new pane beside the source pane.
