# Change: Extend tesseract fork with an optional target agent and remove tesseract continue

## Problem

The uncommitted cross-agent continuation work introduced a separate `tesseract continue` command instead of extending `tesseract fork`. Operators should have one command, `tesseract fork <session> <position> [<agent>]`, rather than two overlapping commands.

## Outcome

- `tesseract fork <session> <position>` stays unchanged: execs `k2so fork <session> <position>` in this pane with no tmux session or split.
- `tesseract fork <session> <position> <agent>` (for `<agent>` in `claude`, `grok`, `agy`, `codex`) validates with `k2so fork --check <session> <position> <agent>`, adds a new pane to `<session>`'s row, and starts `k2so fork <session> <position> <agent>` there while leaving the source pane running.
- `tesseract continue` is removed from CLI dispatch, usage, help, tests, tmux prefix menu, and living specs.
- The tmux prefix menu (`bind f`) invokes `tesseract fork <session> <position> <agent>`.

## Scope

- Affected specs: `managed-sessions`
- Affected code: `internal/cli/cli.go`, `internal/cli/cli_test.go`, `internal/peer/command.go`, `internal/peer/fork.go`, `internal/peer/fork_test.go`, `tmux/tmux.conf.d/40-pane-controls.conf`, `internal/assets/assets_test.go`, and removal of `internal/peer/continue.go` and `internal/peer/continue_test.go`.

## Non-goals

- Changing the two-argument `tesseract fork <session> <position>` path.
- Bumping the unreleased version (`8.7.0`), committing, pushing, or installing.
