# Design: wire-l337-mcp

`EnsureL337MCP(home string, names []string) error` follows the exact pattern of `EnsureGrokLauncher(home)`:
- Checks for an executable/regular `~/.local/bin/l337`. When missing, returns `nil` without modifying any file.
- For TOML configs (`~/.grok/config.toml`, `~/.codex/config.toml`), parses with `internal/tool`'s lossless `parseTOML` and sets only `[mcp_servers.l337]` keys (`command`, `args`, plus `enabled = true` for Grok), preserving every other byte and comment. Missing files are skipped.
- For JSON configs (`~/.claude.json`, `~/.gemini/config/mcp_config.json`), updates only `mcpServers.l337`, preserving all sibling keys and existing MCP servers. For `agy`, an empty existing file is initialized to `{}`.
- Invoked at the end of `tool.apply` for the applied tool names and from `desktop.applyGrok` (for all four tools).
