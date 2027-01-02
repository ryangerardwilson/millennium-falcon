## ADDED Requirements

### Requirement: Reboot and shutdown preserve and restore tiled workspace applications
When running inside a live Hyprland session (`HYPRLAND_INSTANCE_SIGNATURE` set), `mf reboot` and `mf shutdown` MUST snapshot the tiled Hyprland workspace layout with `pending_restore: true` before invoking `systemctl reboot` or `systemctl poweroff`, and MUST refuse the power action if that snapshot fails. When running headless without Hyprland, `mf reboot` and `mf shutdown` MUST proceed without failing on workspace capture.

`install.sh` MUST install and enable `mf-space-restore.service` ordered after `graphical-session.target` and `mf-restore.service` (gated by `ConditionEnvironment=HYPRLAND_INSTANCE_SIGNATURE`) to execute `mf space restore --pending` on login so tmux sessions are restored before tiled workspace applications reattach and tile into place.

#### Scenario: Reboot refuses power action if live Hyprland layout snapshot fails
- **GIVEN** `HYPRLAND_INSTANCE_SIGNATURE` is set and Hyprland layout snapshotting returns an error
- **WHEN** the user runs `mf reboot`
- **THEN** `mf reboot` MUST report the error, exit non-zero, and MUST NOT run `systemctl reboot`

#### Scenario: Post-reboot login restores tmux sessions before replaying tiled apps
- **GIVEN** `mf reboot` saved both tmux sessions and `~/.mf/state/workspace-layout.json` with `pending_restore: true`
- **WHEN** the graphical Hyprland session starts on next login
- **THEN** `mf-restore.service` MUST restore tmux sessions first and `mf-space-restore.service` MUST then run `mf space restore --pending` to restore every workspace's tiled applications in their exact positions
