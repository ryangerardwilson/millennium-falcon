# Proposal: show-process-name-in-bar-activity

## Why

When a background process (a `looptab` job such as `l337 harvest` or `c3po gmail tidy`, or `tesseract clean`) runs, the top bar activity widget currently displays `[0:<timer>]` for Looptab jobs and `[<timer>]` for `clean`, which does not tell the operator which background process is running.

## What Changes

- Update `desktop/omarchy/bar/modules/tesseract.activity.qml` and `desktop/quickshell/omarchy-bar/shell.qml` so every running background process is formatted as `[<process_name>:<timer>]`.
  - Looptab command jobs derive `<process_name>` from `command` (basename of executable plus its first non-flag subcommand token when present, e.g. `l337 harvest`, `c3po gmail`), falling back to `agent`, `action_display`, `job_id`, or index.
  - `tesseract clean` uses `clean` as `<process_name>` (`[clean:<timer>]`).
- Add a unit test verifying the QML formatting logic for command jobs, agent jobs, fallback jobs, and `clean`.

## Non-goals

- Changing `looptab status json` or `status.sh` payload schemas.

## Affected Capabilities

- `clean`
- `desktop`
