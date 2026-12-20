## ADDED Requirements

### Requirement: Follow mode opens and turns quickly

When the host sets follow mode, the navigator SHALL open with a short snap and SHALL turn the orbit quickly when the active workspace changes. `tesseract open space` SHALL keep the longer interactive opening.

#### Scenario: Follow mode snaps onto the workspace
- **GIVEN** follow mode is on
- **WHEN** the navigator opens
- **THEN** the planet picture MUST settle with a short snap

#### Scenario: A follow workspace change turns quickly
- **GIVEN** follow mode is on and the navigator is showing workspace 2
- **WHEN** the active workspace becomes 3
- **THEN** the orbit MUST turn quickly to workspace 3
