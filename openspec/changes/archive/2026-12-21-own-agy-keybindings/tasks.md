# Tasks

- [x] Add `agy/keybindings.json` binding `ctrl+k`/`ctrl+j` (and keeping `shift+up`/`shift+down`) to half-page scrolling and clearing conflicting defaults.
- [x] Wire `agy/keybindings.json` into `OWNED_FILES` and `install_owned_files` in `install.sh` (installed to `~/.gemini/antigravity-cli/keybindings.json` with mode `0644`).
- [x] Refuse `tesseract tool bind agy` and `tesseract tool unbind agy` naming `agy/keybindings.json` in `internal/tool/tool.go`, and update CLI help in `internal/cli/cli.go`.
- [x] Update `install_test.go`, `internal/tool/env_test.go`, and `internal/tool/tool_test.go` to cover `agy/keybindings.json` installation, privacy check, and refusal/isolation in `tesseract tool`.
- [x] Update `README.md` to document `agy/keybindings.json`.
- [x] Run `npm exec -- openspec validate own-agy-keybindings --strict --no-interactive` and `GOWORK=off go test ./...`.
- [x] Archive the OpenSpec change and verify `npm exec -- openspec validate --strict --no-interactive`.
