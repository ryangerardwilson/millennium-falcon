## MODIFIED Requirements

### Requirement: The cleaner plans before it removes

`tesseract clean plan` SHALL measure free space and write a plan of eligible paths. It MUST NOT delete. `tesseract clean run` SHALL write the same plan, then remove each planned path whose class is accepted. `tesseract clean disk` SHALL do the same work as `tesseract clean run`. When `~/.tesseract/config/clean.json` is missing, the accepted classes SHALL be `cache` and `sessions`, and the run SHALL execute. When that file sets `plan_only` to true, the run MUST NOT delete. When that file lists `accept`, only those classes SHALL be removed. The public defaults SHALL NOT name a personal home directory. Machine floors, accepted classes, plan-only mode, and the Grok review switch SHALL live in that config file.

#### Scenario: Plan leaves the cache

- **GIVEN** a cache file inside a named cache root
- **WHEN** the operator runs `tesseract clean plan`
- **THEN** the plan MUST name that file
- **AND** the file MUST still exist

#### Scenario: A missing config stays plan-only

- **GIVEN** no `clean.json` and a cache file inside a named cache root older than the keep window
- **WHEN** the operator runs `tesseract clean run`
- **THEN** that file MUST be gone

#### Scenario: A missing config executes the plan

- **GIVEN** no `clean.json` and a cache file inside a named cache root older than the keep window
- **WHEN** the operator runs `tesseract clean run`
- **THEN** that file MUST be gone

#### Scenario: Disk starts the same run

- **GIVEN** no `clean.json` and a cache file inside a named cache root older than the keep window
- **WHEN** the operator runs `tesseract clean disk`
- **THEN** that file MUST be gone

#### Scenario: Plan-only config leaves the cache

- **GIVEN** `clean.json` sets `plan_only` to true and a cache file inside a named cache root older than the keep window
- **WHEN** the operator runs `tesseract clean run`
- **THEN** that file MUST stay
