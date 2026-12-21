## 1. Specification

- [x] 1.1 Validate `extend-fork-with-target-agent` with `npm exec -- openspec validate extend-fork-with-target-agent --strict --no-interactive`.

## 2. Implementation

- [x] 2.1 Remove `tesseract continue` from `internal/cli/cli.go` and `internal/peer/command.go`, and update help and usage to `tesseract fork <session> <position> [<agent>]`.
- [x] 2.2 Move three-argument named-agent fork under `internal/peer/fork.go` (keeping two-argument `Fork` unchanged) calling `k2so fork --check` and `k2so fork`, and delete `internal/peer/continue.go`.
- [x] 2.3 Update `tmux/tmux.conf.d/40-pane-controls.conf` prefix menu (`bind f`) to invoke `tesseract fork <session> <position> <agent>`.

## 3. Verification and Archive

- [x] 3.1 Update `internal/peer/fork_test.go`, `internal/cli/cli_test.go`, and `internal/assets/assets_test.go`, and delete `internal/peer/continue_test.go`.
- [x] 3.2 Run `GOWORK=off go test ./...` and confirm all tests pass.
- [x] 3.3 Archive `extend-fork-with-target-agent` and confirm `npm exec -- openspec validate --strict --no-interactive` passes.
