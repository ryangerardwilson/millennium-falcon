# Design: Millennium Falcon Monorepo

## Architecture & Boundaries (BD)

The monorepo compiles a single laptop binary `cmd/mf` with lazy subcommand dispatch so fast paths (`mf r2d2 ast hook`) never initialize unrelated bots, SQLite databases, or UI frameworks.

```text
cmd/mf
├── internal/core/{paths,config,brokerwire,version}   (stdlib + yaml.v3 only)
├── internal/ship/*                                    (former tesseract core + keyd/km)
├── internal/bots/r2d2/*                               (former c3po tooling CLI)
├── internal/bots/k2so/*                               (former k2so security harness)
├── internal/bots/c3po/*                               (website copy TUI/CLI + admin API client)
├── internal/bots/r3x/*                                (former musica player/daemon)
└── internal/cockpit/*                                 (former r2d2 minus web + crusade + km UI)

bots/c3po/site/                                        (nested Go module for ryangerardwilson.com server)
openapi/c3po.yaml                                      (OpenAPI contract shared by site server and c3po bot)
```

### Dependency Rules (`architecture_test.go`)
1. `internal/core/*` imports no bot, ship, cockpit, or database package.
2. `internal/bots/r2d2/*` imports no `cockpit`, `k2so`, `c3po`, `r3x`, or `ship`.
3. `internal/bots/k2so/*` imports `internal/core/*` and `internal/bots/r2d2/*` only.
4. `internal/bots/c3po/*` imports `internal/core/*` (and external `nebula/crypt`) only.
5. `internal/bots/r3x/*` imports `internal/core/*` only.
6. `internal/cockpit/*` calls `internal/bots/r2d2/*`, `internal/bots/r3x/*`, and `internal/ship/keyd` in process (never shelling out to `mf`, never mutating systemd units), and imports no `internal/bots/c3po/*`.
7. `bots/c3po/site/` stays a nested Go module so `gorm.io/gorm`, `pgx`, and `gen2brain/heic` (`wazero`) are excluded from the `mf` laptop binary while `nebula run ./bots/c3po/site` builds cleanly.

## Performance Budgets (PF)

- **Baseline (`c3po ast hook`):** 5.5 ms p50, 5.9 ms p95 (measured 2026-12-24).
- **Target (`mf r2d2 ast hook`):** `< 15 ms` p95 startup + decision.
- **Target (`mf r3x` frame loop):** 20 FPS steady frame publish; zero dropped watcher frames on URL paste.

## State Ownership & Config (DM, SO)

- Root directory: `~/.mf` (override via `MF_ROOT` for tests and isolated environments).
- Config files: `~/.mf/config/ship.yaml` and `~/.mf/config/bots/{r2d2,k2so,c3po,r3x}/config.yaml`, parsed once at boundary with `yaml.v3` (`KnownFields(true)`).
- Secrets: never in `config.yaml`; resolved via `nebula crypt` or local mode-`0700` `~/.mf/secrets/`.
- Nebula backup: SQLite DBs remain under `nebula keep`; `~/.mf/config/` syncs to `s3://backups/mf-config/` with pre-upload secret scanning.
- Omarchy integration files (`~/.config/hypr`, `~/.config/omarchy`, `~/.config/quickshell`, `~/.config/tmux`, `~/.config/alacritty`, `~/.config/looptab`, agent hooks) are derived projections written by `mf` install/apply.

## Trade-offs & Cutover Safety

- Because `c3po` changes meaning from tooling CLI to website droid while live hooks (`~/.codex/hooks.json`, `~/.claude/settings.json`, `~/.grok/config.toml`), systemd timers, and `looptab` currently invoke `c3po`, all callers are cut over atomically during install after `mf` tests and `mf config migrate` succeed.
