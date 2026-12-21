# Add System Vitals Widget to Super+T Launcher

## Why

The top bar renders CPU, memory, disk, and battery as minimal Dot Sand pixel grids with no numeric values. Inside the Super+T launcher's tmux view, there is open space directly above the Slack notifications panel where the operator wants an aesthetic, theme-matched telemetry widget showing exact numbers and percentages for CPU, memory, disk, and battery.

## What Changes

- Add `desktop/quickshell/omarchy-launcher/system-vitals.py` to collect exact readings and percentages for CPU, memory, root disk, and battery without external dependencies.
- Add `desktop/quickshell/omarchy-launcher/SystemVitals.qml` matching the monochrome glass panel chrome, typography, and corner-bracket language of `SlackNotifications.qml` and `ClickUpMatters.qml`.
- Anchor `SystemVitals` directly above `SlackNotifications` in `desktop/quickshell/omarchy-launcher/shell.qml`, polling while the Super+T tmux view is active.

## Non-goals

- Changing `desktop/omarchy/bar/modules/tesseract.meters.qml` or `desktop/quickshell/omarchy-bar/status.sh`.
- Adding background daemons, history graphs, or interactive controls.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `desktop`: the Super+T launcher shows a system vitals panel above the Slack widget with exact numbers and percentages for CPU, memory, disk, and battery.

## Impact

- `desktop/quickshell/omarchy-launcher/system-vitals.py`
- `desktop/quickshell/omarchy-launcher/SystemVitals.qml`
- `desktop/quickshell/omarchy-launcher/shell.qml`
