# Proposal: Own Antigravity CLI keybindings

## Problem
Antigravity CLI (`agy`) runs in full-screen alt-screen mode (`altScreenMode: "always"`) and defaults scrolling to `PgUp`/`PgDn` and `Shift+Up`/`Shift+Down`, with `Ctrl+J` bound to newline and `Ctrl+K` bound to fast subagent approval. That breaks the operator's `Ctrl+K`/`Ctrl+J` conversation scrolling muscle memory used in Claude and Grok. `~/.gemini/antigravity-cli/keybindings.json` is a whole file that no other program writes, and tesseract does not yet own or install it.

## Outcome
Tesseract owns `agy/keybindings.json` in git alongside `claude/keybindings.json`, binding `Ctrl+K` and `Ctrl+J` to half-page scrolling (`navigation.half_page_up` and `navigation.half_page_down`) while keeping `Shift+Up`/`Shift+Down` and clearing conflicting defaults (`prompt.insert_newline` keeps `shift+enter` only; `subagent.approve_fast` is unbound). `install.sh` installs `agy/keybindings.json` to `~/.gemini/antigravity-cli/keybindings.json` (mode 0644) only from a clean commit on `origin/main`, and `tesseract tool` refuses `bind`/`unbind` for `agy` and never reads or writes that file.

## Scope
- Add `agy/keybindings.json` to the repository and `install.sh`'s `OWNED_FILES`.
- Install `agy/keybindings.json` to `~/.gemini/antigravity-cli/keybindings.json` with mode `0644`.
- Refuse `tesseract tool bind agy` and `tesseract tool unbind agy` with an error naming `agy/keybindings.json`, and ensure `tool snapshot`/`tool apply` never touch `~/.gemini/antigravity-cli/keybindings.json`.
- Update tests (`install_test.go`, `internal/tool/env_test.go`, `internal/tool/tool_test.go`), CLI help (`internal/cli/cli.go`), and `README.md`.

## Non-goals
- Changing `altScreenMode` in `~/.gemini/antigravity-cli/settings.json` (stays managed by `tesseract tool`).
- Storing Antigravity keybindings in `tesseract-tools.sqlite`.
- Changing Claude, Codex, or Grok keybindings.

## Affected Capabilities
- `agent-tools`
- `tesseract`
