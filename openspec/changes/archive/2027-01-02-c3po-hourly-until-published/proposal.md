# Change: Run C-3PO release notes hourly until one post is published for the day

## Why
Currently `mf-c3po-releases.timer` fires only once per day at `05:00:00`. If the machine is offline, 1Password/network is not yet ready on boot, or no qualifying commits exist yet at 05:00, the day produces no article and never retries until the next morning. Running hourly until at least one post is published for the day makes daily publishing resilient to transient failures and late-day commits without ever double-publishing.

## What Changes
- Change the default `C3POReleaseNotesConfig.Schedule` from `"*-*-* 05:00:00"` to `"*-*-* *:00:00"` (hourly).
- Add a daily-published gate to `mf c3po release run` and `release.Pipeline.Run`:
  - Check local `~/.mf/state/c3po/runs/<YYYY-MM-DD>/published.json` first (before resolving secrets, harvesting GitHub, or running the AI worker) so subsequent hourly runs after publication exit 0 immediately as a no-op.
  - When the local marker is absent, check the site API (`ListReleases()`) for any `status == "published"` release matching `date_key`; if found, backfill `published.json` and skip.
  - Write `published.json` only after `PublishRelease` succeeds with `status == "published"` (never on `--dry-run`, `--draft`, `skip`, or error).
  - Add `--force` to `mf c3po release run` to allow an intentional extra publication on the same day.

## Impact
- Affected specs: `bots`.
- Affected code: `internal/core/config/types.go`, `internal/core/config/config_test.go`, `internal/bots/c3po/run.go`, `internal/bots/c3po/release/pipeline.go`, `internal/bots/c3po/release/timer.go`, `internal/bots/c3po/release/release_test.go`.
