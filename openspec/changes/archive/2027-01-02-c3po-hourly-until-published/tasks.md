## 1. Hourly Schedule & Daily Publish Gate
- [x] 1.1 Update default `C3POReleaseNotesConfig.Schedule` to `"*-*-* *:00:00"` in `internal/core/config/types.go` and update `internal/core/config/config_test.go`
- [x] 1.2 Add `PublishedMarker` helpers and `PublishedForDate(dateKey)` check in `internal/bots/c3po/release/pipeline.go` and `sitePublisher` in `internal/bots/c3po/run.go`
- [x] 1.3 Add fast local pre-check (before `nebula crypt`) and `--force` flag in `internal/bots/c3po/run.go`
- [x] 1.4 Update `internal/bots/c3po/release/timer.go` unit description and tests in `internal/bots/c3po/release/release_test.go`

## 2. Verification & Deployment
- [x] 2.1 Run `GOWORK=off go test ./...` and verify all tests pass
- [x] 2.2 Archive OpenSpec change, bump version, push to `origin/main`, and run `./install.sh from "$PWD"`
- [x] 2.3 Update `~/.mf/config/bots/c3po/config.yaml` schedule to `"*-*-* *:00:00"`, reinstall timer, back up config, and verify `mf-c3po-releases.timer`
