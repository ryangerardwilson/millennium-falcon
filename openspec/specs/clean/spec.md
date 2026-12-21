# clean Specification

## Purpose
TBD - created by archiving change add-a-disk-clean-drive. Update Purpose after archive.
## Requirements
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

### Requirement: Removal stays inside named roots

The cleaner MAY remove regenerable cache files older than the keep window, and MAY retire an ended session directory unused for 30 days. A session worktree SHALL be removed only with `git worktree remove` and without `--force`. A refused worktree SHALL stay. The cleaner MUST NOT delete Snapper snapshots, Trash, swap, source trees, credentials, or agent session history. A path outside the allowlisted roots, a symlink that leaves its root, a busy path, or a path whose size changed after the plan SHALL be skipped. The cleaner MUST NOT run `rm -rf` on a parent directory. Antibloat apply and snapshot deletion MUST NOT run.

#### Scenario: An old cache file is removed

- **GIVEN** `plan_only` is false, the cache class is accepted, and a file inside the cache root is older than the keep window
- **WHEN** the operator runs `tesseract clean run`
- **THEN** that file MUST be gone

#### Scenario: A path outside the cache root stays

- **GIVEN** a file beside the cache root
- **WHEN** the operator runs `tesseract clean run`
- **THEN** that file MUST stay

### Requirement: Grok reviews and does not delete

When the config enables Grok review, `tesseract clean run` SHALL ask Grok Build CLI to classify the plan. The cleaner MUST NOT treat that reply as permission to delete a path the plan did not already mark eligible.

#### Scenario: Review does not widen the plan

- **GIVEN** Grok review is enabled and the reply names an extra path
- **WHEN** the run finishes
- **THEN** that extra path MUST stay

### Requirement: A running clean shows on the bar

`tesseract clean status` SHALL print whether a run is active and when it started. While a run is active, the activity widget SHALL show `[clean:<timer>]`, using the same `[<process_name>:<timer>]` format as a Looptab job.

#### Scenario: Status is idle

- **WHEN** no clean run is active
- **THEN** `tesseract clean status` MUST print that the cleaner is idle

#### Scenario: Active clean shows its process name and timer

- **GIVEN** a `tesseract clean` run is active
- **WHEN** the bar activity widget formats its status text
- **THEN** the token MUST be `[clean:<timer>]`

### Requirement: The cleaner runs every day at 05:00

Install SHALL write a user timer that starts `tesseract clean run` at 05:00 local time each day. The timer SHALL be persistent, so a missed run starts after the machine is next awake.

#### Scenario: The timer is set for 05:00

- **WHEN** install writes the cleaner timer
- **THEN** the timer MUST name 05:00
- **AND** the timer MUST start `tesseract clean run`

