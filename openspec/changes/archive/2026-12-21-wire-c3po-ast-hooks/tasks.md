# Tasks: wire-c3po-ast-hooks

- [x] 1. Implement `EnsureC3poAstHooks` in `internal/tool/c3po_hooks.go`.
- [x] 2. Wire `EnsureC3poAstHooks` into `internal/tool/tool.go` (`apply`) and `internal/desktop/grok.go` (`applyGrok`).
- [x] 3. Add unit tests in `internal/tool/c3po_hooks_test.go` covering all four agents, idempotency, preservation of sibling hooks, `~/.agents/AGENTS.md`, and missing `c3po` binary no-op.
- [x] 4. Run `GOWORK=off go test ./...`, archive OpenSpec change, bump version, push, and install `tesseract`.
