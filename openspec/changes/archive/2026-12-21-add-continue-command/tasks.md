# Tasks

- [x] Implement `ContinueCommand` and `Continue` in `internal/peer/continue.go`, wire `continue` in `internal/cli/cli.go`, and update `peer.Usage` and CLI help text.
- [x] Add the `bind f` continue menu binding to `tmux/tmux.conf.d/40-pane-controls.conf`.
- [x] Add unit and private-tmux-server integration tests in `internal/peer/continue_test.go`, `internal/cli/cli_test.go`, and `internal/assets/assets_test.go` covering 1-arg and 3-arg forms, same-session pane creation, source pane preservation, cross-session targeting, tmux binding rendering, and all refusal cases.
- [x] Bump `tesseract` version to `8.7.0`.
- [x] Run `GOWORK=off go test ./internal/peer/... ./internal/cli/... ./internal/assets/...` and `npm exec -- openspec validate add-continue-command --strict --no-interactive`.
