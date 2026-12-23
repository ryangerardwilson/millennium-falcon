# Tasks: Onboard L337 Bot

- [ ] Validate OpenSpec change `onboard-l337-bot` strictly.
- [ ] Add `BotL337` and `L337Config` to `internal/core/{paths,config}` + `config/examples/bots/l337/config.yaml`.
- [ ] Import `OpenSource/l337` into `internal/bots/l337/`, wire `cmd/mf`, `internal/cockpit/l337screen`, `go.mod`, and `architecture_test.go`.
- [ ] Pass `GOWORK=off go test ./...`, archive OpenSpec change, update docs, bump to `9.1.0`, commit, push, install, migrate & backup config.
- [ ] Cut over live MCP configs, `looptab`, `genesys`, `root` skill, move `~/.local/bin/l337` to Trash, and archive `ryangerardwilson/l337`.
