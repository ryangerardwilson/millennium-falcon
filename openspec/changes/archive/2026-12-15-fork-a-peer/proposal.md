## Why

The operator wants to fork a running agent into the pane they are typing in. Today the only way to carry a peer's conversation elsewhere is to resume it by hand, which takes over the source worktree and can collide with the running agent.

## What Changes

- New command `tesseract fork <session> <position>`. It takes the same two-word address as `tesseract resolve peer`, refuses `root`, refuses outside tmux, refuses inside a harness Session (`C3PO_SESSION` set), checks that this pane is live and that the address resolves to a peer, and then execs `c3po fork <session> <position>` in this process.
- c3po starts the agent. Tesseract does not start an agent, create a tmux session, split a pane, add a Super+T session, or kill, move, or close a pane.

## Non-goals

- Forking into a new pane or a new session.
- Forking a root pane's agent.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `managed-sessions`: `tesseract fork`.

## Impact

- Code: `internal/peer/fork.go`, `internal/peer/command.go` (`Usage`), `internal/cli/cli.go`, `README.md`.
- Tests: `internal/peer/fork_test.go`.
- Migration: tesseract 2.5.0 becomes 2.6.0, a new command. It needs a c3po with `c3po fork` (6.1.0).
