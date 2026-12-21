## MODIFIED Requirements

### Requirement: install.sh installs the owned files only from a clean commit on main

A whole file tesseract owns, which no other program writes, SHALL live in git and SHALL be installed only from a clean commit that is an ancestor of `origin/main`. When the directory `install.sh` runs from holds `hypr/tesseract.lua`, `install.sh` SHALL, before it copies a binary, refuse unless that directory is a git worktree, `hypr/tesseract.lua`, `hypr/launch-chromium-devtools.sh`, `claude/keybindings.json`, `agy/keybindings.json`, `alacritty/alacritty.toml`, and `zathura/zathurarc` have no uncommitted change, and HEAD is an ancestor of `origin/main`. It SHALL install `hypr/tesseract.lua` to `~/.config/hypr/tesseract.lua` with each `@HOME@` replaced by `$HOME`, `hypr/launch-chromium-devtools.sh` to `~/.config/hypr/launch-chromium-devtools.sh` with mode 0755, `claude/keybindings.json` to `~/.claude/keybindings.json`, `agy/keybindings.json` to `~/.gemini/antigravity-cli/keybindings.json` with mode 0644, `alacritty/alacritty.toml` to `~/.config/alacritty/alacritty.toml` with mode 0644, and `zathura/zathurarc` to `~/.config/zathura/zathurarc` with mode 0644. The repo MUST NOT hold a secret, a token, a private key, or a `/home/<user>` path in those files or in `keyd/keyd.config`. Sqlite MUST NOT hold the bytes of any of them.

#### Scenario: The owned files are installed with HOME expanded

- **GIVEN** a clean checkout on `origin/main`
- **WHEN** the operator runs `./install.sh from <binary>` with a binary built from a commit on `origin/main`
- **THEN** `~/.config/hypr/tesseract.lua` MUST equal `hypr/tesseract.lua` with `@HOME@` replaced by the home directory
- **AND** `~/.claude/keybindings.json` MUST equal `claude/keybindings.json`
- **AND** `~/.gemini/antigravity-cli/keybindings.json` MUST equal `agy/keybindings.json`
- **AND** `~/.config/alacritty/alacritty.toml` MUST equal `alacritty/alacritty.toml`
- **AND** `~/.config/zathura/zathurarc` MUST equal `zathura/zathurarc`

#### Scenario: Uncommitted owned files stop the install

- **GIVEN** `hypr/tesseract.lua`, `agy/keybindings.json`, `alacritty/alacritty.toml`, or `zathura/zathurarc` has an uncommitted edit
- **WHEN** the operator runs `./install.sh from <path>`
- **THEN** the installer MUST fail and MUST NOT write `~/.config/hypr/tesseract.lua`, `~/.gemini/antigravity-cli/keybindings.json`, `~/.config/alacritty/alacritty.toml`, or `~/.config/zathura/zathurarc`
