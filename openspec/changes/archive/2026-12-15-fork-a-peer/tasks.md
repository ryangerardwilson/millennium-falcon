## 1. Spec

- [x] 1.1 Write this change and validate it with `openspec validate fork-a-peer --strict` before the code

## 2. Command

- [x] 2.1 `tesseract fork <session> <position>` in `internal/peer/fork.go`, wired through `internal/cli/cli.go` and `peer.Usage`
- [x] 2.2 README usage line

## 3. Check

- [x] 3.1 `internal/peer/fork_test.go` on a private tmux socket: a fork from a pane in another managed session execs the fake c3po with the address and creates no session, and a missing position exits non-zero and creates nothing
- [x] 3.2 `env -u SQLX_ENGINE GOWORK=off go test ./internal/peer/ ./internal/cli/`
- [x] 3.3 `c3po version bump minor`
