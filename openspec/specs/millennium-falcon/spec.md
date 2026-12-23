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

