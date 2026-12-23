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

