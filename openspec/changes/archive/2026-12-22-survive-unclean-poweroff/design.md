# Design: survive-unclean-poweroff

## Local durable mirror (`internal/appdb`)

- Runtime databases stay at `$XDG_RUNTIME_DIR/<name>/<name>.sqlite` (unchanged) and continue uploading to `s3://backups/<name>.sqlite`.
- Every `PublishObject` (and explicit `MirrorObject`) first atomically mirrors the sqlite file to `~/.tesseract/state/<name>.sqlite` (`CreateTemp` in target dir → copy → `Sync` → `Chmod(0600)` → `Close` → `Rename` → directory `Sync`), and writes a `~/.tesseract/state/<name>.sqlite.pending` marker before attempting `s3 put`. When `s3 put` succeeds, the `.pending` marker is removed.
- When `SQLX_ROOT` is set, mirroring is skipped so isolated test roots never touch `$HOME/.tesseract/state/`.
- On `Prepare` / `PrepareWithFreshness` when the runtime file is missing:
  - If no local mirror exists, behavior is unchanged: fetch from S3 (60s timeout); `ErrNotFound` creates a fresh file; any other S3 error fails without creating a file.
  - If a local mirror exists: attempt `s3 get` into a temporary file with a short bounded timeout (`5s` default, configurable via `TESSERACT_S3_TIMEOUT`).
    - If `s3 get` fails or returns `ErrNotFound`, copy the local mirror into the runtime path and succeed (offline recovery).
    - If `s3 get` succeeds, compare freshness: if a caller-supplied `preferLocal(localPath, remotePath)` comparator is provided (`internal/snapshot` compares `saved_snapshot.captured_at`), use it; otherwise prefer local when `.pending` exists and prefer remote otherwise. When remote wins, refresh the local mirror and clear `.pending`.
- `MirrorExisting(names...)` mirrors any existing runtime DBs to `~/.tesseract/state/` without failing on missing DBs.

## Proactive saves before power loss

- **Pre-sleep (`tesseract watch sleep` + `tesseract-sleep-snapshot.service`)**:
  - `tesseract-sleep-snapshot.service` runs under `systemd-inhibit --what=sleep --mode=delay --who=tesseract --why="Save tmux sessions before sleep" %h/.local/bin/tesseract watch sleep`, with `Restart=always`, `RestartSec=3`, `StartLimitIntervalSec=0`, `PartOf=graphical-session.target`.
  - `tesseract watch sleep` spawns `dbus-monitor --system "type='signal',sender='org.freedesktop.login1',interface='org.freedesktop.login1.Manager',member='PrepareForSleep'"`.
  - On `boolean true`, it runs a bounded power-event checkpoint: snapshot live tmux sessions (if non-empty), mirror all existing own runtime DBs (`tesseract`, `tesseract-peers`, `tesseract-desktop`, `tesseract-tools`) to `~/.tesseract/state/`, attempt S3 upload with a short timeout (`4s`) so it never overruns logind's 15s inhibit delay budget, run `sync`, and exit `0` so `systemd-inhibit` immediately releases the delay lock.
  - The core reader loop is pure Go taking an `io.Reader` and callback so unit tests verify it deterministically without D-Bus.
- **Low battery (`~/.config/omarchy/hooks/battery-low.d/tesseract-snapshot`)**:
  - Installed by `install.sh` with mode `0755`.
  - Runs `TESSERACT_S3_TIMEOUT=5s tesseract snapshot sessions` and best-effort `nebula keep sweep` + `nebula keep flush --timeout 20s` + `sync`, always exiting `0` so it never disrupts low-battery notifications.
- **Periodic timer (`tesseract-snapshot.timer`)**:
  - Interval tightened from `15min` to `5min` so even an instantaneous hard power cut loses at most 5 minutes of session changes.
- **Boot restore (`tesseract-restore.service`)**:
  - Adds `Restart=on-failure`, `RestartSec=5s`, `StartLimitBurst=5` so a cold boot without a local mirror and slow Wi-Fi retries automatically.

## Saving and restoring `claude` and `agy` panes

- Move `agy` and `claude` conversation-ID detection (`agyResumeID`, `claudeResumeID`, `/proc/<pid>/fd` inspection, `~/.claude/sessions/<pid>.json`, CLI flags) into `internal/tmux` so `PaneAgentResume` is the single source of truth for all six kinds (`codex`, `grok`, `claude`, `agy`, `c3po`, `r2d2`).
- `internal/peer/restart.go` reuses `PaneAgentResume` instead of maintaining a separate detection path.
- `internal/snapshot/schema.go`: bump `schemaVersion` from `3` to `4` and rebuild `pane_snapshot` in one transaction to widen `CHECK (kind in ('shell', 'codex', 'grok', 'claude', 'agy', 'c3po', 'r2d2'))`, preserving all columns including `peer_id` and harness metadata.
- `internal/snapshot/snapshot.go`: save `claude` and `agy` kinds in `paneSnapshotForResume` and emit `claude --resume <id>` and `agy --conversation <id>` (wrapped in `commandWithShellFallback`) in `restoreCommand`.

## Failure behavior and trade-offs

- A failed S3 upload during `snapshot sessions`, `watch sleep`, or `battery-low` never prevents the atomic local mirror write; the `.pending` marker ensures the newer local copy is kept on the next offline or online boot until S3 catches up.
- Bounded S3 timeouts during pre-sleep (`4s`) and mirror-backed boot restore (`5s`) prevent stalling suspend past logind's delay budget or stalling desktop startup when offline.
- `architecture_test.go` keeps all dependency boundaries clean (`internal/tmux` has zero module imports; `internal/appdb` has zero module imports; `internal/sleepwatch` imports only stdlib).
