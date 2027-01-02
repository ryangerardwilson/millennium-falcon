# Design: Critical-Battery Guard and 10% Red Shader Trigger

## Architecture
- **Dedicated Go watcher (`internal/batterywatch`)**: Runs as `mf watch battery` under `mf-battery-guard.service` (`WantedBy=default.target`, polling every 5 seconds). Reading `/sys/class/power_supply` directly in Go avoids coupling power safety to Quickshell/Hyprland availability and keeps `omarchy-bar/power-state.sh` fast and non-blocking.
- **Power-state detection**: Reads `BAT*/capacity`, `BAT*/status`, and `*/type == Mains` (`online`). A host with no readable `BAT*` is treated as a desktop (never triggers). A laptop is considered charging if any `Mains` supply has `online == 1` or `BAT*/status` is `Charging` or `Full`. Shutdown triggers when `hasBattery && !charging && capacity <= 5`.
- **Bounded safe shutdown (`reboot.EmergencyShutdown`)**:
  1. Emits a critical toast via `mf r2d2 notify -u critical heading "Critical Battery" body "Battery at <N>% — saving state and shutting down"`.
  2. Runs a bounded tmux session snapshot (`TESSERACT_S3_TIMEOUT=5s`) and mirrors all existing own runtime databases (`tesseract`, `tesseract-peers`, `tesseract-desktop`, `tesseract-tools`) locally to `~/.mf/state/`.
  3. Runs `nebula keep sweep` and `nebula keep flush --timeout 15s` best-effort (logs errors to stderr without blocking poweroff).
  4. Runs `sync`.
  5. Re-checks `/sys/class/power_supply` right before powering off. If AC was connected or the battery began charging during the save window, cancels poweroff and emits a toast `"Shutdown cancelled — charger connected"`.
  6. Runs `systemctl poweroff`.
- **Single-flight / re-arm**: While an emergency shutdown is in flight or has already fired for the current low-battery episode, duplicate triggers are suppressed; the guard re-arms if power is restored (`charging || capacity > 5`).
- **Red shader threshold**: `desktop/quickshell/omarchy-bar/power-state.sh` changes `battery < 10` to `battery <= 10` so the red shader activates at `0..10%` and restores at `>= 11%`.
