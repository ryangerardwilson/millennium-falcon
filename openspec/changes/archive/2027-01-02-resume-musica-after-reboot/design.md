## Context

`mf r3x serve` already implements seamless track/offset/paused resume via `$XDG_RUNTIME_DIR/musica/resume` (`TakeResume()` -> `armResume()` -> `Init()` -> `startResume()`) and already exposes live state via `$XDG_RUNTIME_DIR/musica/control.sock` (`snapshotSession()`). However, `$XDG_RUNTIME_DIR` is wiped across reboots, `mf reboot` does not persist playback state, and no user service relaunches `mf r3x serve` on login.

## Goals / Non-Goals

**Goals:**
- Capture live Musica playback state (track path, elapsed offset, paused state, menu state) to durable `~/.mf/state/musica-resume.json` with a one-shot `pending_restore` flag.
- Clear any stale `pending_restore` when no music is loaded at snapshot/reboot time so silent reboots stay silent.
- On login, wait for PipeWire/PulseAudio audio sink readiness, atomically clear `pending_restore` before launching, write the runtime `resume` note, and start `mf r3x serve` detached from the oneshot cgroup so systemd does not kill it when the restore unit exits.

**Non-Goals:**
- Backing up transient playback offset to S3.
- Force-starting music when Musica was not running or had no track loaded before reboot.

## Decisions

1. **Ownership in `internal/bots/r3x/session`**: `session` already owns `Resume`, `WriteResume`, `snapshotSession()`, and `startServe()`, and imports only Go stdlib. Keeping durable reboot persistence there avoids duplicating socket/proc logic.
2. **Detached launch from oneshot unit**: `mf-musica-restore.service` is `Type=oneshot`, whose default `KillMode=control-group` would terminate child processes upon exit. Launching `mf r3x serve` via `systemd-run --user --quiet --collect -- <bin> r3x serve` (falling back to `setsid`) places the daemon in its own transient user scope/service.
3. **Audio sink readiness**: `mf-musica-restore.service` declares `After=graphical-session.target pipewire.service pipewire-pulse.service wireplumber.service` and `RestoreFromFile` polls `pactl get-default-sink` briefly (up to 10s, skipping if `pactl` is absent) so `ffplay` opens the active hardware audio sink instead of failing during early login.
