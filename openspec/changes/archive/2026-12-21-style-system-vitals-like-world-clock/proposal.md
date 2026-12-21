# Proposal: style-system-vitals-like-world-clock

## Why

In the Super+T launcher's `tmux` view, `WorldClock` floats cleanly above `ClickUpMatters` on the left with borderless typographic columns separated by 1px hairlines, while `SystemVitals` above `SlackNotifications` on the right uses a heavy bordered dark-glass box with corner brackets and progress bars. Restyling `SystemVitals` to match `WorldClock` creates visual symmetry and reduces clutter.

## What Changes

- Redesign `desktop/quickshell/omarchy-launcher/SystemVitals.qml` as a borderless, transparent horizontal row of four typographic columns (`CPU`, `MEM`, `DISK`, `BAT`) matching `WorldClock.qml` (`JetBrainsMono Nerd Font`, `9px` SmallCaps `#707070` label, `13px` tabular-numeral `accent` reading with baseline-aligned `9px` `#707070` `%` suffix, `9px` `#707070` compact exact reading below, separated by `1px` `Qt.rgba(1, 1, 1, 0.15)` vertical hairlines, and no outer border or background fill).
- Pass `accent: root.accent` and match `WorldClock`'s `bottomMargin: 22` in `desktop/quickshell/omarchy-launcher/shell.qml`.
- Update `system_vitals_test.go` to verify the borderless WorldClock-style `SystemVitals.qml`.

## Non-goals

- Changing `system-vitals.py` JSON output or polling behavior.

## Affected Capabilities

- `desktop`
