# Design: Extend tesseract fork with an optional target agent

## Command Shapes

`tesseract fork <session> <position> [<agent>]`

- Two arguments (`<session> <position>`): unchanged. Validates position, non-`super`, no `C3PO_SESSION`, live `TMUX`/`TMUX_PANE`, and `Resolve(api, session, position)`, then replaces the process with `k2so fork <session> <position>`.
- Three arguments (`<session> <position> <agent>`): validates no `C3PO_SESSION`, non-`super`, positive integer position, `<agent>` in `{claude, grok, agy, codex}`, and `Resolve(api, session, position)`. Calls `k2so fork --check <session> <position> <agent>` before touching tmux. On success, adds a new pane at the right of `<session>`'s row via `AddPane(api, session, "")`, respawns that pane with `k2so fork <session> <position> <agent>` (leaving the source pane running and creating no new tmux session), selects the new pane, and prints the new pane id.

## Tmux Prefix Menu

`tmux/tmux.conf.d/40-pane-controls.conf` keeps `bind f` as a `display-menu` with choices `claude`, `codex`, `grok`, and `agy`. Each action resolves the active pane's `<session> <position>` through `tesseract resolve pane #{pane_id}` and `tesseract locate peer` and runs `tesseract fork <session> <position> <agent>`, surfacing any error via `tmux display-message`.

## Removal of continue

- Remove `"continue"` dispatch, help text, and usage text from `internal/cli/cli.go` and `internal/peer/command.go`.
- Delete `internal/peer/continue.go` and `internal/peer/continue_test.go`; consolidate the named-agent fork logic into `internal/peer/fork.go` and its tests into `internal/peer/fork_test.go`.
- Remove the living `tesseract continue` requirement from `openspec/specs/managed-sessions/spec.md`.

## Failure Behavior

- Unknown agent, `super`, missing/extra arguments, non-positive position, `C3PO_SESSION` set, unresolved peer, or a failed `k2so fork --check` exit non-zero before `AddPane` runs, creating no pane, peer, or tmux session.
