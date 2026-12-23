# agent-tools Specification

## Purpose
Define the agent tool record: the Grok, Claude, Codex, and Antigravity theme, permission, and key settings tesseract owns in each tool's own files, kept apart from the desktop record and from Omarchy.
## Requirements
### Requirement: The tool commands are the only writer of owned tool keys

`tesseract tool` SHALL be the only writer the operator uses for the theme, permission, key, memory, and sidebar settings tesseract owns inside Grok, Claude, Codex, and Antigravity files that the tool also writes. The owned keys SHALL be exactly: in `~/.grok/config.toml`, `[ui] theme`, `[ui] vim_mode`, `[features] terminal_theme`, `[features] sidebar`, and `[memory_v2] enabled`; in `~/.grok/pager.toml`, `[scrollback.blocks.prompt] bg`; in `~/.claude/settings.json`, `theme`, `tui`, `permissions.defaultMode`, and `skipDangerousModePermissionPrompt`; in `~/.codex/config.toml`, the top-level `theme` and the tables `[tui.keymap.global]`, `[tui.keymap.composer]`, and `[tui.keymap.pager]`; in `~/.gemini/antigravity-cli/settings.json`, `colorScheme`, `altScreenMode`, `toolPermission`, and `artifactReviewPolicy`. `~/.claude/keybindings.json` is a whole file tesseract owns: its source SHALL be `claude/keybindings.json` in the tesseract repo, installed by `install.sh`, and no tool command SHALL read or write it. `~/.gemini/antigravity-cli/keybindings.json` is likewise a whole file tesseract owns: its source SHALL be `agy/keybindings.json` in the tesseract repo, installed by `install.sh`, and no tool command SHALL read or write it. `tesseract set theme` SHALL remain the Omarchy theme. The tool commands MUST NOT go through `tesseract set theme`, the desktop record, or any Omarchy command, and the desktop parser MUST reject them.

#### Scenario: set theme stays the Omarchy theme

- **GIVEN** the operator runs `tesseract set theme tokyo-night`
- **WHEN** the command runs
- **THEN** it MUST set the Omarchy theme
- **AND** it MUST NOT write any Grok, Claude, Codex, or Antigravity file

#### Scenario: A tool command does not reach the desktop

- **GIVEN** the operator runs `tesseract tool set codex theme mono-dark`
- **WHEN** the command runs
- **THEN** it MUST NOT run Omarchy
- **AND** it MUST NOT open the desktop record

### Requirement: The tool record is its own database

Tesseract SHALL keep the tool record in the sqlite database `tesseract-tools` at `$XDG_RUNTIME_DIR/tesseract-tools/tesseract-tools.sqlite`, backed up to `s3://backups/tesseract-tools.sqlite`, through `internal/appdb`. Its rows MUST NOT be stored in `tesseract-desktop`. After a write that leaves at least one row, tesseract SHALL put the file to s3. A failed put MUST be reported on stderr and MUST NOT roll back the local write. When `SQLX_ROOT` is set, s3 MUST NOT be called.

#### Scenario: A failed put keeps the write

- **GIVEN** s3 refuses the put
- **WHEN** the operator runs `tesseract tool set grok theme terminal`
- **THEN** the command MUST succeed
- **AND** stderr MUST name the failed put
- **AND** the row MUST remain in the local record

#### Scenario: An empty record is not published

- **GIVEN** the record has no rows
- **WHEN** the operator runs `tesseract tool list`
- **THEN** it MUST print nothing
- **AND** tesseract MUST NOT put the file to s3

### Requirement: snapshot reads and apply writes only owned keys

