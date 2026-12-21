# Design: Own Antigravity CLI keybindings

## Pattern
Follows the exact ownership boundary established for `claude/keybindings.json`:
- Because `~/.gemini/antigravity-cli/keybindings.json` is a standalone file not rewritten by `agy`, git is its single source of truth (`agy/keybindings.json`), and `install.sh` installs it only when `OWNED_FILES` are clean and `HEAD` is on `origin/main`.
- `tesseract-tools.sqlite` continues to store only single owned keys inside `~/.gemini/antigravity-cli/settings.json` (`colorScheme`, `altScreenMode`, `toolPermission`, `artifactReviewPolicy`).

## Keybindings Choice
`agy/keybindings.json` maps:
- `navigation.half_page_up`: `["ctrl+k", "shift+up"]`
- `navigation.half_page_down`: `["ctrl+j", "shift+down"]`
- `prompt.insert_newline`: `["shift+enter"]` (drops default `ctrl+j` to avoid conflict)
- `subagent.approve_fast`: `[]` (drops default `ctrl+k` to avoid conflict)

## Failure Behavior
- `install.sh` refuses to install any owned file or binary if `agy/keybindings.json` has uncommitted changes or `HEAD` is not an ancestor of `origin/main`.
- `tesseract tool bind agy ...` and `tesseract tool unbind agy ...` fail without touching sqlite or `~/.gemini/antigravity-cli/keybindings.json`, naming `agy/keybindings.json` in the error message.
