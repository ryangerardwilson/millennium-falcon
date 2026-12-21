# Design: restart-all-four-agents

- `internal/tmux/api.go`: add `isAgyProcess(process ProcessInfo) bool` and include it in `PaneAgentProcessPID`. Keep `PaneAgentResume` unchanged so `internal/snapshot` continues treating only `codex`, `grok`, `c3po`, and `r2d2` snapshot kinds.
- `internal/peer/restart.go`:
  - `restartCommand` checks `grok`/`codex` from `PaneAgentResume`, then `agyResumeID`, then `claudeResumeID`.
  - `agyResumeID` inspects `/proc/<pid>/fd` of any `agy` process in the pane for `.../conversations/<id>.db` (preferred) or `.../presence/<id>.lock`, falling back to `--conversation` / `--resume` / `-r` CLI args.
  - `claudeResumeID` checks `--resume` / `-r` CLI args, then `~/.claude/sessions/<pid>.json` (`sessionId`), then `/proc/<pid>/fd` for `.../.claude/projects/<dir>/<id>.jsonl`.
  - `agy` panes respawn with `agy --conversation <id>` in `pane.CurrentPath`; `claude` panes respawn with `claude --resume <id>` in `pane.CurrentPath`.
