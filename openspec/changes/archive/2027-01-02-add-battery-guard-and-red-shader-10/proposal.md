# Change: Add critical-battery safe shutdown guard and 10% red shader trigger

## Why
When a laptop battery runs down while unplugged, sudden power loss causes an unclean shutdown before interactive `mf shutdown` can be invoked. Interactive `mf shutdown` also waits up to 10 minutes and refuses to power off when offline or when a `nebula keep` database lags, making it unsuitable for an unattended emergency shutdown at 5% battery. Meanwhile, `power-state.sh` currently activates the low-battery red shader strictly below 10% (`0..9%`) rather than at `10%` (`0..10%`).

## What Changes
- Add `mf watch battery` (`internal/batterywatch`) and `reboot.EmergencyShutdown` (`internal/reboot`) to monitor `/sys/class/power_supply` and perform a bounded, best-effort safe shutdown whenever a battery is present, capacity is `<= 5%`, and the laptop is not charging.
- Install and enable `mf-battery-guard.service` via `install.sh` so critical-battery protection runs continuously under systemd even if Quickshell/Hyprland is not running.
- Change `desktop/quickshell/omarchy-bar/power-state.sh` so the low-battery red screen shader activates at `<= 10%` (`0..10%`) and restores once battery capacity rises above `10%` (`>= 11%`).

## Impact
- Affected specs: `tesseract`, `desktop`.
- Affected code: `internal/batterywatch/`, `internal/reboot/`, `internal/cli/`, `desktop/quickshell/omarchy-bar/power-state.sh`, `install.sh`, `install_test.go`, `screensaver_test.go`.
