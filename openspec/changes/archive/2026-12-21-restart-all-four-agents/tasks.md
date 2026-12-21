# Tasks: restart-all-four-agents

- [x] 1. Add `isAgyProcess` and include it in `PaneAgentProcessPID` in `internal/tmux/api.go`.
- [x] 2. Extend `internal/peer/restart.go` to resolve and resume `agy` and `claude` alongside `grok` and `codex`.
- [x] 3. Add tests in `internal/peer/restart_agents_test.go` covering `agy` (open presence lock FD + conversation db preference) and `claude` (session JSON file).
- [x] 4. Update `README.md`, run `GOWORK=off go test ./...`, archive OpenSpec change, bump version, push, and install `tesseract`.
