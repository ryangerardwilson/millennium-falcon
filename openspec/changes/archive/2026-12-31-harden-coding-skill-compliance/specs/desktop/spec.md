## ADDED Requirements

### Requirement: Quickshell animation frame-time budget
Animated Quickshell surfaces under `desktop/quickshell/` MUST target 60 FPS (`<= 16.6 ms` frame time) while on AC power and halt continuous animations when on battery or when `mf powersaver on` is active.

#### Scenario: Animated underlay and screensaver on AC power
- **WHEN** AC power is connected and powersaver is off
- **THEN** `MatrixRain` and `TesseractField` animate smoothly within the 60 FPS (`16.6 ms`) frame budget.

#### Scenario: Reduced motion and battery gating
- **WHEN** AC power is disconnected or `mf powersaver on` is enabled
- **THEN** continuous background and screensaver animations pause immediately to save battery.
