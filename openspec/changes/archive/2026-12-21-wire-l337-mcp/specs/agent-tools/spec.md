## ADDED Requirements

### Requirement: Tesseract registers the l337 MCP server across agent tools

When `~/.local/bin/l337` exists, `tesseract tool apply` and `tesseract apply desktop` SHALL ensure the `l337` stdio MCP server (`command = ~/.local/bin/l337`, `args = ["mcp"]`) is registered for each applicable tool whose config file exists:
- Grok: `[mcp_servers.l337]` in `~/.grok/config.toml` with `enabled = true`
- Codex: `[mcp_servers.l337]` in `~/.codex/config.toml`
- Claude: `mcpServers.l337` in `~/.claude.json`
- Antigravity (`agy`): `mcpServers.l337` in `~/.gemini/config/mcp_config.json`

All other keys and sibling MCP servers MUST remain unchanged. When `~/.local/bin/l337` does not exist, tesseract MUST leave all four files untouched.

#### Scenario: Apply registers l337 MCP across all four agent configs

- **GIVEN** `~/.local/bin/l337` exists along with config files for Grok, Codex, Claude, and Antigravity
- **WHEN** `EnsureL337MCP(home, ["grok", "codex", "claude", "agy"])` runs
- **THEN** each config MUST contain the `l337` MCP entry pointing to `~/.local/bin/l337` with args `["mcp"]`
- **AND** existing sibling settings and MCP servers MUST remain intact

#### Scenario: Missing l337 binary leaves agent configs untouched

- **GIVEN** `~/.local/bin/l337` does not exist
- **WHEN** `EnsureL337MCP(home, ["grok", "codex", "claude", "agy"])` runs
- **THEN** no agent config file MUST be modified
