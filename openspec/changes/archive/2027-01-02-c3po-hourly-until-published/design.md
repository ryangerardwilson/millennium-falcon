# Design: Hourly C-3PO Release Notes Until Published

## Schedule
- `C3POReleaseNotesConfig.Effective()` defaults `Schedule` to `"*-*-* *:00:00"`.
- `mf c3po release timer install` writes `OnCalendar=<schedule>` with `Persistent=true` into `~/.config/systemd/user/mf-c3po-releases.timer`.

## Daily Publish Gate
- Marker path: `~/.mf/state/c3po/runs/<dateKey>/published.json`, storing `{"date_key","slug","title","status","published_at"}`.
- **Fast local pre-check in `runReleasePipeline` (`internal/bots/c3po/run.go`)**:
  - Computes `dateKey` (`--date` or `time.Now().Format("2006-01-02")`).
  - When `!dryRun && !force`, checks `release.ReadPublishedMarker(layout, dateKey)`.
  - If present, prints the standard summary with `decision: skip` and `reason: already published for <dateKey> (<slug>)` and exits 0 without touching `nebula crypt`, GitHub, or `agy`.
- **Authoritative check in `Pipeline.Run` (`internal/bots/c3po/release/pipeline.go`)**:
  - When `!opts.DryRun && !opts.Force`, checks local marker first, then calls `p.Publisher.PublishedForDate(dateKey)` (implemented by `sitePublisher` via `client.ListReleases()` filtering `r.Status == "published" && r.DateKey == dateKey`).
  - If a remote published post already exists for `dateKey`, writes `published.json` locally and returns `Decision: "skip"` before harvesting or calling the worker.
- **Marker persistence**:
  - Only after `PublishRelease` returns `pub.Status == "published"` does `Pipeline.Run` write `published.json`.
  - Earlier `skip` runs (0 commits or selector skip), `--draft` runs, `--dry-run` runs, and failed runs (network/1Password/worker errors) never write `published.json`, so the next hourly tick retries automatically.
