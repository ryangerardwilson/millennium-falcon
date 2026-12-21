# Design: Super+T System Vitals Widget

## Placement and Geometry

- `SlackNotifications` sits at bottom-right (`width: 304`, `height: 108`, `anchors.margins: 24`).
- `SystemVitals` matches that `304px` width and anchors directly above `SlackNotifications` (`anchors.right: parent.right`, `anchors.bottom: slackNotifications.top`, `anchors.rightMargin: 24`, `anchors.bottomMargin: 14`).
- With a panel height of `148px`, on a `1920x1080` monitor at `1.5x` scale (`1280x720` logical pixels), `SystemVitals` occupies `y: 426..574`, leaving `28px` of clearance below the `GEMINI` `TokenRadial` (`y: 202..398`) and full horizontal clearance from the center radial stage (`x: 952..1256`).
- Visibility matches `SlackNotifications` and `ClickUpMatters`: `root.view === "tmux" && !root.musicaShown && !root.slackShown`.

## Aesthetic Language

- Surface: `Qt.rgba(0, 0, 0, 0.36)` fill, `1px` `Qt.rgba(1, 1, 1, 0.15)` border, top-left and bottom-right `#ffffff` L-ticks (`42x2`, `2x24`, `opacity: 0.94`), and bottom-left `[46, 24, 10]` accent bars (`opacity: 0.46`).
- Header: `SYSTEM` (`11px`, `Font.Black`, tracked) on the left; live status caption (e.g. `TELEMETRY` / `LIVE`) with a subtle pulsing dot on the right.
- Four aligned telemetry rows (`CPU`, `MEM`, `DISK`, `BAT`) using `JetBrainsMono Nerd Font` with tabular numerals (`tnum: 1`):
  - Left column: tracked bold label (`CPU`, `MEM`, `DISK`, `BAT`).
  - Center column: exact reading (`2.5 / 18C · 1.92 GHz`, `15.2 / 62.2 GiB`, `318.3 / 474.9 GiB`, `35.5 / 35.5 Wh · AC`).
  - Right column: bold percentage (`14%`, `24%`, `69%`, `100%`).
  - Under each row: a crisp full-width hairline progress gauge (`1px` track, `2px` animated white fill with a `2x4` leading pip and subtle quartile ticks at 25/50/75%).

## Collector Boundaries and Failure Behavior

- `system-vitals.py` runs as a single stdlib-only Python 3 process with no subprocess forks.
- CPU percentage uses `/proc/stat` deltas persisted in `${XDG_RUNTIME_DIR:-/tmp}/omarchy-launcher-vitals-cpu`. When no recent state exists (missing or older than 10s), it performs a short `0.12s` two-point sample so the initial render shows live CPU utilization rather than `0%` or a stale long-term average.
- Memory reads `/proc/meminfo` (`MemTotal`, `MemAvailable`), reporting used and total in `GiB` and integer percentage.
- Disk inspects `/` via `os.statvfs`, matching `df`'s percentage convention (`used / (used + avail)`) and reporting used and total in `GiB` (switching to `TiB` when total >= 1024 GiB).
- Battery reads the first `/sys/class/power_supply/BAT*` entry, computing `Wh` from `energy_now`/`energy_full` or `charge_now`/`charge_full` × `voltage_min_design` (fallback `voltage_now`), plus watts from `power_now` or `current_now` × `voltage_now` when charging/discharging.
- Missing battery reports `present: false` and renders `NO BATTERY` / `—` at muted opacity. Missing cpufreq falls back cleanly to active cores + load average. Failed or invalid JSON responses leave the previous reading untouched.
- Environment overrides (`VITALS_PROC_ROOT`, `VITALS_SYS_ROOT`, `VITALS_DISK_PATH`, `VITALS_STATE_FILE`, `VITALS_SAMPLE_SEC`) allow deterministic Go unit tests without touching host state.
