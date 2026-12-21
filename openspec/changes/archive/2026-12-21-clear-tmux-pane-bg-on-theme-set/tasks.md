## Tasks

- [x] 1. Validate the OpenSpec change strictly with `npm exec -- openspec validate clear-tmux-pane-bg-on-theme-set --strict --no-interactive`.
- [x] 2. Update `theme/hooks/tesseract-theme` to clear per-pane OSC 11 backgrounds with OSC 111 (`\033]111\007`), wait briefly for tmux to consume them, and refresh attached tmux clients.
- [x] 3. Update `install.sh` so `install_omarchy_theme` runs the installed `tesseract-theme` hook after `omarchy theme set tesseract`.
- [x] 4. Add regression tests in `internal/desktop/theme_hook_test.go` (real isolated tmux server + PTY escape check) and `install_test.go` (installer invokes `tesseract-theme` after theme activation).
- [x] 5. Run `GOWORK=off go test ./...` and verify every test passes.
- [x] 6. Archive the OpenSpec change cleanly with `c3po ast exec -- npm exec -- openspec archive clear-tmux-pane-bg-on-theme-set --yes`.
