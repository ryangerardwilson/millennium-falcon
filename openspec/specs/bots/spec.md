# bots Specification

## Purpose
TBD - created by archiving change adopt-millennium-falcon-monorepo. Update Purpose after archive.
## Requirements
### Requirement: Four named bots with isolated config
The system MUST provide five shipboard bots under `mf`: `r2d2` (tooling), `k2so` (security harness), `c3po` (personal website and daily release-notes publisher), `r3x` (DJ / music player), and `l337` (cross-agent memory and MCP server), each configured via `~/.mf/config/bots/<bot>/config.yaml`.

#### Scenario: R2-D2 tooling commands
- **WHEN** an agent or user runs `mf r2d2 <tool>` (such as `ast`, `gmail`, `gcal`, `slack`, `notify`, `pass`, `tunnel`, `clippy`, `dirt`, `deport`, `idealake`, `mess`)
- **THEN** `r2d2` reads its configuration from `~/.mf/config/bots/r2d2/config.yaml`, secrets from `~/.mf/secrets/` or `nebula crypt`, and executes without opening a TUI; `looptab` and `skills` are not dispatched by `r2d2` and live in `mf cockpit`.

#### Scenario: K-2SO security harness
- **WHEN** the operator runs `mf k2so ...`
- **THEN** `k2so` enforces session confinement, worktree isolation, workspace trust, and brokered `aws`/`gh`/`gmail`/`mf` commands using `~/.mf/config/bots/k2so/config.yaml` and `~/.mf/state/k2so/`, with shim dispatch overhead kept under `< 25 ms` p95.

#### Scenario: C-3PO website ownership and copy management
- **WHEN** the operator runs `mf c3po` or `mf c3po release run`
- **THEN** `c3po` opens the `ryangerardwilson.com` management TUI or runs the configurable daily release-notes pipeline (reading `RGW_API_KEY` via `nebula crypt`, settings from `~/.mf/config/bots/c3po/config.yaml`, and editable editorial prompts under `~/.mf/config/bots/c3po/editorial/`), and both `bots/c3po/site/` and `internal/bots/c3po/` share contract types generated from `openapi/openapi.yaml` and validate HTTP requests and responses against it.

#### Scenario: R-3X DJ player
- **WHEN** the operator runs `mf r3x ...` or opens the R-3X tab in the `Super+T` launcher
- **THEN** `r3x` manages playback, cassette radials, YouTube downloads, and Nebula S3 music sync using `~/.mf/config/bots/r3x/config.yaml` and `musica.sqlite`.

#### Scenario: L337 shared cross-agent memory and MCP
- **WHEN** an agent harness runs `mf l337 mcp` or `mf cockpit looptab` runs `mf l337 harvest` / `mf l337 dream`
- **THEN** `l337` loads `~/.mf/config/bots/l337/config.yaml`, serves memory search/get/remember/forget over stdio MCP or updates the Markdown/FTS5 store with transactional indexing, content-hash reconciliation, and deterministic observation keys backed up via Nebula S3 and `nebula keep`.

### Requirement: C-3PO release notes run hourly until a post is published for the day
`C3POReleaseNotesConfig.Effective()` SHALL default `Schedule` to `"*-*-* *:00:00"` so `mf c3po release timer install` schedules `mf-c3po-releases.timer` hourly with `Persistent=true`.

When `mf c3po release run` runs without `--dry-run` and without `--force`, it SHALL ensure at most one automatic publication per calendar day (`dateKey` in `YYYY-MM-DD`):
- It SHALL check `~/.mf/state/c3po/runs/<dateKey>/published.json` before resolving credentials, harvesting commits, or invoking the authoring worker; when present, it SHALL return `decision: skip` and exit 0 immediately.
- When the local marker is absent, `Pipeline.Run` SHALL check the site publisher for any already-published release (`status == "published"`) with matching `date_key`; if found, it SHALL write `published.json` locally and return `decision: skip` without harvesting or invoking the worker.
- It SHALL write `published.json` ONLY after `PublishRelease` succeeds with `status == "published"`. Skipped runs, draft runs, dry runs, and failed runs SHALL NOT write `published.json`, so subsequent hourly ticks continue retrying until a post is published for the day.
- Passing `--force` SHALL bypass the already-published skip gate.

#### Scenario: Hourly default schedule is installed on the timer
- **GIVEN** a `C3POReleaseNotesConfig` with an empty `schedule`
- **WHEN** `InstallTimer` writes `mf-c3po-releases.timer`
- **THEN** the timer MUST contain `OnCalendar=*-*-* *:00:00` and `Persistent=true`

#### Scenario: Already published today skips locally without harvesting or calling the worker
- **GIVEN** `~/.mf/state/c3po/runs/2027-01-02/published.json` exists
- **WHEN** `Pipeline.Run` runs for `2027-01-02` without `DryRun` or `Force`
- **THEN** it MUST return `Decision: "skip"` with reason naming `2027-01-02`
- **AND** it MUST NOT harvest GitHub or invoke the worker

#### Scenario: Remote published post for the day skips and backfills local marker
- **GIVEN** no local `published.json` exists for `2027-01-02`
- **AND** the site publisher already has a `published` release with `date_key == "2027-01-02"`
- **WHEN** `Pipeline.Run` runs for `2027-01-02` without `DryRun` or `Force`
- **THEN** it MUST backfill `~/.mf/state/c3po/runs/2027-01-02/published.json`
- **AND** it MUST return `Decision: "skip"` without invoking the worker

#### Scenario: Failed, skipped, or draft runs do not block later hourly retries
- **GIVEN** an earlier run for `2027-01-02` returned `skip` or published only a `draft`
- **WHEN** a subsequent hourly run executes for `2027-01-02` with qualifying commits
- **THEN** `published.json` MUST NOT have been written by the earlier run
- **AND** the later run MUST proceed to author and publish, then write `published.json`

