# Design: show-process-name-in-bar-activity

Both `desktop/omarchy/bar/modules/tesseract.activity.qml` and `desktop/quickshell/omarchy-bar/shell.qml` gain `looptabProcessName(job, fallbackIndex)`:
- If `job.command` is a non-empty array: takes the basename of `command[0]` (after `/` stripping), and appends `command[1]` when it is a short non-flag, non-path subcommand token (e.g. `["l337", "harvest"]` -> `"l337 harvest"`, `["/home/u/.local/bin/c3po", "gmail", "tidy"]` -> `"c3po gmail"`).
- Else if `job.agent` is non-empty: strips leading `@` and uses the agent name (e.g. `"codex"`).
- Else if `job.action_display` is non-empty: trims before `?`, `:`, or `&&`, strips leading `@`/path, and keeps up to two non-flag tokens (max 24 chars).
- Else falls back to `job.job_id` or `String(fallbackIndex)`.

`looptabStatusText(jobs)` formats each active Looptab job as `[<process_name>:<timer>]` and an active `tesseract clean` run as `[clean:<timer>]`.
