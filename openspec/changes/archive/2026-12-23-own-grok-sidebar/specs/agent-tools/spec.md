## MODIFIED Requirements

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

## ADDED Requirements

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
