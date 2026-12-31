# millennium-falcon Specification

## Purpose
TBD - created by archiving change adopt-millennium-falcon-monorepo. Update Purpose after archive.
## Requirements
### Requirement: Single mf CLI and root directory
The system MUST ship a single installed executable `mf` on `PATH` whose root directory is `~/.mf` (overridable via `MF_ROOT`) and MUST dispatch all ship, cockpit, and bot capabilities strictly as `mf` subcommands.

#### Scenario: Subcommand dispatch
- **WHEN** the operator or an agent runs `mf <command>`
- **THEN** `mf` dispatches directly to the ship core, `cockpit`, `r2d2`, `k2so`, `c3po`, or `r3x` without requiring standalone bot executables on `PATH`.

#### Scenario: Fast path for ast hook
- **WHEN** an agent harness invokes `mf r2d2 ast hook`
- **THEN** `mf` executes only the `r2d2/ast` hook path without initializing unrelated bots or SQLite stores, completing within a 15 ms p95 budget.

### Requirement: Unified secret-free YAML configuration and Nebula backup
The system MUST store hand-edited configuration in `~/.mf/config/ship.yaml` and `~/.mf/config/bots/<bot>/config.yaml`, parse YAML strictly at the boundary, refuse secrets in `config.yaml`, and support migration and Nebula S3 backup/restore.

#### Scenario: Strict YAML validation
- **WHEN** a `config.yaml` file contains an unknown field
- **THEN** the config loader returns an explicit validation error instead of silently ignoring the field.

#### Scenario: Config migration from legacy paths
- **WHEN** the operator runs `mf config migrate`
- **THEN** legacy configs under `~/.config/c3po/`, `~/.config/crusade/`, and `~/.tesseract/config/` are converted idempotently into `~/.mf/config/` and local tokens into `~/.mf/secrets/` without losing existing settings.

#### Scenario: Nebula config backup and restore
- **WHEN** the operator runs `mf config backup`
- **THEN** `mf` verifies no secret tokens exist under `~/.mf/config/` and uploads the YAML config tree to Nebula S3, and `mf config restore` restores it onto a clean `~/.mf`.

### Requirement: Enforced package dependency boundaries
The repository MUST enforce its acyclic module dependency graph in automated Go tests (`architecture_test.go`), failing `go test` whenever a package introduces a disallowed import or shells out from `cockpit`.

#### Scenario: Boundary violation fails tests
- **WHEN** any package imports a module outside its declared dependency rule
- **THEN** `GOWORK=off go test .` fails naming the offending package and import.

### Requirement: Fresh-laptop bootstrap after Nebula installation
Once `nebula` is installed and the 1Password service account token (`OP_SERVICE_ACCOUNT_TOKEN` or token file) is present, installing `mf` MUST bring the workstation to a complete ready state via `mf bootstrap` with no post-bootstrap credential steps: loading the Vultr SSH key, `wstunnel` proxy, `gh` authentication, and `~/.mf/secrets/` (`gmail`, `gcal`, `slack`) from `nebula crypt Root`, restoring `~/.mf/config/` from Nebula S3 when absent, syncing public and private skills into `~/.agents/skills/`, configuring agent MCP and PreToolUse AST hooks, and installing `mf-looptab.service`.

#### Scenario: Fresh machine install restores config and skills
- **WHEN** `mf bootstrap` runs on a machine with `nebula` and the 1Password service account token configured and no existing `~/.ssh/keys/vultr-del-vc2`, `~/.mf/secrets/r2d2/gmail`, or `~/.mf/config/ship.yaml`
- **THEN** `mf` persists the 1Password token (`0600`), materializes SSH (`vultr-del-vc2`, `del-vc2-proxy`, `Host del-vc2` in `~/.ssh/config`), authenticates `gh` via stdin, restores `~/.mf/secrets/` from `MF_SECRETS_BUNDLE`, restores `~/.mf/config/` from `s3://backups/mf-config.tar.gz`, syncs public and private skills into `~/.agents/skills/`, and writes `mf l337 mcp` and `mf r2d2 ast hook` wiring without printing any secret value.

#### Scenario: Existing machine install preserves local config
- **WHEN** `mf bootstrap` runs on a machine that already has `~/.ssh/keys/vultr-del-vc2`, `~/.mf/secrets/`, and `~/.mf/config/ship.yaml`
- **THEN** `mf` leaves existing local config and credentials intact while idempotently ensuring harness wiring and skills stay synchronized.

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

