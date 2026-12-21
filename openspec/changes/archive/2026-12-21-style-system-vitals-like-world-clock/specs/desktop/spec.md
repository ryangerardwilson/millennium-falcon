## MODIFIED Requirements

### Requirement: The Super+T launcher displays a system vitals widget above the Slack panel
In the Super+T launcher's `tmux` view, `desktop/quickshell/omarchy-launcher/shell.qml` SHALL render a borderless `SystemVitals` widget anchored directly above `SlackNotifications` on the right edge, styled like `WorldClock` (floating typographic columns separated by 1px vertical hairlines with no outer border or background box), and visible whenever `root.view === "tmux" && !root.musicaShown && !root.slackShown`. The widget SHALL poll `desktop/quickshell/omarchy-launcher/system-vitals.py` while the `tmux` view is active and SHALL display exact numeric readings alongside percentages for CPU, memory, disk, and battery. When no battery is present on the host, the battery column MUST remain visible in a dimmed unavailable state without failing the other three metrics.

#### Scenario: System vitals collector reports exact numbers and percentages
- **GIVEN** a Linux host with `/proc/stat`, `/proc/meminfo`, a mounted root filesystem, and a battery under `/sys/class/power_supply/BAT*`
- **WHEN** `desktop/quickshell/omarchy-launcher/system-vitals.py` runs
- **THEN** it MUST print valid JSON with `ok: true` and objects for `cpu`, `memory`, `disk`, and `battery`
- **AND** each object MUST include its percentage (`percent`) and exact numeric readings (cores/frequency for CPU, used/total bytes/GiB for memory and disk, and Wh/status for battery)

#### Scenario: Desktop host without a battery degrades cleanly
- **GIVEN** a Linux host with no `BAT*` directory under `/sys/class/power_supply`
- **WHEN** `desktop/quickshell/omarchy-launcher/system-vitals.py` runs
- **THEN** it MUST exit 0 with valid JSON where `battery.present` is `false`
- **AND** `cpu`, `memory`, and `disk` MUST still report valid readings

#### Scenario: SystemVitals anchors above SlackNotifications in the launcher
- **GIVEN** `desktop/quickshell/omarchy-launcher/shell.qml`
- **WHEN** the launcher renders the `tmux` view
- **THEN** `SystemVitals` MUST be anchored to the right edge above `SlackNotifications` without a border or background box
- **AND** `install.sh` MUST install `SystemVitals.qml` and executable `system-vitals.py` into `~/.config/quickshell/omarchy-launcher/`
