# Architecture

How `millennium-falcon` (`mf`) is structured, what each layer owns, and which boundaries tests enforce.

## Performance-Critical Paths

1. **`mf r2d2 ast hook` (PreToolUse hook):** Budget `< 15 ms` p95 startup + decision (baseline `c3po ast hook` 5.5 ms p50 / 5.9 ms p95; measured `mf r2d2 ast hook` 4.7 ms p50 / 5.4 ms p95). `cmd/mf/main.go` lazily dispatches `r2d2` before initializing tmux, Bubble Tea, or other bots.
2. **`mf r3x` frame & audio loop (`internal/bots/r3x/app`):** 20 FPS frame stream over `$XDG_RUNTIME_DIR/musica/control.sock`; clipboard paste sends one `{"paste": ...}` message so watcher queues (`watchQueue = 64`) never overflow.
3. **Quickshell launcher / bar / underlay (`desktop/quickshell/`):** 60 FPS GPU animation on AC power with battery-aware gating.
4. **`mf k2so` shim dispatch (`internal/bots/k2so/harness`):** Low-overhead confinement wrapper around confined agent tool calls.

## Data Model

- **Configuration (`~/.mf/config/`):** Strictly validated YAML (`yaml.v3` with `KnownFields(true)`) split by owner:
  - `ship.yaml`: desks, plugins, Slack bar refresh, `km` sticky-keys toggle/override, Cockpit editor.
  - `bots/r2d2/config.yaml`: `ast`, `gmail`, `gcal`, `slack`, `o`, `pass`.
  - `cockpit/looptab/`: Looptab schedule (`looptab`), timezone (`config.json`), registered jobs catalog (`files.json`), and jobs files.
  - `bots/k2so/config.yaml`: `crypt`, `nebula`, `checks`, `spawn`, `agents`, `tasks`, `launcher`, `ship`, `aws`.
  - `bots/c3po/config.yaml`: `origin`, `site_dir`, `nebula_unit`, `token_vault`, `token_item`.
  - `bots/r3x/config.yaml`: `music_dir`, `fps`, `cloud_bucket`.
  - `bots/l337/config.yaml`: `bucket`, `local_only`, `worker_cmd`, `worker_effort`, `worker_timeout_seconds`, `index_max_bytes`, dream & harvest gates.
- **SQLite databases (`nebula keep`):** `tesseract.sqlite`, `tesseract-desktop.sqlite`, `tesseract-tools.sqlite`, `tesseract-slack.sqlite`, `c3po.sqlite`, `musica.sqlite`, `crusade.sqlite`, `nlp.sqlite`.
- **C-3PO Website (`bots/c3po/site/`):** PostgreSQL via GORM (`posts`, `pages`, `landing`, `keys`, `schedule`), exposed through the HTTP API in `openapi/openapi.yaml`.

## State Ownership

- `internal/core/paths` is the sole resolver for `~/.mf/` and `$XDG_RUNTIME_DIR/mf/`.
- `internal/core/config` is the sole parser, validator, migrator, secret scanner, and Nebula S3 config syncer for `~/.mf/config/`.
- Secrets live in 1Password (accessed on demand via `nebula crypt`) or mode-`0700` `~/.mf/secrets/`. `internal/core/config.ScanDirForSecrets` refuses any secret under `~/.mf/config/`.
- Ephemeral local state (k2so sessions, Cockpit offline pending docs, Crusade `do` vim buffer) lives under `~/.mf/state/`.
- Omarchy integration files (`~/.config/hypr`, `~/.config/omarchy`, `~/.config/quickshell`, `~/.config/tmux`, `~/.config/alacritty`, agent hooks) are derived projections rendered by `install.sh` / `mf` commands.
- Note on current gaps: legacy `internal/bots/r2d2` sub-apps (`gmail`, `gcal`, `slack`, `o`) and `internal/bots/k2so` still retain backward-compatible fallback reads for pre-migration files under `~/.config/c3po/` while cutover completes.

## Boundaries and Dependency Direction

Enforced automatically by `architecture_test.go`:

- `internal/core/*`: stdlib + `yaml.v3` / `toml` only; imports no bot, ship, cockpit, or UI package.
- `internal/bots/r2d2/*`: tooling foundation; depends only on itself and `internal/core/*`.
- `internal/bots/k2so/*`: security harness; depends only on itself, `internal/bots/r2d2/*`, and `internal/core/*`.
- `internal/bots/c3po/*`: personal website droid; depends only on itself, `internal/core/*`, and `internal/version`. `bots/c3po/site/` is a nested Go module (`ryangerardwilson.com/site`) so GORM/Postgres/HEIC stay out of the `mf` CLI binary.
- `internal/bots/r3x/*`: DJ music droid; depends only on itself, `internal/core/*`, and `internal/version`.
- `internal/bots/l337/*`: shared cross-agent memory and MCP droid; depends only on itself, `internal/core/*`, and `internal/version`.
- `internal/cockpit/*`: operator TUI and Cockpit subsystems (absorbing `crusade`, `km` config, `looptab` scheduler + catalog, and `skills` store + sync); calls `internal/bots/r2d2/*`, `internal/bots/l337/memory`, `player`, and `internal/keyd` in process, and never imports `internal/bots/c3po/*` or `internal/bots/k2so/*`.
- `internal/bootstrap`: idempotent fresh-machine bootstrap (`mf bootstrap`) coordinating Nebula S3 config restore, Cockpit Looptab link/render, Cockpit skills sync, and agent harness MCP/hook wiring.
- `cmd/mf`: thin top-level router; the sole caller of `internal/bootstrap`, `internal/cockpit`, and all five bots.
