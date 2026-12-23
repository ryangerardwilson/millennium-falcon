# Change: Absorb Looptab and Skills into Cockpit, Add Fresh-Laptop Bootstrap, Retire Genesys

## Why

1. `looptab` was split across three places: a standalone compiled binary (`~/.local/bin/looptab`, whose source had been deleted from the retired home repo), `mf r2d2 looptab` (jobs-file registration), and `mf cockpit looptab` (the operator TUI). Absorbing both the scheduler engine and jobs catalog into `mf cockpit looptab` eliminates the unversioned standalone binary and keeps scheduling in one shipboard surface.
2. `skills` was split between `mf r2d2 skills` (store/sync CLI) and `mf cockpit skills` (TUI). Moving the store/sync implementation into `mf cockpit skills` gives Cockpit sole ownership of operator-managed skills while preserving the `C3PO_ACTOR=agent` write guardrail.
3. Setting up a new laptop previously depended on `genesys`. Once `nebula` is installed and the Vultr SSH key is configured, installing `mf` should be sufficient to restore `~/.mf/config/` from Nebula S3, sync public and private skills into `~/.agents/skills/`, configure agent MCP/hook wiring, and start `mf-looptab.service` — allowing `genesys` to be retired.

## What Changes

- **Absorb Looptab into Cockpit (`internal/cockpit/looptab/`):**
  - Import the Go scheduler engine (parser, runner, scheduler, active status, inspect, stream, kill, now, service, sqlxdb run history) into `internal/cockpit/looptab/engine/` and the jobs-file catalog into `internal/cockpit/looptab/catalog/`.
  - Store Looptab config (`looptab`, `config.json`, `files.json`, and registered jobs files) under `~/.mf/config/cockpit/looptab/` (backed up/restored with `mf config backup`/`restore`), keeping `~/.local/state/looptab/` and `looptab.sqlite` run history intact.
  - Dispatch both TUI (`mf cockpit looptab`) and scheduler/catalog subcommands (`run`, `now`, `check`, `status`, `inspect`, `stream`, `kill`, `service`, `list`, `register`, `remove`, `show`) in process without shelling out to a standalone `looptab` binary.
  - Remove `looptab` from `mf r2d2` (`internal/bots/r2d2/looptab`).
- **Move Skills into Cockpit (`internal/cockpit/skills/`):**
  - Move `internal/bots/r2d2/skills/` into `internal/cockpit/skills/store/`.
  - Dispatch both TUI (`mf cockpit skills`) and store CLI subcommands (`save`, `remove`, `rename`, `list`, `get`, `promote`, `sync`) through `mf cockpit skills`.
  - Allow `mf cockpit skills sync` to auto-clone/fast-forward `https://github.com/ryangerardwilson/skills` when `--repo` is omitted.
  - Remove `skills` from `mf r2d2` (`internal/bots/r2d2/skills`).
- **Fresh-Laptop Bootstrap (`mf bootstrap` + `install.sh`):**
  - Add `mf bootstrap` (`internal/bootstrap/`), called idempotently during `install.sh` (disableable with `MF_INSTALL_BOOTSTRAP=0`): restores `~/.mf/config/` from Nebula S3 if `ship.yaml` is missing, links `~/.config/looptab` to `~/.mf/config/cockpit/looptab`, syncs public + private skills into `~/.agents/skills/`, and idempotently wires `l337` MCP, `mf r2d2 ast hook`, and `~/.agents/AGENTS.md`.
  - Add `mf-looptab.service` to `install.sh` and retire legacy `looptab.service` and `genesys*` user units.
  - Update desktop bar (`tesseract.activity.qml`, `omarchy-bar/shell.qml`, `omarchy-bar/status.sh`) and Cockpit `health` catalog (`mf-looptab.service`, `mf-snapshot.timer`, `mf-restore.service`, `mf-slack.timer`, removing `genesys.timer`).
  - Retire standalone `genesys` and `looptab` launchers on this machine and archive `ryangerardwilson/genesys`.

## Impact

- Affected specs: `cockpit`, `bots`, `millennium-falcon`.
- Affected code: `cmd/mf/main.go`, `internal/core/paths/`, `internal/core/config/`, `internal/cockpit/looptab/`, `internal/cockpit/skills/`, `internal/cockpit/cli/`, `internal/cockpit/health/`, `internal/bots/r2d2/`, `internal/bootstrap/`, `desktop/`, `install.sh`, `architecture_test.go`.