`tesseract tool snapshot [grok|claude|codex|agy]` SHALL read the owned keys of the named tool, or of Grok, Claude, Codex, and Antigravity when no tool is named, and replace that tool's rows. `tesseract tool apply [grok|claude|codex|agy]` SHALL write the named tool's rows, or those four tools' rows, into their files. Apply SHALL change only the owned keys and MUST leave every other byte of each file unchanged. A Claude apply that writes `permissions.defaultMode` MUST leave every other key inside `permissions` unchanged. A Grok apply that writes `[memory_v2] enabled` MUST leave `[memory] enabled` and every other Grok memory key unchanged. A Grok apply that writes `[features] sidebar` MUST leave every other `[features]` key unchanged. Snapshot and apply MUST NOT copy any other key into the record, a log, or the output, and MUST NOT read, write, or create `~/.claude/keybindings.json` or `~/.gemini/antigravity-cli/keybindings.json`. A missing file SHALL be created only for `~/.grok/pager.toml`. When `~/.grok/config.toml`, `~/.claude/settings.json`, or `~/.codex/config.toml` is missing, the command MUST fail and MUST change nothing. When no tool is named and `~/.gemini/antigravity-cli/settings.json` is missing, snapshot and apply SHALL skip Antigravity and say so on stderr. When Antigravity is named and that file is missing, the command MUST fail and MUST change nothing. Key order in `settings.json` MUST be kept for keys tesseract does not own. When `[memory_v2] enabled` is absent, snapshot MUST record no Grok memory row. When `[features] sidebar` is absent, snapshot MUST record no Grok sidebar row.

#### Scenario: Apply leaves the Codex provider token alone

- **GIVEN** `~/.codex/config.toml` holds a provider table with a bearer token
- **WHEN** the operator runs `tesseract tool apply codex`
- **THEN** the token line MUST stay at the same place with the same bytes
- **AND** the token MUST NOT appear in the record or the output

#### Scenario: A missing settings file changes nothing

- **GIVEN** `~/.claude/settings.json` does not exist
- **WHEN** the operator runs `tesseract tool apply`
- **THEN** the command MUST fail
- **AND** no tool file MUST be written

#### Scenario: A missing pager file is created

- **GIVEN** the record holds a Grok prompt background and `~/.grok/pager.toml` does not exist
- **WHEN** the operator runs `tesseract tool apply grok`
- **THEN** `~/.grok/pager.toml` MUST hold `[scrollback.blocks.prompt]` with that `bg`

#### Scenario: Claude keybindings are left alone

- **GIVEN** `~/.claude/keybindings.json` holds bindings
- **WHEN** the operator runs `tesseract tool snapshot claude` and then removes the file and runs `tesseract tool apply claude`
- **THEN** the record MUST hold no Claude binding
- **AND** `~/.claude/keybindings.json` MUST still not exist

#### Scenario: Antigravity keybindings are left alone

- **GIVEN** `~/.gemini/antigravity-cli/keybindings.json` holds bindings
- **WHEN** the operator runs `tesseract tool snapshot agy` and then removes the file and runs `tesseract tool apply agy`
- **THEN** the record MUST hold no Antigravity binding
- **AND** `~/.gemini/antigravity-cli/keybindings.json` MUST still not exist

#### Scenario: A missing Antigravity file is skipped when no tool is named

- **GIVEN** `~/.gemini/antigravity-cli/settings.json` does not exist
- **WHEN** the operator runs `tesseract tool snapshot`
- **THEN** Grok, Claude, and Codex MUST be recorded
- **AND** stderr MUST say Antigravity was skipped
- **AND** the record MUST hold no Antigravity row

#### Scenario: Apply keeps the Claude allow list

- **GIVEN** `~/.claude/settings.json` holds `permissions.allow` and the record holds `permissions.defaultMode` `bypassPermissions`
- **WHEN** the operator runs `tesseract tool apply claude`
- **THEN** `permissions.defaultMode` MUST be `bypassPermissions`
- **AND** `permissions.allow` MUST stay at the same place with the same bytes

#### Scenario: Snapshot skips a missing Grok memory key

- **GIVEN** `~/.grok/config.toml` has no `[memory_v2] enabled`
- **WHEN** the operator runs `tesseract tool snapshot grok`
- **THEN** the record MUST hold no Grok memory row

#### Scenario: Snapshot skips a missing Grok sidebar key

- **GIVEN** `~/.grok/config.toml` has no `[features] sidebar`
- **WHEN** the operator runs `tesseract tool snapshot grok`
- **THEN** the record MUST hold no Grok sidebar row

#### Scenario: Apply leaves the older Grok memory key alone

- **GIVEN** `~/.grok/config.toml` holds `[memory] enabled = false` and the record holds Grok memory `true`
- **WHEN** the operator runs `tesseract tool apply grok`
- **THEN** `[memory_v2] enabled` MUST be `true`
- **AND** `[memory] enabled` MUST stay `false` at the same place with the same bytes

### Requirement: list prints the tool record

