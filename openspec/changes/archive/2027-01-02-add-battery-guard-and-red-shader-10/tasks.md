## 1. Emergency Shutdown & Battery Guard
- [x] 1.1 Add `reboot.EmergencyShutdown` in `internal/reboot/` with bounded snapshot, local mirror, best-effort `nebula keep` sweep/flush, `sync`, pre-poweroff charger re-check, notifications, and `systemctl poweroff`
- [x] 1.2 Add `internal/batterywatch/` to read `/sys/class/power_supply`, detect `<= 5%` not-charging state, and invoke `EmergencyShutdown` with single-flight protection
- [x] 1.3 Wire `mf watch battery` in `internal/cli/cli.go` and document it in `internal/cli/help.go`
- [x] 1.4 Add unit tests in `internal/reboot/` and `internal/batterywatch/`

## 2. Red Shader Threshold & Installer
- [x] 2.1 Update `desktop/quickshell/omarchy-bar/power-state.sh` to activate red shader at `battery <= 10` and restore at `> 10`
- [x] 2.2 Install and enable `mf-battery-guard.service` in `install.sh`
- [x] 2.3 Update `screensaver_test.go` and `install_test.go`

## 3. Verification
- [x] 3.1 Run `GOWORK=off go test ./...` and verify all tests pass
- [x] 3.2 Bump version, push to `origin/main`, run `./install.sh from "$PWD"`, and verify `mf-battery-guard.service` is active
