## MODIFIED Requirements

### Requirement: A running clean shows on the bar

`tesseract clean status` SHALL print whether a run is active and when it started. While a run is active, the activity widget SHALL show `[clean:<timer>]`, using the same `[<process_name>:<timer>]` format as a Looptab job.

#### Scenario: Status is idle

- **WHEN** no clean run is active
- **THEN** `tesseract clean status` MUST print that the cleaner is idle

#### Scenario: Active clean shows its process name and timer

- **GIVEN** a `tesseract clean` run is active
- **WHEN** the bar activity widget formats its status text
- **THEN** the token MUST be `[clean:<timer>]`
