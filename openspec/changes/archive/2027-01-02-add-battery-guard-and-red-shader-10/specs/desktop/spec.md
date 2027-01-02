## REMOVED Requirements

### Requirement: Low battery below 10% activates the red screen shader throughout
**Reason**: Replaced by inclusive <= 10% threshold (0..10%, restoring at >= 11%).
**Migration**: Update power-state.sh and screensaver_test.go from `< 10` to `<= 10`.

## ADDED Requirements

### Requirement: Low battery at or below 10% activates the red screen shader throughout
`desktop/quickshell/omarchy-bar/power-state.sh` (invoked periodically by `omarchy-bar/status.sh` and `musica-underlay/shell.qml`) SHALL monitor battery capacity:
- Whenever a battery is present and its capacity is at or below `10` (`0..10`), `power-state.sh` SHALL activate the `red` shader via `~/.config/hypr/apply-screen-shader.sh apply red`, record the prior shader in `~/.local/state/hypr/low-battery-red-shader`, and keep `red` applied.
- While `~/.local/state/hypr/low-battery-red-shader` exists, `desktop/quickshell/omarchy-launcher/launch-or-focus.sh` MUST NOT clear `decoration:screen_shader` on workspace switches.
- Once battery capacity returns above `10` (`>= 11`), `power-state.sh` SHALL remove `~/.local/state/hypr/low-battery-red-shader` and restore the saved prior shader if `red` is still active.

#### Scenario: Battery at or below 10% activates red shader and restores once > 10%
- **GIVEN** a fake `POWER_SUPPLY_DIR` with `BAT0/capacity = 10` and a shader helper recording calls
- **WHEN** `power-state.sh` runs
- **THEN** it MUST invoke `<shader-helper> apply red` and create `low-battery-red-shader`
- **AND** when `BAT0/capacity` rises to `11` and `power-state.sh` runs again, it MUST remove `low-battery-red-shader` and restore the previous shader
