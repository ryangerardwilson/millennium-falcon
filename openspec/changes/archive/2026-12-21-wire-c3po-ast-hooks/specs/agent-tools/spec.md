## ADDED Requirements

### Requirement: Tesseract registers the c3po ast PreToolUse hook across all four agent tools

When `~/.local/bin/c3po` exists, `tesseract tool apply` and `tesseract apply desktop` SHALL ensure the `c3po ast hook` `PreToolUse` hook is registered for each applicable tool whose config directory exists:
- Grok: `[[hooks.PreToolUse]]` in `~/.grok/config.toml`
- Claude: `hooks.PreToolUse` in `~/.claude/settings.json`
- Codex: `hooks.PreToolUse` in `~/.codex/hooks.json`
- Antigravity (`agy`): `c3po-ast.PreToolUse` in `~/.gemini/config/hooks.json`

It SHALL also ensure `~/.agents/AGENTS.md` contains the managed `c3po ast` instruction block when `~/.agents` exists. Existing sibling hooks, settings, and user prose MUST remain intact. When `~/.local/bin/c3po` does not exist, tesseract MUST leave all files untouched.

#### Scenario: Apply registers c3po ast hook across Grok, Claude, Codex, and Agy

- **GIVEN** `~/.local/bin/c3po` exists along with config directories/files for Grok, Claude, Codex, Antigravity, and `~/.agents`
- **WHEN** `EnsureC3poAstHooks(home, ["grok", "claude", "codex", "agy"])` runs
- **THEN** each tool config MUST register `c3po ast hook` on `PreToolUse`
- **AND** `~/.agents/AGENTS.md` MUST contain the managed `rgw-ast` block
- **AND** sibling hooks such as Claude's `SessionEnd` MUST remain intact

#### Scenario: Missing c3po binary leaves configs untouched

- **GIVEN** `~/.local/bin/c3po` does not exist
- **WHEN** `EnsureC3poAstHooks(home, ["grok", "claude", "codex", "agy"])` runs
- **THEN** no agent config file MUST be modified
