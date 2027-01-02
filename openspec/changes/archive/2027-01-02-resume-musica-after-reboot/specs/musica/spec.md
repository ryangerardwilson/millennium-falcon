## ADDED Requirements

### Requirement: Musica playback snapshots and resumes across reboots

`mf r3x snapshot [--pending]` SHALL inspect the running Musica session via its control socket and persist the active track path, elapsed offset, paused state, and menu state atomically to `~/.mf/state/musica-resume.json` (overrideable with `MF_MUSICA_RESUME_FILE` or `MF_ROOT`). When no track is loaded and `--pending` is set, it SHALL clear any stale `pending_restore` flag so silent reboots remain silent. `mf r3x restore [--pending]` SHALL skip when `--pending` is set and no pending snapshot exists or when the recorded track file is missing; otherwise it SHALL atomically clear `pending_restore` before launching, wait briefly for PipeWire/PulseAudio sink readiness, seed the runtime `resume` note, and start `mf r3x serve` detached from the caller's cgroup so playback resumes at the recorded track and offset.

#### Scenario: Snapshot captures a playing track and restores once after reboot

- **GIVEN** `mf r3x serve` is playing a track at offset `05:12`
- **WHEN** `mf r3x snapshot --pending` runs before reboot and `mf r3x restore --pending` runs after login
- **THEN** `~/.mf/state/musica-resume.json` MUST record the track path, offset `5m12s`, `paused: false`, and `pending_restore: true`
- **AND** the first `mf r3x restore --pending` MUST clear `pending_restore`, write the runtime `resume` note, and launch `mf r3x serve` detached
- **AND** a second `mf r3x restore --pending` MUST skip without launching another player

#### Scenario: Rebooting with no music playing clears stale pending state

- **GIVEN** an earlier `~/.mf/state/musica-resume.json` has `pending_restore: true`
- **AND** no Musica session has a loaded track
- **WHEN** `mf r3x snapshot --pending` runs
- **THEN** `pending_restore` MUST be cleared to `false`
- **AND** a subsequent `mf r3x restore --pending` MUST skip
