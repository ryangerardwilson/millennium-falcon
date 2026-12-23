# Design: Cockpit Looptab & Skills Consolidation + Fresh-Laptop Bootstrap

## Architecture & Dependency Direction

- `internal/core/paths` adds `CockpitConfigDir()` (`~/.mf/config/cockpit`), keeping `internal/core/*` free of any cockpit or bot imports.
- `internal/cockpit/looptab`:
  - `internal/cockpit/looptab/catalog`: owns `~/.mf/config/cockpit/looptab/files.json` and renders `~/.mf/config/cockpit/looptab/looptab` from registered jobs files. Relative paths inside `files.json` resolve against the looptab config directory so backups restore portably onto any machine.
  - `internal/cockpit/looptab/engine`: contains the absorbed Go Looptab scheduler engine (`github.com/robfig/cron/v3` is the sole external dependency), reading `~/.mf/config/cockpit/looptab` (falling back to `~/.config/looptab` when not yet migrated) and preserving `~/.local/state/looptab` and `looptab.sqlite`.
  - `internal/cockpit/looptab`: dispatches no-arg TTY invocation to the TUI (calling `engine` and `catalog` in-process) and subcommands (`run`, `now`, `check`, `status`, `inspect`, `stream`, `kill`, `service`, `list`, `register`, `remove`, `show`) directly to `engine` or `catalog`.
- `internal/cockpit/skills`:
  - `internal/cockpit/skills/store`: owns public git-backed (`ryangerardwilson/skills`) and private Nebula S3-backed (`s3://skills/private/<name>/SKILL.md`) skill writes, refusing `C3PO_ACTOR=agent`, and publishing into `~/.agents/skills/`.
  - `internal/cockpit/skills`: dispatches no-arg TTY invocation to the Public/Private TUI and subcommands (`save`, `remove`, `rename`, `list`, `get`, `promote`, `sync`) directly to `store`. `sync` without `--repo` uses the managed clone under `~/.local/share/r2d2/skills` (cloning/fast-forwarding `https://github.com/ryangerardwilson/skills` automatically).
- `internal/bootstrap`:
  - Imports `internal/core/paths`, `internal/core/config`, `internal/cockpit/looptab/catalog`, and `internal/cockpit/skills/store`.
  - Wired in `cmd/mf/main.go` (`mf bootstrap`) and declared in `architecture_test.go`.
  - Idempotent steps:
    1. Ensure `~/.mf/secrets` (`0700`).
    2. If `~/.mf/config/ship.yaml` does not exist and `nebula` is on `PATH`, run `config.Restore` from `s3://backups/mf-config.tar.gz`.
    3. Ensure `~/.config/looptab` points to `~/.mf/config/cockpit/looptab` when safe and render `looptab` from `files.json` if `looptab` is missing.
    4. Sync skills into `~/.agents/skills/` via `store.SyncDefault` when `nebula` and `git` are available and `C3PO_ACTOR != "agent"`.
    5. Idempotently wire `l337` MCP (`mf l337 mcp`), PreToolUse AST hook (`mf r2d2 ast hook`), and `~/.agents/AGENTS.md` AST boundary block for Antigravity, Claude Code, Codex, and Grok.

## Fresh-Laptop Setup Flow

1. Install `nebula` and place the Vultr SSH key (`~/.ssh/keys/vultr-del-vc2`, `~/.ssh/del-vc2-proxy`, `~/.ssh/config`).
2. Install `millennium-falcon` (`./install.sh from "$PWD"` or release install).
3. `install.sh` installs `mf`, desktop/theme/hypr/quickshell/chrome/tmux/systemd units (including `mf-looptab.service`), and invokes `mf bootstrap`, bringing the machine to a ready state without `genesys`.
