## Tasks

- [x] Validate the change with `openspec validate manage-grok-memory --strict --no-interactive`
- [x] Own `[memory_v2] enabled` in the Grok tool record and add `tesseract tool set grok memory on|off`
- [x] Cover snapshot of the key, a missing table, and an untouched `[memory] enabled` in `internal/tool` tests
- [x] Update the README table, CLI help, and tool usage
- [x] Run `GOWORK=off go test ./internal/tool ./internal/cli`
- [x] Bump tesseract to 8.2.0 with `c3po version bump minor`
