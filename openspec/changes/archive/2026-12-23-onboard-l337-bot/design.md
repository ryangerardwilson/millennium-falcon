# Design: Onboard L337 Bot

- **Package placement:** `internal/bots/l337/` holds `run.go` (CLI entrypoint), `memory/` (engine, FTS5 store, transcript adapters, worker, pipeline), and `internal/mcp/` (stdio MCP server).
- **Boundaries (`architecture_test.go`):** `internal/bots/l337/*` imports only itself, `internal/core/*`, and `internal/version`. `internal/cockpit/*` imports `internal/bots/l337/memory` in process (replacing the external `github.com/ryangerardwilson/l337` dependency). `cmd/mf` lazily dispatches `mf l337`.
- **Config & State:** `~/.mf/config/bots/l337/config.yaml` holds `bucket`, `local_only`, `worker_cmd`, `worker_effort`, `worker_timeout_seconds`, `index_max_bytes`, `dream_min_observations`, `dream_min_hours`, `harvest_max_age_hours`, `harvest_max_sessions`, and optional `data_dir`/`db_path`. Existing `~/.local/share/l337/l337.sqlite` continues working seamlessly with `nebula keep`.
