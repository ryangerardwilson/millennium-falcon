# Proposal: wire-l337-mcp

## Why

With `l337` providing cross-agent shared memory across Grok Build, Claude Code, Codex, and Antigravity (`agy`), each agent's native config needs the `l337 mcp` stdio server registered consistently so every TUI can search and update shared memory without manual config editing.

## What Changes

- Add `tool.EnsureL337MCP(home, names)` in `internal/tool/l337_mcp.go`: when `~/.local/bin/l337` exists, registers the `l337` stdio MCP server (`command = ~/.local/bin/l337`, `args = ["mcp"]`) in:
  - Grok: `~/.grok/config.toml` `[mcp_servers.l337]` (`enabled = true`)
  - Codex: `~/.codex/config.toml` `[mcp_servers.l337]`
  - Claude: `~/.claude.json` `mcpServers.l337`
  - Antigravity (`agy`): `~/.gemini/config/mcp_config.json` `mcpServers.l337`
- Invoke `EnsureL337MCP` from `tesseract tool apply` and `tesseract apply desktop` (leaving all configs untouched when `~/.local/bin/l337` is absent or a tool's config directory does not exist).

## Non-goals

- Removing or overriding existing MCP servers in any agent config.
- Changing `tesseract tool set grok memory on|off` ownership (the operator toggles Grok's `[memory_v2] enabled` explicitly via `tesseract tool set grok memory off`).

## Affected Capabilities

- `agent-tools`
