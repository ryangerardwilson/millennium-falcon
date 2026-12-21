# Design: wire-c3po-ast-hooks

- `EnsureC3poAstHooks(home, names)` checks for `~/.local/bin/c3po`; when absent, returns `nil` without modifying any file.
- For Grok (`~/.grok/config.toml`), checks if `c3po ast hook` is already configured; if missing, appends a `[[hooks.PreToolUse]]` + `[[hooks.PreToolUse.hooks]]` block and verifies `parseTOML` succeeds before writing.
- For Claude (`~/.claude/settings.json`) and Codex (`~/.codex/hooks.json`), ensures `hooks.PreToolUse` contains an entry matching `"*"` with command `<home>/.local/bin/c3po ast hook` and timeout `15`, preserving all sibling hooks and top-level keys.
- For Antigravity (`~/.gemini/config/hooks.json`), ensures the top-level `"c3po-ast"` named hook defines `PreToolUse` matching `"edit_file|write_file|read_file|run_command"` with command `<home>/.local/bin/c3po ast hook` and timeout `15`.
- For `~/.agents/AGENTS.md`, runs `<home>/.local/bin/c3po ast agents-block` and inserts or replaces the `<!-- rgw-ast:begin --> ... <!-- rgw-ast:end -->` block while preserving surrounding user prose.
