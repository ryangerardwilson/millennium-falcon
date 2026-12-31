## ADDED Requirements

### Requirement: Unified ORM persistence with versioned migrations
Every SQLite and PostgreSQL store owned by Millennium Falcon MUST read and write through the project ORM (`gorm.io/gorm`) with typed query clauses, bound parameters, and versioned idempotent migrations—never string-concatenated SQL.

#### Scenario: Opening an existing operator SQLite database
- **WHEN** `mf` opens an existing SQLite database on an upgraded workstation
- **THEN** the versioned migration runner applies only pending additive migrations transactionally and preserves all existing operator records.

### Requirement: Isolated local development and deterministic synthetic seeding
The repository MUST provide a single local development command and standalone `seed` / `reset` commands that run cleanly against local stores with synthetic dummy data and refuse to execute against non-local or production environments.

#### Scenario: Running local seed against a production URL
- **WHEN** `seed` or `reset` is invoked with a non-loopback `DATABASE_URL` or non-local environment
- **THEN** the command refuses to run and exits non-zero without mutating any data.

### Requirement: Config projection for desktop launcher desks
`mf config desks` MUST project configured desks from `~/.mf/config/ship.yaml` as JSON so launcher scripts never read legacy `desks.json` files directly.

#### Scenario: Launcher requests desk metadata
- **WHEN** a launcher helper script invokes `mf config desks`
- **THEN** `mf` prints the validated desk list from `ship.yaml` as JSON and exits `0`.
