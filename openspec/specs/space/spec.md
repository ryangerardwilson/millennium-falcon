# space Specification

## Purpose
TBD - created by archiving change follow-space-while-held. Update Purpose after archive.
## Requirements
### Requirement: The Super+T menu does not open the space navigator

In the Super+T tmux view, Tab SHALL walk the tmux sessions, Musica, and the Slack desk, and SHALL NOT show the space navigator. The next Super+T SHALL open on the tmux sessions. `tesseract open space` SHALL still open the interactive navigator.

#### Scenario: Tab skips the space
- **GIVEN** the Super+T tmux view is showing the sessions
- **WHEN** the operator presses Tab
- **THEN** Musica MUST show
- **AND** the space navigator MUST NOT show

### Requirement: The navigator can follow the active workspace

When the host sets follow mode, the navigator SHALL open on the workspace named by the host, or on the active workspace when none is named. It SHALL then read the space again and, when the active workspace changes, SHALL move the selection to that workspace so the stage animates the move. Follow mode MUST NOT take the keyboard. A later list MUST NOT reset the selection to the opening place.

#### Scenario: The selection moves to the new active workspace
- **GIVEN** follow mode is on and the navigator is showing workspace 2
- **WHEN** the active workspace becomes 3
- **THEN** the selection MUST move to workspace 3

