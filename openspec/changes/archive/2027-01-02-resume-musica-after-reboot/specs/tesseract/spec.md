## ADDED Requirements

### Requirement: Reboot persists active Musica playback for post-login resume

`mf reboot` and `mf shutdown` SHALL snapshot any active Musica playback state with `pending_restore: true` (and clear stale pending state when idle) before flushing `nebula keep` and invoking `systemctl`. If saving the Musica snapshot fails, the power action MUST be refused. `install.sh` SHALL install and enable `mf-musica-restore.service` ordered after `graphical-session.target`, `pipewire.service`, `pipewire-pulse.service`, and `wireplumber.service` to run `mf r3x restore --pending` on graphical login.

#### Scenario: Reboot saves active Musica track before power action

- **GIVEN** Musica is playing a track when `mf reboot` runs
- **WHEN** `mf reboot` executes its save sequence
- **THEN** it MUST persist the Musica resume snapshot with `pending_restore: true` before invoking `systemctl reboot`
- **AND** if persisting the snapshot fails it MUST refuse to reboot
