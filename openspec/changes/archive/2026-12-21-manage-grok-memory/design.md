# Design

## Which key

Grok turns memory on with `[memory_v2] enabled` or the older `[memory] enabled`. When both are set, `[memory_v2] enabled` wins, and Grok's own Memory toggle writes `[memory_v2] enabled`. Tesseract owns that one key. Apply does not remove or rewrite `[memory] enabled`.

## Snapshot and apply

Snapshot already skips an owned key that is absent, so a config with no `[memory_v2] enabled` records no memory row. Apply writes a row only when the record holds it. `set grok memory` adds the row and, when the table is missing, appends `[memory_v2]` with that key. Every other byte stays as it was.

The row name is `memory`. The command takes `on` or `off` and stores `true` or `false`, the same shape as Grok `vim`.

## What this does not do

Tesseract does not write the memory notes, does not set `GROK_MEMORY`, and does not restart Grok. A session already open keeps the memory state it started with until Grok itself reloads the setting. Dream, retention, and the daily token cap stay Grok's.

## Rollback

Restore the previous tool commands. The memory row can stay in the record; an older binary ignores a setting name it does not own. After rollback, `config.toml` keeps the last written `[memory_v2] enabled` until that file is edited.
