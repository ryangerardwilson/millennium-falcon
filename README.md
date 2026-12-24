# millennium-falcon

`millennium-falcon` (`mf`) is Ryan's personal OS overlay above vanilla Omarchy: one Go monorepo and single CLI (`mf`) housing the ship desktop layer, the operator `cockpit` (including `crusade`, `km` config, absorbed `looptab` scheduler, and `skills` store), and five shipboard bots (`r2d2`, `k2so`, `c3po`, `r3x`, `l337`), all configured under `~/.mf/config/`.

## Fresh-laptop install

1. Install `nebula` and provide the 1Password Service Account Auth Token (`export OP_SERVICE_ACCOUNT_TOKEN=...`).
2. Clone and install `millennium-falcon`:

```sh
git clone https://github.com/ryangerardwilson/millennium-falcon ~/OpenSource/millennium-falcon
cd ~/OpenSource/millennium-falcon && ./install.sh from "$PWD"
```

`install.sh` installs `mf`, the desktop/theme/tmux/systemd units (including `mf-looptab.service`), and runs `mf bootstrap` — loading all credentials from `nebula crypt Root` (Vultr SSH key, `wstunnel` proxy, `gh` auth, and `~/.mf/secrets/` for Gmail/GCal/Slack), restoring `~/.mf/config/` from Nebula S3, syncing public and private skills into `~/.agents/skills/`, and wiring agent MCP and AST hooks. Zero post-bootstrap credential steps are required. Run `mf bootstrap --push-secrets` anytime to refresh `MF_SECRETS_BUNDLE` in 1Password.

## Usage

All capabilities run strictly as `mf` subcommands:

- `mf <ship-cmd>` — tmux session radial/restore/snapshot, Hyprland space/display, desktop theme/rig, Slack desk, disk cleaner, `km` sticky-keys apply/status, `mf reboot` / `mf shutdown`.
- `mf bootstrap [--quiet|--push-secrets]` — idempotent fresh-machine bootstrap (load credentials from `nebula crypt Root`, restore `~/.mf/config/` from Nebula S3 when absent, sync skills, wire agent MCP & AST hooks).
- `mf config [status|path|validate|migrate|backup|restore]` — manage secret-free YAML configs under `~/.mf/config/` and sync them to Nebula S3.
- `mf cockpit [screen]` — operator terminal menu and absorbed Cockpit tools (`crusade`, `km`, `looptab [run|now|check|status|inspect|stream|kill|service|list|register|remove|show]`, `skills [save|remove|rename|list|get|promote|sync]`, `health`, `docs`, `books`, `rec`, `l337`, `slack`, `o`, `l`, `cyclotree`, `tunnel`, `pass`, `deport`, `xl`).
- `mf r2d2 <tool>` — agent and operator tooling CLI (`ast`, `gmail`, `gcal`, `slack`, `notify`, `pass`, `tunnel`, `clippy`, `dirt`, `deport`, `idealake`, `mess`, `version`).
- `mf k2so <cmd>` — security harness (confined worktrees, shims, broker, workspace trust).
- `mf c3po` — `ryangerardwilson.com` website droid (copy management TUI and site source in `bots/c3po/site/`).
- `mf r3x [serve|reload|end|config|play|open]` — DJ music player, YouTube downloader, and Nebula S3 music sync.
- `mf l337 [mcp|harvest|dream|sync|search|remember|forget|status]` — shared cross-agent memory and stdio MCP server.

## Docs

Start at [docs/index.md](docs/index.md) for local development, architecture, deployment, operations, [OpenSpec specs](openspec/specs/), and the [C-3PO OpenAPI contract](openapi/openapi.yaml).
