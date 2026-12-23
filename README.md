# millennium-falcon

`millennium-falcon` (`mf`) is Ryan's personal OS overlay above vanilla Omarchy: one Go monorepo and single CLI (`mf`) housing the ship desktop layer, the operator `cockpit` (including `crusade` and `km` config), and five shipboard bots (`r2d2`, `k2so`, `c3po`, `r3x`, `l337`), all configured under `~/.mf/config/`.

## Quick start

```sh
GOWORK=off go test ./...
(cd bots/c3po/site && GOWORK=off go test ./...)
./install.sh from "$PWD"
mf config migrate && mf config validate
```

## Usage

All capabilities run strictly as `mf` subcommands:

- `mf <ship-cmd>` — tmux session radial/restore/snapshot, Hyprland space/display, desktop theme/rig, Slack desk, disk cleaner, `km` sticky-keys apply/status, `mf reboot` / `mf shutdown`.
- `mf config [status|path|validate|migrate|backup|restore]` — manage secret-free YAML configs under `~/.mf/config/` and sync them to Nebula S3.
- `mf cockpit [screen]` — operator terminal menu (including `crusade`, `km`, `health`, `looptab`, `docs`, `books`, `skills`, `rec`, `l337`, `slack`, `o`, `l`, `cyclotree`, `tunnel`, `pass`, `deport`, `xl`).
- `mf r2d2 <tool>` — agent and operator tooling CLI (`ast`, `gmail`, `gcal`, `slack`, `looptab`, `skills`, `notify`, `pass`, `tunnel`, `clippy`, `dirt`, `deport`, `idealake`, `mess`, `version`).
- `mf k2so <cmd>` — security harness (confined worktrees, shims, broker, workspace trust).
- `mf c3po` — `ryangerardwilson.com` website droid (copy management TUI and site source in `bots/c3po/site/`).
- `mf r3x [serve|reload|end|config|play|open]` — DJ music player, YouTube downloader, and Nebula S3 music sync.
- `mf l337 [mcp|harvest|dream|sync|search|remember|forget|status]` — shared cross-agent memory and stdio MCP server.

## Docs

Start at [docs/index.md](docs/index.md) for local development, architecture, deployment, operations, [OpenSpec specs](openspec/specs/), and the [C-3PO OpenAPI contract](openapi/openapi.yaml).
