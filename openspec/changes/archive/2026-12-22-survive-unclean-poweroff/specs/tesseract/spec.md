## MODIFIED Requirements

### Requirement: Session snapshots persist through nebula

Tesseract SHALL store session snapshots in a sqlite file it owns, `$XDG_RUNTIME_DIR/tesseract/tesseract.sqlite`, SHALL mirror that file atomically and fsynced to `~/.tesseract/state/tesseract.sqlite`, and SHALL back that file up through nebula's `s3` command to `s3://backups/tesseract.sqlite` after a snapshot that saves at least one session. It MUST NOT call nebula's `sql` command. When the runtime file is missing and no local mirror exists, it SHALL be fetched from s3 before it is opened and a get error other than not found SHALL fail without creating a file. When the runtime file is missing and a local mirror exists, tesseract SHALL try s3 with a bounded timeout and SHALL fall back to the local mirror when s3 is unreachable or has no object; when both exist, tesseract SHALL keep the copy with the later `saved_snapshot.captured_at` (or, for databases without `saved_snapshot`, the local mirror when an unpushed `.pending` marker exists and s3 otherwise). When `SQLX_ROOT` is set, mirroring and s3 SHALL be skipped. The shared code lives in `internal/appdb`.

#### Scenario: A snapshot is written

- **GIVEN** `s3` from nebula is on `PATH`
- **WHEN** tesseract saves a session snapshot
- **THEN** it MUST write the sqlite file `tesseract.sqlite` under the runtime directory
- **AND** it MUST atomically mirror that file to `~/.tesseract/state/tesseract.sqlite`
- **AND** it MUST put that file to `s3://backups/tesseract.sqlite`
- **AND** it MUST NOT call `sql`

#### Scenario: Cold boot offline restores from the local durable mirror

- **GIVEN** `$XDG_RUNTIME_DIR/tesseract/tesseract.sqlite` is missing after power loss
- **AND** `~/.tesseract/state/tesseract.sqlite` holds a saved snapshot
- **AND** `s3 get` fails because the network is unreachable
- **WHEN** tesseract opens the session database to restore sessions
- **THEN** it MUST restore the runtime database from `~/.tesseract/state/tesseract.sqlite`
- **AND** it MUST NOT fail the restore

#### Scenario: Newer local mirror wins over a stale s3 backup

- **GIVEN** `$XDG_RUNTIME_DIR/tesseract/tesseract.sqlite` is missing after an offline power loss
- **AND** `~/.tesseract/state/tesseract.sqlite` holds a snapshot captured later than `s3://backups/tesseract.sqlite`
- **WHEN** tesseract opens the session database
- **THEN** it MUST restore the runtime database from the local mirror rather than overwriting it with the older s3 copy

## ADDED Requirements

### Requirement: Tesseract checkpoints sessions before sleep and on low battery

`tesseract watch sleep` SHALL watch `org.freedesktop.login1.Manager` `PrepareForSleep` signals and, on `boolean true`, SHALL run a bounded-timeout session snapshot, mirror all existing own runtime databases (`tesseract`, `tesseract-peers`, `tesseract-desktop`, `tesseract-tools`) to `~/.tesseract/state/`, flush disk buffers, and exit 0 so a `systemd-inhibit --what=sleep --mode=delay` wrapper releases the sleep lock promptly. `install.sh` SHALL install `tesseract-sleep-snapshot.service` running `tesseract watch sleep` under `systemd-inhibit --what=sleep --mode=delay`, SHALL install `~/.config/omarchy/hooks/battery-low.d/tesseract-snapshot` to checkpoint sessions and flush `nebula keep` on low battery, SHALL set `tesseract-snapshot.timer` to 5 minutes, and SHALL configure `tesseract-restore.service` with `Restart=on-failure`.

#### Scenario: PrepareForSleep triggers a bounded checkpoint and exits

- **GIVEN** `tesseract watch sleep` is reading `PrepareForSleep` events
- **WHEN** `boolean true` is received
- **THEN** tesseract MUST snapshot live sessions, mirror existing runtime databases locally, and exit 0 without waiting indefinitely on an offline s3 upload

#### Scenario: Installer writes sleep service, low-battery hook, 5-minute timer, and restore retry

- **GIVEN** a clean checkout on `origin/main`
- **WHEN** the operator runs `./install.sh from <binary>`
- **THEN** `~/.config/systemd/user/tesseract-sleep-snapshot.service` MUST run `systemd-inhibit` with `--what=sleep --mode=delay` and `tesseract watch sleep`
- **AND** `~/.config/omarchy/hooks/battery-low.d/tesseract-snapshot` MUST exist and be executable
- **AND** `~/.config/systemd/user/tesseract-snapshot.timer` MUST use `5min`
- **AND** `~/.config/systemd/user/tesseract-restore.service` MUST set `Restart=on-failure`

### Requirement: Snapshot and restore preserve claude and agy panes

`tesseract snapshot sessions` SHALL record live `claude` panes with kind `claude` and their conversation id (from `--resume`/`-r`, `~/.claude/sessions/<pid>.json`, or open project transcript file descriptors), and live `agy` panes with kind `agy` and their conversation id (from open conversation/presence file descriptors or `--conversation`/`--resume`/`-r`). `tesseract restore sessions` SHALL restore `claude` panes with `claude --resume <id>` and `agy` panes with `agy --conversation <id>` in their saved working directory, wrapped in the login-shell fallback. Opening a schema version 3 snapshot database SHALL migrate `pane_snapshot` to version 4 in one transaction while keeping all existing rows, `peer_id`, and harness columns intact.

#### Scenario: Claude and agy panes survive snapshot and restore

- **GIVEN** a live tmux session with a `claude` pane holding session `c1` and an `agy` pane holding conversation `a1`
- **WHEN** tesseract snapshots sessions and later restores them
- **THEN** the `claude` pane SHALL restore with `claude --resume 'c1'` in its saved directory
- **AND** the `agy` pane SHALL restore with `agy --conversation 'a1'` in its saved directory

#### Scenario: Version 3 database upgrades cleanly to version 4

- **GIVEN** a version 3 `tesseract.sqlite` containing panes with `peer_id` and harness columns
- **WHEN** tesseract opens the database
- **THEN** `PRAGMA user_version` SHALL become `4`
- **AND** existing rows, `peer_id`, and harness columns SHALL be preserved
- **AND** `pane_snapshot` SHALL accept `claude` and `agy` kinds
