# Tasks

- [x] Update `chromium/bin/tesseract-ensure-chromium` to write `--user-data-dir=<home>/.config/google-chrome-cdp` and `--remote-debugging-port=9222` to `~/.config/chrome-flags.conf`.
- [x] Update `internal/desktop/chromium_test.go` and `install_test.go` to verify the non-default `--user-data-dir` and `--remote-debugging-port=9222` flags.
- [x] Bump `internal/version/version.go`, run `GOWORK=off go test ./...`, archive OpenSpec change, commit, push, install, migrate `~/.config/google-chrome` to `~/.config/google-chrome-cdp`, and verify live `tabs.sh list`.
