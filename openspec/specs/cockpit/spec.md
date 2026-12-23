# cockpit Specification

## Purpose
TBD - created by archiving change adopt-millennium-falcon-monorepo. Update Purpose after archive.
## Requirements
### Requirement: Cockpit operator TUI
The system MUST expose the operator TUI as `mf cockpit [screen]`, preserving in-process calls to `r2d2`, `r3x`, and `ship/keyd` and excluding website copy management.

#### Scenario: Website management is absent from Cockpit
- **WHEN** the operator opens `mf cockpit` or runs `mf cockpit help`
- **THEN** website copy management (`web`) is not listed or dispatched by Cockpit; it is served by `mf c3po`.

### Requirement: Crusade absorbed into Cockpit
Cockpit MUST provide the former `crusade` goal, calendar, box, align, and NLP course modes under `mf cockpit crusade`, preserving `crusade.sqlite` and `nlp.sqlite` persistence via `nebula keep`.

#### Scenario: Launching Crusade from Cockpit
- **WHEN** the operator selects `crusade` in `mf cockpit` or runs `mf cockpit crusade`
- **THEN** Cockpit opens the Crusade TUI backed by `crusade.sqlite` and `nlp.sqlite` with its scratch `do` buffer under `~/.mf/state/cockpit/crusade/`.

### Requirement: Interactive km configuration in Cockpit
Cockpit MUST include a `km` configuration screen that edits sticky-key configuration in `~/.mf/config/ship.yaml` and applies it through `internal/ship/keyd` without introducing a `km` bot.

#### Scenario: Editing km bindings in Cockpit
- **WHEN** the operator opens `mf cockpit km`, updates a sticky-key mapping, and applies it
- **THEN** `~/.mf/config/ship.yaml` is updated through the config owner and `internal/ship/keyd` renders the updated keyd configuration.

### Requirement: Looptab scheduler and catalog absorbed into Cockpit
Cockpit MUST own both the Looptab scheduler engine and registered jobs catalog under `mf cockpit looptab`, storing schedule configuration under `~/.mf/config/cockpit/looptab/` (backed up with `~/.mf/config/`) and dispatching TUI and CLI subcommands (`run`, `now`, `check`, `status`, `inspect`, `stream`, `kill`, `service`, `list`, `register`, `remove`, `show`) in process without requiring a standalone `looptab` binary.

#### Scenario: Running Looptab scheduler via Cockpit
- **WHEN** `mf-looptab.service` runs `mf cockpit looptab run` or the desktop bar queries `mf cockpit looptab status json` / `watch`
- **THEN** Cockpit executes the scheduler engine in process against `~/.mf/config/cockpit/looptab/looptab` and reports active job status without shelling out to an external `looptab` binary.

#### Scenario: Editing and registering jobs files in Cockpit
- **WHEN** the operator opens `mf cockpit looptab` or runs `mf cockpit looptab list|register|remove|show`
- **THEN** Cockpit manages registered jobs files in `~/.mf/config/cockpit/looptab/files.json` and renders `~/.mf/config/cockpit/looptab/looptab`.

### Requirement: Skills store and CLI owned by Cockpit
Cockpit MUST own the public and private skill store and CLI under `mf cockpit skills`, exposing both the interactive Public/Private TUI (no arguments in a terminal) and non-interactive commands (`save`, `remove`, `rename`, `list`, `get`, `promote`, `sync`) while continuing to refuse writes when `C3PO_ACTOR=agent`.

#### Scenario: Syncing skills without an explicit repo path
- **WHEN** the operator or `mf bootstrap` runs `mf cockpit skills sync` without `--repo`
- **THEN** Cockpit clones or fast-forwards `https://github.com/ryangerardwilson/skills` in its managed directory, fetches private skills from `s3://skills/private/*/SKILL.md` via `nebula s3`, and publishes every public and private skill into `~/.agents/skills/`.

#### Scenario: Agent writes to skills remain refused
- **WHEN** `mf cockpit skills save|remove|rename|promote|sync` is invoked with `C3PO_ACTOR=agent`
- **THEN** Cockpit refuses the operation without reading private stores or writing files.

