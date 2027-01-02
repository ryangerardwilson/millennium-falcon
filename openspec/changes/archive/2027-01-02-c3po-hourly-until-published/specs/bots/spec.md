## ADDED Requirements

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
