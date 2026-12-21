# Proposal: restart-all-four-agents

## Why

`tesseract restart sessions` currently restarts `grok`, `codex`, and `--resume`-launched `claude` panes, leaving `agy` panes (including `k2so fork ... agy` panes in `super`) unrecognized or reporting `left running: no conversation id`, and missing `claude` panes started without `--resume`.

## What Changes

- Recognize `agy` processes in `tmux.API.PaneAgentProcessPID`.
- Support all four agents (`claude`, `codex`, `grok`, `agy`) in `tesseract restart sessions`:
  - `agy`: resolve conversation ID from open FDs (`.../conversations/<id>.db`, `.../presence/<id>.lock`) or CLI flags (`--conversation`, `--resume`, `-r`) and restart with `agy --conversation <id>`.
  - `claude`: resolve session ID from CLI flags (`--resume`, `-r`), `~/.claude/sessions/<pid>.json`, or open FDs (`.../.claude/projects/*/<id>.jsonl`) and restart with `claude --resume <id>`.
  - `grok` and `codex`: preserve existing behavior.
- Update `README.md` to list `claude`, `codex`, `grok`, and `agy`.

## Non-goals

- Changing `internal/snapshot` snapshot/restore schema for `agy` or `claude`.

## Affected Capabilities

- `managed-sessions`
