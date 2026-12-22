# Survive unclean poweroff and low-power shutdowns

## Problem

When the laptop loses power owing to low battery (or any power loss where the operator does not invoke `tesseract reboot` or `tesseract shutdown`), tesseract fails to restore sessions cleanly on the next startup:

1. `tesseract-snapshot.timer` runs only every 15 minutes, and nothing saves session state on low battery or before suspend/hibernate (`upowerd` critical-battery `suspend-then-hibernate`).
2. `tesseract.sqlite` and `tesseract-peers.sqlite` live only in `$XDG_RUNTIME_DIR` (tmpfs, wiped on power loss) and `s3://backups/`. If the laptop dies while offline or boots before Wi-Fi connects, S3 is stale or unreachable, and `tesseract-restore.service` has no local fallback and no retry.
3. `tesseract snapshot` / `restore` only saves and restores `codex`, `grok`, `c3po`, and `r2d2` panes; `claude` and `agy` panes are saved as `shell` and come back as bare shells even though `tesseract restart sessions` already supports all four agents.

## Outcome

Tesseract handles low-power and unclean poweroffs automatically without requiring `tesseract reboot` or `tesseract shutdown`:

- Every `appdb` database write mirrors atomically and fsynced to `~/.tesseract/state/<name>.sqlite` alongside `$XDG_RUNTIME_DIR` and S3, and boot restore works offline by comparing the local mirror against S3 and picking the fresher copy.
- Tesseract proactively checkpoints sessions on `PrepareForSleep` (via a `systemd-inhibit --mode=delay` watcher), on Omarchy's `battery-low` hook, and every 5 minutes on `tesseract-snapshot.timer`.
- `tesseract-restore.service` retries on transient failure.
- `tesseract snapshot` and `tesseract restore` save and resume `claude` and `agy` panes alongside `codex`, `grok`, `c3po`, and `r2d2`.

## Scope

- `internal/appdb`: atomic local durable mirror under `~/.tesseract/state/`, `.pending` marker for unpushed writes, bounded-timeout S3 fetch when a mirror exists, and freshness comparison on `Prepare`.
- `internal/tmux`, `internal/snapshot`, `internal/peer`: shared `claude`/`agy` resume detection in `internal/tmux`, schema v3→v4 migration for `pane_snapshot`, and `claude`/`agy` restore commands.
- `internal/sleepwatch` (or `internal/reboot`/`internal/cli`): `tesseract watch sleep` command for pre-sleep snapshot + local mirror + bounded S3 upload.
- `install.sh`: 5-minute snapshot timer, `tesseract-restore.service` retry policy, `tesseract-sleep-snapshot.service`, and Omarchy `battery-low` hook (`~/.config/omarchy/hooks/battery-low.d/tesseract-snapshot`).
- `README.md`: document the local durable mirror, pre-sleep/low-battery saves, and `claude`/`agy` restore.

## Non-goals

- Do not replace `$XDG_RUNTIME_DIR` or `s3://backups/` as the runtime and remote locations.
- Do not change `tesseract reboot` or `tesseract shutdown` strict verification semantics.
- Do not add third-party Go dependencies (keep pure stdlib + existing CLI tools per `architecture_test.go`).

## Affected capabilities

- `tesseract`
