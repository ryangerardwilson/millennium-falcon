## MODIFIED Requirements

### Requirement: The cleaner plans before it removes

`tesseract clean plan` SHALL measure free space and write a plan of eligible paths. It MUST NOT delete. `tesseract clean run` SHALL write the same plan, then remove a path only when `~/.tesseract/config/clean.json` lists its class in `accept` and `plan_only` is false. `tesseract clean disk` SHALL do the same work as `tesseract clean run`. A missing config SHALL stay plan-only. The public defaults SHALL NOT name a personal home directory. Machine floors, accepted classes, and the Grok review switch SHALL live in that config file.

#### Scenario: Plan leaves the cache

- **GIVEN** a cache file inside a named cache root
- **WHEN** the operator runs `tesseract clean plan`
- **THEN** the plan MUST name that file
- **AND** the file MUST still exist

#### Scenario: A missing config stays plan-only

- **GIVEN** no `clean.json`
- **WHEN** the operator runs `tesseract clean run`
- **THEN** eligible cache files MUST stay on disk

#### Scenario: Disk starts the same run

- **GIVEN** no `clean.json`
- **WHEN** the operator runs `tesseract clean disk`
- **THEN** eligible cache files MUST stay on disk

## ADDED Requirements

### Requirement: The cleaner runs every day at 05:00

Install SHALL write a user timer that starts `tesseract clean run` at 05:00 local time each day. The timer SHALL be persistent, so a missed run starts after the machine is next awake.

#### Scenario: The timer is set for 05:00

- **WHEN** install writes the cleaner timer
- **THEN** the timer MUST name 05:00
- **AND** the timer MUST start `tesseract clean run`
