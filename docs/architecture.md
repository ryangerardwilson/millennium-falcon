# Architecture

How `millennium-falcon` (`mf`) is structured, what each layer owns, and which boundaries tests enforce.

## Performance-Critical Paths

1. **`mf r2d2 ast hook` (PreToolUse hook):** Budget `< 15 ms` p95 startup + decision (`BenchmarkHook` in `internal/bots/r2d2/ast/internal/hook`). `cmd/mf/main.go` and `internal/bots/r2d2` fast-path `ast hook` directly before initializing tmux, Bubble Tea, XDG migration, or usage logging.
2. **`mf r3x` frame & audio loop (`internal/bots/r3x/app`, `internal/bots/r3x/session`):** Budget `20 FPS` (`<= 50 ms` per frame) over `$XDG_RUNTIME_DIR/musica/control.sock`; slow watchers beyond `watchQueue = 64` are dropped without stalling playback.
3. **Quickshell launcher / bar / underlay (`desktop/quickshell/`):** Budget `60 FPS` (`<= 16.6 ms` frame time) on AC power with automatic battery and `mf powersaver` gating.
4. **`mf k2so` shim dispatch (`internal/bots/k2so/harness`):** Budget `< 25 ms` p95 broker/shim confinement dispatch overhead.

## Data Model

- **Configuration (`~/.mf/config/`):** Strictly validated YAML (`yaml.v3` with `KnownFields(true)`) split by owner:
  - `ship.yaml`: `desks`, `plugins`, `slack`, `km`, `cockpit`.
  - `bots/r2d2/config.yaml`: `ast`, `gmail` (including `background`), `gcal`, `slack`, `looptab`, `o`, `pass`.
  - `cockpit/looptab/`: Looptab schedule (`looptab`), timezone (`config.json`), registered jobs catalog (`files.json`), and jobs files.
  - `bots/k2so/config.yaml`: `crypt`, `nebula`, `checks`, `spawn`, `agents`, `tasks`, `launcher`, `ship`, `aws`.
  - `bots/c3po/config.yaml`: `origin`, `site_dir`, `nebula_unit`, `token_vault`, `token_item`, `release_notes` (schedule, worker, openspec, multi-account GitHub sources, editable editorial prompts under `~/.mf/config/bots/c3po/editorial/`).
  - `bots/r3x/config.yaml`: `music_dir`, `fps`, `cloud_bucket`.
  - `bots/l337/config.yaml`: `data_dir`, `db_path`, `bucket`, `local_only`, `worker_cmd`, `worker_effort`, `worker_timeout_seconds`, `index_max_bytes`, dream & harvest gates.
- **SQLite databases (`nebula keep`):** `tesseract.sqlite`, `tesseract-desktop.sqlite`, `tesseract-tools.sqlite`, `tesseract-slack.sqlite`, `c3po.sqlite`, `musica.sqlite`, `crusade.sqlite`, `nlp.sqlite`, `looptab.sqlite`, `l337.sqlite`.
- **C-3PO Website (`bots/c3po/site/`):** PostgreSQL via GORM (`settings`, `pages`, `releases`, `api_keys`), exposed through the HTTP API in `openapi/openapi.yaml`.

## State Ownership

- `internal/core/paths` is the sole resolver for `~/.mf/` and `$XDG_RUNTIME_DIR/mf/`.
- `internal/core/config` is the sole parser, validator, migrator, secret scanner, and Nebula S3 config syncer for `~/.mf/config/`.
- Secrets live in 1Password (accessed on demand via `nebula crypt`) or mode-`0700` `~/.mf/secrets/`. `internal/core/config.ScanDirForSecrets` refuses any secret under `~/.mf/config/`.
- Ephemeral local state (k2so sessions, Cockpit offline pending docs, Crusade `do` vim buffer) lives under `~/.mf/state/`.
- Omarchy integration files (`~/.config/hypr`, `~/.config/omarchy`, `~/.config/quickshell`, `~/.config/tmux`, `~/.config/alacritty`, agent hooks) are derived projections rendered by `install.sh` / `mf` commands.
- Current gaps: legacy `internal/bots/r2d2` sub-apps (`gmail`, `gcal`, `slack`, `o`) and `internal/bots/k2so` retain backward-compatible fallback reads for pre-migration files under `~/.config/c3po/` while cutover completes.

## Boundaries and Dependency Direction

Enforced automatically by `architecture_test.go`:

- `internal/core/*`: stdlib + `yaml.v3` / `toml` / `gorm` + `modernc.org/sqlite` (in `internal/core/orm`) only; imports no bot, ship, cockpit, or UI package.
- `internal/bots/r2d2/*`: tooling foundation; depends only on itself, `internal/core/*`, and `internal/version`.
- `internal/bots/k2so/*`: security harness; depends only on itself, `internal/bots/r2d2/*`, `internal/core/*`, and `internal/version`.
- `internal/bots/c3po/*`: personal website & daily release-notes droid; depends only on itself, `internal/core/*`, and `internal/version`. `bots/c3po/site/` is a nested Go module (`ryangerardwilson.com/site`) so Postgres/HEIC stay out of the `mf` CLI binary.
- `internal/bots/r3x/*`: DJ music droid; depends only on itself, `internal/core/*`, and `internal/version`.
- `internal/bots/l337/*`: shared cross-agent memory and MCP droid; depends only on itself, `internal/core/*`, and `internal/version`.
- `internal/cockpit/*`: operator TUI and Cockpit subsystems (`crusade`, `km` config, `looptab`, `skills`, `docs`, `health`); never imports `internal/bots/c3po/*` or `internal/bots/k2so/*`.
- `internal/bootstrap`: idempotent fresh-machine bootstrap (`mf bootstrap`) coordinating Nebula S3 config restore, Cockpit Looptab link/render, Cockpit skills sync, and agent harness MCP/hook wiring.
- `cmd/mf`: thin top-level router wiring `internal/bootstrap`, `internal/cockpit`, ship core (`internal/cli`), and all five bots.

```mermaid
flowchart TD
    Base["Vanilla Omarchy Base (Arch + Hyprland + Quickshell)"]
    MF["Ship Core (cmd/mf · Desktop · Tmux · Space · Power · Bootstrap)"]
    CP["Operator Cockpit (mf cockpit / mf cp)"]
    R2["R2-D2 · Tooling & AST Boundary"]
    K2["K-2SO · Landlock Security Harness"]
    L3["L3-37 · Cross-Agent Memory & MCP"]
    C3["C-3PO · Website & Daily Publisher"]
    R3["R3-X · Beat-Reactive DJ & Sync"]
    Cloud["Nebula Cloud (S3 Backups · Postgres · 1Password Crypt)"]

    Base --> MF
    MF --> CP
    MF --> R2
    MF --> K2
    MF --> L3
    MF --> C3
    MF --> R3
    K2 --> R2
    CP --> R2
    CP --> L3
    MF <--> Cloud
    L3 <--> Cloud
    C3 <--> Cloud
    R3 <--> Cloud
```
