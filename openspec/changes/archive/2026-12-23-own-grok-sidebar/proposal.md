# Hide the Grok Build sidebar

## Why

Grok Build 2.0 opens a left session sidebar on a wide terminal. Tesseract already owns the other Grok appearance keys in `~/.grok/config.toml`, and that sidebar is on unless `[features] sidebar` is false. The operator should not have to edit Grok's file by hand.

## What Changes

- `tesseract tool` owns `[features] sidebar` in `~/.grok/config.toml`.
- `tesseract tool set grok sidebar on|off` writes that key as `true` or `false`.
- Snapshot records the key when it is present and skips it when it is absent.
- When `~/.grok/config.toml` exists and `[features] sidebar` is absent, `install.sh`, `tesseract tool apply [grok]`, and `tesseract apply desktop` write `sidebar = false`. A key that is already present stays as it is, unless the tool record holds a sidebar row and apply writes that row.
- Version: 8.19.0. The new command and the default-off write are behavior an existing caller can ignore.

## Impact

Capability: agent-tools. The tool record gains one Grok row. Apply still leaves every other byte of `config.toml` unchanged. A running Grok session is not restarted. Omarchy is not called.
