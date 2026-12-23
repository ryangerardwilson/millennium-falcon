## Tasks

- [x] Validate the change with `openspec validate own-grok-sidebar --strict --no-interactive`
- [x] Own `[features] sidebar` in the Grok tool record and add `tesseract tool set grok sidebar on|off`
- [x] Write `sidebar = false` when the key is absent, from install, `tool apply` that includes grok, and `apply desktop`
- [x] Cover snapshot of the key, a missing key written off, a present key left alone, and `set grok sidebar off` in tests
- [x] Update the README table, CLI help, and tool usage
- [x] Run `GOWORK=off go test ./internal/tool ./internal/cli ./internal/desktop`
- [x] Bump tesseract to 8.19.0 with `c3po version bump minor`
