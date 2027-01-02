## ADDED Requirements

### Requirement: mf watch battery safely shuts down at or below 5% battery when not charging

`mf watch battery` SHALL monitor `/sys/class/power_supply` (or `POWER_SUPPLY_DIR` when overridden) and, whenever a battery is present with capacity `<= 5` (`0..5`) and the laptop is not charging (no `Mains` supply with `online == 1` and battery status neither `Charging` nor `Full`), SHALL run a bounded emergency shutdown sequence:
- Notify the operator with critical urgency that battery is critical and shutdown is starting.
- Run a bounded-timeout tmux session snapshot and mirror all existing own runtime databases (`tesseract`, `tesseract-peers`, `tesseract-desktop`, `tesseract-tools`) locally to `~/.mf/state/`.
- Best-effort run `nebula keep sweep` and `nebula keep flush --timeout 15s`, logging failures without blocking poweroff.
- Run `sync`.
- Re-check power state immediately before powering off; if the laptop is now charging, cancel poweroff, notify the operator, and re-arm.
- Otherwise run `systemctl poweroff`.

Desktop hosts without a readable `BAT*` power supply SHALL be a no-op. `install.sh` SHALL install and enable `~/.config/systemd/user/mf-battery-guard.service` running `mf watch battery` under `default.target`.

#### Scenario: Battery at or below 5% while discharging triggers bounded safe shutdown

- **GIVEN** a laptop with `BAT0/capacity = 5`, `BAT0/status = Discharging`, and `AC/online = 0`
- **WHEN** `mf watch battery` evaluates power state
- **THEN** it MUST notify, snapshot sessions and mirror runtime databases, attempt bounded `nebula keep sweep` and `nebula keep flush`, run `sync`, re-check charging state, and run `systemctl poweroff` even if `nebula` is offline

#### Scenario: Charging at or below 5% does not shut down

- **GIVEN** a laptop with `BAT0/capacity = 4` and `AC/online = 1` (or `BAT0/status = Charging`)
- **WHEN** `mf watch battery` evaluates power state
- **THEN** it MUST NOT snapshot or run `systemctl poweroff`

#### Scenario: Plugging in charger during save cancels poweroff

- **GIVEN** a laptop starts emergency shutdown at `BAT0/capacity = 5` while discharging
- **AND** `AC/online` becomes `1` before the final pre-poweroff check
- **WHEN** the save phase completes
- **THEN** it MUST cancel `systemctl poweroff`, notify the operator, and remain running

#### Scenario: Installer installs and enables mf-battery-guard.service

- **GIVEN** a clean checkout on `origin/main`
- **WHEN** the operator runs `./install.sh from <binary>`
- **THEN** `~/.config/systemd/user/mf-battery-guard.service` MUST run `mf watch battery` under `default.target`
- **AND** `install.sh` MUST enable and restart `mf-battery-guard.service`