`tesseract tool list` SHALL print every row, one tab-separated line per row: the tool, `setting`, the name, and the value; or `codex`, `bind`, the Codex scope, the action, and the comma-separated chords.

#### Scenario: A Codex binding is listed

- **GIVEN** the record binds the Codex pager action `scroll_up` to `up` and `k`
- **WHEN** the operator runs `tesseract tool list`
- **THEN** it MUST print `codex`, `bind`, `pager`, `scroll_up`, and `up,k` on one line

### Requirement: set and codex bind write the record and apply that tool

`tesseract tool set grok theme <name>`, `set grok vim on|off`, `set grok memory on|off`, `set grok sidebar on|off`, `set grok prompt-bg <value>`, `set claude theme <name>`, `set claude tui <name>`, `set claude permission-mode <name>`, `set claude skip-permission-prompt on|off`, `set codex theme <name>`, `set agy color-scheme <name>`, `set agy alt-screen <name>`, `set agy tool-permission <name>`, and `set agy artifact-review <name>` SHALL write one setting row. `tesseract tool bind codex <scope> <action> <chord>[,<chord>...]` SHALL write one binding row, and `tesseract tool unbind codex <scope> <action>` SHALL remove one. Each SHALL then apply that one tool. When the tool has no rows yet, its files SHALL be read into the record first. `tesseract tool bind claude` and `tesseract tool unbind claude` MUST fail with an error that names `claude/keybindings.json` and MUST write nothing. `tesseract tool bind agy` and `tesseract tool unbind agy` MUST fail with an error that names `agy/keybindings.json` and MUST write nothing. Grok has no keybindings file; `vim` is its key setting. `set grok memory on` SHALL store `true`, and `set grok memory off` SHALL store `false`. `set grok sidebar on` SHALL store `true`, and `set grok sidebar off` SHALL store `false`. When `[memory_v2]` is missing, apply SHALL create that table and write `enabled`. When `[features]` is missing, apply SHALL create that table and write `sidebar`.

#### Scenario: Vim mode is turned off

- **GIVEN** `~/.grok/config.toml` has `[ui] vim_mode = true`
- **WHEN** the operator runs `tesseract tool set grok vim off`
- **THEN** that line MUST read `vim_mode = false`
- **AND** every other line of the file MUST be unchanged

#### Scenario: A Claude bind is refused

- **WHEN** the operator runs `tesseract tool bind claude Global ctrl+t app:toggleTodos`
- **THEN** the command MUST fail and name `claude/keybindings.json`
- **AND** `~/.claude/keybindings.json` and the record MUST be unchanged

#### Scenario: An Antigravity bind is refused

- **WHEN** the operator runs `tesseract tool bind agy Global ctrl+k navigation.half_page_up`
- **THEN** the command MUST fail and name `agy/keybindings.json`
- **AND** `~/.gemini/antigravity-cli/keybindings.json` and the record MUST be unchanged

#### Scenario: A Codex action is unbound

- **GIVEN** the record binds the Codex composer action `queue`
- **WHEN** the operator runs `tesseract tool unbind codex composer queue`
- **THEN** `[tui.keymap.composer]` MUST no longer hold `queue`
- **AND** the lines after that table MUST be unchanged

#### Scenario: Antigravity uses the terminal color scheme

- **GIVEN** `~/.gemini/antigravity-cli/settings.json` holds `colorScheme` `dark` and another key
- **WHEN** the operator runs `tesseract tool set agy color-scheme terminal`
- **THEN** `colorScheme` MUST be `terminal`
- **AND** the other key MUST be unchanged

#### Scenario: Grok memory is turned on

- **GIVEN** `~/.grok/config.toml` has `[memory_v2] enabled = false` and another key
- **WHEN** the operator runs `tesseract tool set grok memory on`
- **THEN** that line MUST read `enabled = true`
- **AND** the other key MUST be unchanged

#### Scenario: A missing Grok memory table is created

- **GIVEN** `~/.grok/config.toml` has no `[memory_v2]` table
- **WHEN** the operator runs `tesseract tool set grok memory on`
- **THEN** the file MUST end with `[memory_v2]` and `enabled = true`
- **AND** every earlier byte of the file MUST be unchanged

#### Scenario: Grok sidebar is turned off

