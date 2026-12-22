# Tasks: survive-unclean-poweroff

## 1. Local durable mirror in `internal/appdb`
- [ ] 1.1 Add `MirrorFile`, `MirrorObject`, `MirrorExisting`, bounded S3 timeout support (`TESSERACT_S3_TIMEOUT`), `.pending` tracking, and `PrepareWithFreshness` to `internal/appdb/appdb.go`
- [ ] 1.2 Wire `internal/snapshot/store.go` to pass a `saved_snapshot.captured_at` freshness comparator to `appdb.PrepareWithFreshness` and mirror runtime DBs on snapshot
- [ ] 1.3 Add unit tests in `internal/appdb/appdb_test.go` covering offline fallback to mirror, newer local mirror vs stale S3, newer S3 vs older local mirror, `.pending` marker behavior, and failed-put durability

## 2. Save and restore `claude` and `agy` panes
- [ ] 2.1 Move `claude` and `agy` resume-ID detection into `internal/tmux` so `PaneAgentResume` detects `codex`, `grok`, `claude`, `agy`, `c3po`, and `r2d2`
- [ ] 2.2 Upgrade `pane_snapshot` schema from version 3 to 4 in `internal/snapshot/schema.go` allowing `'claude'` and `'agy'` while preserving `peer_id` and harness columns
- [ ] 2.3 Update `internal/snapshot/snapshot.go` and `internal/peer/restart.go` to save/restore `claude` and `agy` panes via `PaneAgentResume`
- [ ] 2.4 Add unit tests in `internal/snapshot/schema_test.go`, `internal/snapshot/migrate_test.go`, and `internal/snapshot/snapshot_test.go` for v3→v4 migration and `claude`/`agy` capture and restore

## 3. Pre-sleep watcher and low-power checkpointing
- [ ] 3.1 Add `internal/sleepwatch` (and update `architecture_test.go`) to watch `PrepareForSleep` events and run bounded-timeout snapshot + mirror + sync before sleep
- [ ] 3.2 Wire `tesseract watch sleep` in `internal/cli/cli.go` and add unit tests for sleep signal handling and bounded checkpointing

## 4. Installer units, hooks, and documentation
- [ ] 4.1 Update `install.sh` to set `tesseract-snapshot.timer` to 5min, add retry settings to `tesseract-restore.service`, install `tesseract-sleep-snapshot.service`, and install `~/.config/omarchy/hooks/battery-low.d/tesseract-snapshot`
- [ ] 4.2 Add installer tests in `install_test.go` verifying the new service, timer interval, restore retry, and battery-low hook
- [ ] 4.3 Update `README.md` to document local durable mirror, pre-sleep/low-battery saves, and `claude`/`agy` snapshot/restore

## 5. Verification and archive
- [ ] 5.1 Run `npm exec -- openspec validate survive-unclean-poweroff --strict --no-interactive`
- [ ] 5.2 Run `GOWORK=off go test ./...` and confirm all tests pass
- [ ] 5.3 Archive the OpenSpec change with `c3po ast exec -- npm exec -- openspec archive survive-unclean-poweroff -y` and verify canonical specs
