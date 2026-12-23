# Design

## Which key

Grok Build shows the left session sidebar when `[features] sidebar` is on, or when `GROK_SIDEBAR` is set, or when Projects is on. On this machine the remote `sidebar_enabled` flag is on and `~/.grok/config.toml` has no `[features] sidebar` key, so the sidebar opens on a terminal 140 columns or wider. Setting `[features] sidebar = false` hides it. `GROK_PROJECTS=0` does not. `[ui] sidebar_default_open` only collapses an enabled sidebar, so tesseract does not own that key.

## Snapshot and apply

Snapshot already skips an owned key that is absent, so a config with no `[features] sidebar` records no sidebar row. Apply writes a row only when the record holds it. `set grok sidebar` adds the row and, when the `[features]` table is missing, appends that table with `sidebar`. Every other byte stays as it was.

The row name is `sidebar`. The command takes `on` or `off` and stores `true` or `false`, the same shape as Grok `vim` and `memory`.

## Default off

The current Grok config has no sidebar key, so ownership alone would leave the sidebar on. When `~/.grok/config.toml` exists and the key is absent, install, `tool apply` that includes grok, and `apply desktop` write `sidebar = false`. A key already in the file is left alone, so an operator who turned the sidebar on in Grok keeps that choice until they snapshot or `set grok sidebar`. The write uses the same TOML setter as the other owned Grok keys. A missing `config.toml` is left missing.

Install runs the newly installed binary so the TOML write stays in `internal/tool`. The installer's fake test binaries already ignore unknown hidden commands.

## What this does not do

Tesseract does not set `GROK_SIDEBAR`, does not own `[features] projects`, and does not restart Grok. A session already open keeps the sidebar it started with until Grok itself reloads.

## Rollback

Restore the previous tool commands. The sidebar row can stay in the record; an older binary ignores a setting name it does not own. After rollback, `config.toml` keeps the last written `[features] sidebar` until that file is edited.
