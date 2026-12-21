## ADDED Requirements

### Requirement: Top bar activity widget names running background processes

When background processes (Looptab jobs or `tesseract clean`) are active, `desktop/omarchy/bar/modules/tesseract.activity.qml` and `desktop/quickshell/omarchy-bar/shell.qml` SHALL render each active job in the format `[<process_name>:<timer>]`. For a Looptab command job, `<process_name>` SHALL be derived from the command executable basename and its first non-flag subcommand token when present; for an agent job, its agent name; for `tesseract clean`, `clean`.

#### Scenario: Looptab command job displays process name and timer

- **GIVEN** `looptab status json` reports a running job with `command: ["l337", "harvest"]`
- **WHEN** `looptabStatusText` formats the active job
- **THEN** the rendered token MUST match `[l337 harvest:<timer>]`