- **GIVEN** `~/.grok/config.toml` has `[features] sidebar = true` and `terminal_theme = true`
- **WHEN** the operator runs `tesseract tool set grok sidebar off`
- **THEN** that line MUST read `sidebar = false`
- **AND** `terminal_theme` MUST stay `true` at the same place with the same bytes

### Requirement: The tool record holds no Claude keybindings

The tool record MUST NOT hold Claude keybindings. Opening a record that still holds Claude `tool_binding` rows SHALL delete them and publish the file.

#### Scenario: Old Claude rows are deleted

- **GIVEN** the record holds a Claude binding row
- **WHEN** the operator runs `tesseract tool list`
- **THEN** the record MUST hold no Claude binding row afterward

### Requirement: Tesseract owns the single Grok CLI launcher

When `~/.grok/bin/grok` exists, `tesseract tool apply [grok]`, `tesseract apply desktop`, and `install.sh` SHALL ensure `~/.local/bin/grok` is a symlink to `~/.grok/bin/grok` and SHALL write the Omarchy account dispatcher `~/.local/state/omarchy/agent-accounts/bin/grok` so it selects `GROK_HOME` via `omarchy-agent-account-home grok` when unset and directly executes `exec "$HOME/.grok/bin/grok" "$@"`. The dispatcher MUST NOT run `k2so grok`, `omarchy-agent-account-exec`, or `/usr/bin/grok`. When `~/.grok/bin/grok` does not exist, tesseract MUST leave both paths untouched and MUST NOT create broken symlinks or shims.

#### Scenario: Apply grok unifies bare grok to the Grok Build CLI

- **GIVEN** `~/.grok/bin/grok` exists and `~/.local/state/omarchy/agent-accounts/bin/grok` currently execs `k2so grok`
- **WHEN** `tesseract tool apply grok` or `tesseract apply desktop` runs
- **THEN** `~/.local/bin/grok` MUST symlink to `~/.grok/bin/grok`
- **AND** `~/.local/state/omarchy/agent-accounts/bin/grok` MUST select the Omarchy Grok account when `GROK_HOME` is unset and exec `~/.grok/bin/grok "$@"`
- **AND** `~/.local/state/omarchy/agent-accounts/bin/grok` MUST NOT invoke `k2so` or `/usr/bin/grok`

#### Scenario: Missing Grok Build binary writes no broken shim

- **GIVEN** `~/.grok/bin/grok` does not exist
- **WHEN** `tesseract tool apply grok` or `tesseract apply desktop` runs
- **THEN** tesseract MUST NOT create `~/.local/bin/grok` or `~/.local/state/omarchy/agent-accounts/bin/grok`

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

### Requirement: A missing Grok sidebar key is written off

When `~/.grok/config.toml` exists and `[features] sidebar` is absent, `install.sh`, `tesseract tool apply` when grok is named or no tool is named, and `tesseract apply desktop` SHALL write `[features] sidebar = false`. When that key is already present, those commands MUST leave it unchanged unless the tool record holds a Grok sidebar row and apply writes that row. When `~/.grok/config.toml` does not exist, those commands MUST NOT create it. The write MUST leave every other byte of the file unchanged. A missing `[features]` table SHALL be created.

#### Scenario: Apply grok turns off a missing sidebar key

- **GIVEN** `~/.grok/config.toml` has `[features] terminal_theme = true` and no `sidebar` key
- **WHEN** `tesseract tool apply grok` runs
- **THEN** `[features] sidebar` MUST be `false`
- **AND** `terminal_theme` MUST stay `true` at the same place with the same bytes

#### Scenario: Apply grok leaves a present sidebar key

- **GIVEN** `~/.grok/config.toml` has `[features] sidebar = true` and the record holds no Grok sidebar row
- **WHEN** `tesseract tool apply grok` runs
- **THEN** that line MUST stay `sidebar = true`

#### Scenario: Apply desktop turns off a missing sidebar key

- **GIVEN** `~/.grok/config.toml` has no `[features] sidebar`
- **WHEN** `tesseract apply desktop` runs
- **THEN** `[features] sidebar` MUST be `false`

#### Scenario: Install turns off a missing sidebar key

- **GIVEN** `~/.grok/config.toml` has no `[features] sidebar`
- **WHEN** `install.sh` finishes
- **THEN** `[features] sidebar` MUST be `false`

