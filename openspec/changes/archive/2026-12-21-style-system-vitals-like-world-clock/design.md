# Design: style-system-vitals-like-world-clock

- `SystemVitals.qml` mirrors `WorldClock.qml` structurally:
  - Root `Item` sizes to `vitalsRow.width` x `vitalsRow.height` with no background `Rectangle`, no `border`, and no corner brackets.
  - Four columns (`columnWidth: 64`, `spacing: 7`), separated by `1px` vertical `Rectangle` hairlines (`Qt.rgba(1, 1, 1, 0.15)`).
  - Each column shows: SmallCaps `9px` `#707070` metric label (`Cpu`, `Mem`, `Disk`, `Bat`), `13px` `tnum` `accent` integer value + baseline-aligned `9px` `#707070` `%` suffix (or `—` when unavailable), and a `9px` `#707070` `tnum` exact sub-reading (`1.6GHz`, `13.5/62G`, `319/475G`, `-14.7W`/`+22.5W`/`33.5Wh`/`N/A`).
  - Unavailable battery column renders dimmed (`opacity: 0.38`); low battery pulses softly on the value.
- `shell.qml` passes `accent: root.accent` and sets `anchors.bottomMargin: 22` to align horizontally with `WorldClock`.
