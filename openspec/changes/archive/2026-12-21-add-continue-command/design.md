# Design

## Command forms and resolution

- `tesseract continue <agent>`: reads `TMUX` and `TMUX_PANE` from the API environment, resolves the pane to its live managed session and left-to-right position in that session's row, and refuses if outside tmux, unmanaged, or in `super`.
- `tesseract continue <session> <position> <agent>`: resolves `<session> <position>` via `Resolve(api, session, position)` and refuses `super`, non-positive positions, or unmanaged/missing panes. The new pane opens in `<session>`, regardless of which session the caller's shell sits in.

Both forms refuse missing or unknown agents (only `grok`, `claude`, `codex`, `agy` are accepted), extra arguments, and running inside a harness Session (`C3PO_SESSION` set).

## Pre-flight check before pane creation

Before calling `AddPane`, `tesseract continue` runs `k2so continue --check <session> <position> <agent>`. Because `tesseract` does not read k2so's sqlite directly, this check is the authoritative gate that the source pane runs a live `grok`, `claude`, `codex`, or `agy` Session with a conversation to continue. If `--check` fails, `tesseract continue` exits non-zero and creates no tmux pane, peer, or session.

## Adding and starting the continuation pane

On a passing check:
1. Call `AddPane(api, session, "")` so the new pane sits at the right of `<session>`'s single horizontal row, gets `EnforceRow`, and receives its own `@peer_id` stamp.
2. Start `k2so continue <session> <position> <agent>` in that new pane via `respawn-pane -k -t <newPane>` wrapped in `shellFallback` so the pane drops to a shell if the agent exits and never takes over the source pane.
3. Keep the source pane untouched and running. No new tmux session is created.

## Tmux binding

`tmux/tmux.conf.d/40-pane-controls.conf` binds `prefix + f` to a tmux `display-menu` with choices `claude` (`c`), `codex` (`x`), `grok` (`g`), and `agy` (`a`). Each choice invokes `TMUX_PANE='#{pane_id}' "__TM_PUBLIC_LAUNCHER__" continue <agent>` in `run-shell -b` and shows any refusal message via `tmux display-message`.
