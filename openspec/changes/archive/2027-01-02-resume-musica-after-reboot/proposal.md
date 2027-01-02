## Why

`mf reboot` and `mf shutdown` save tmux sessions and tiled Hyprland workspaces, but `mf r3x serve` (Musica) keeps its reload resume note in `$XDG_RUNTIME_DIR/musica/resume` (volatile tmpfs) and nothing snapshots or relaunches it across a reboot. Any music playing before `mf reboot` stops permanently after the machine comes back up.

## What Changes

- Add durable reboot snapshot/restore support in `internal/bots/r3x/session` (`~/.mf/state/musica-resume.json`, overrideable via `MF_MUSICA_RESUME_FILE` or `MF_ROOT`) capturing the live `mf r3x serve` track path, exact elapsed offset, paused state, and menu flag.
- Expose `mf r3x snapshot [--pending]` and `mf r3x restore [--pending]` in `internal/bots/r3x/cli`.
- Wait briefly for PipeWire/PulseAudio default sink readiness during restore, seed the runtime `resume` note, and start `mf r3x serve` detached from the oneshot cgroup (preferring `systemd-run --user --quiet --collect`) so it survives unit exit and resumes playback at the exact offset.
- Wire `mf reboot` and `mf shutdown` (`internal/reboot`) to snapshot live Musica state with `pending_restore: true` (clearing stale pending state when idle/stopped) before power actions.
- Install and enable `mf-musica-restore.service` in `install.sh`, ordered after `graphical-session.target pipewire.service pipewire-pulse.service wireplumber.service`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `musica`: Durable reboot playback snapshot (`mf r3x snapshot [--pending]`) and one-shot post-reboot resume (`mf r3x restore [--pending]`).
- `tesseract`: `mf reboot` and `mf shutdown` persist active Musica playback state before rebooting and `install.sh` enables `mf-musica-restore.service`.

## Impact

- `internal/bots/r3x/session/` (new `reboot.go`, `reboot_test.go`, `parseClock` HH:MM:SS support in `reload.go`)
- `internal/bots/r3x/cli/` (`run.go`, `help.go`)
- `internal/reboot/` (`reboot.go`, `reboot_test.go`)
- `architecture_test.go` (`internal/reboot` allowed to import `internal/bots/r3x/session`)
- `install.sh`, `install_test.go`
