## 1. Durable Musica Reboot Snapshot & Restore

- [x] 1.1 Add `internal/bots/r3x/session/reboot.go` (`RebootSnapshot`, `RebootResumePath`, `SnapshotLive`, `SnapshotToFile`, `LoadRebootSnapshot`, `ClearPendingReboot`, `RestoreFromFile`, PipeWire readiness wait, `systemd-run` detached serve launcher) and support `HH:MM:SS` in `parseClock`
- [x] 1.2 Add unit tests in `internal/bots/r3x/session/reboot_test.go`

## 2. CLI, Reboot & Systemd Wiring

- [x] 2.1 Wire `mf r3x snapshot [--pending]` and `mf r3x restore [--pending]` in `internal/bots/r3x/cli/run.go` and `help.go`
- [x] 2.2 Wire `SaveMusic` into `internal/reboot/reboot.go`, `internal/reboot/reboot_test.go`, and `architecture_test.go`
- [x] 2.3 Install and enable `mf-musica-restore.service` in `install.sh` and verify in `install_test.go`

## 3. Verification

- [x] 3.1 Run tests, `go vet`, `mf r2d2 ast gap`, live read-only `mf r3x snapshot` smoke test, archive OpenSpec, bump version, commit, push, and install
