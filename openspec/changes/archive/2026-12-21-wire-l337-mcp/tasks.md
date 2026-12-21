# Tasks: wire-l337-mcp

- [x] 1. Implement `EnsureL337MCP` in `internal/tool/l337_mcp.go`.
- [x] 2. Wire `EnsureL337MCP` into `internal/tool/tool.go` (`apply`) and `internal/desktop/grok.go` (`applyGrok`).
- [x] 3. Add unit tests in `internal/tool/l337_mcp_test.go` covering all four agents, preservation of sibling MCP servers, and missing `l337` binary no-op.
- [x] 4. Run `GOWORK=off go test ./...` and archive the OpenSpec change.
