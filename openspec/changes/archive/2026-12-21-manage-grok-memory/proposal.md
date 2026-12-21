# Let tesseract own Grok memory

## Why

Grok memory is turned on and off in `~/.grok/config.toml`, and tesseract already owns the other Grok settings in that file. The operator still has to edit the memory key by hand, so the tool record is not the source of truth for it.

## What Changes

- `tesseract tool` owns `[memory_v2] enabled` in `~/.grok/config.toml`.
- `tesseract tool set grok memory on|off` writes that key as `true` or `false`.
- Snapshot records the key when it is present and skips it when it is absent. Apply writes only that key, and creates `[memory_v2]` when the table is missing.
- `[memory] enabled` and every other byte of the file stay unchanged. Dream, retention, and token-cap keys stay unowned.
- Version: 8.2.0. The new command is behavior an existing caller can ignore.

## Impact

Capability: agent-tools. The tool record gains one Grok row. Apply still leaves every other byte of `config.toml` unchanged. A running Grok session is not restarted. Omarchy is not called.
