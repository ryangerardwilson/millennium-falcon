# Millennium Falcon (`mf`)

Millennium Falcon (`mf`) is a bespoke Linux workstation overlay and Go monorepo for engineers shepherding multiple coding agents on top of Omarchy—unifying kernel sandboxes, AST-enforced editing boundaries, cross-agent memory, a Wayland/Quickshell HUD, an operator cockpit, and an automated daily release-notes site ([ryangerardwilson.com](https://ryangerardwilson.com)) in one binary.

## Quick start

Run the full test suite on a clean checkout:

```sh
GOWORK=off go test ./...
(cd bots/c3po/site && GOWORK=off go test ./...)
```

Bootstrap or install onto an Omarchy workstation (requires `nebula` and `OP_SERVICE_ACCOUNT_TOKEN`):

```sh
git clone https://github.com/ryangerardwilson/millennium-falcon ~/OpenSource/millennium-falcon
cd ~/OpenSource/millennium-falcon && ./install.sh from "$PWD"
```

## Usage

```sh
# Ship core & operator cockpit
mf open picker | browser | space      # Radial HUD, terminal session browser, Hyprland navigator
mf cockpit | mf cp [screen]           # Operator TUI (crusade, looptab, health, docs, km, skills)
mf powersaver on | off | status       # Toggle desktop and screensaver animations
mf fork <session> <pane> [agent]      # Fork a running agent pane into another pane or harness
mf config status | validate | backup  # Validate secret-free YAML configs and back up to Nebula S3
mf bootstrap [--quiet|--push-secrets] # Hydrate secrets, configs, skills, and agent hooks

# Shipboard bots
mf r2d2 <ast|gmail|gcal|slack|pass|tunnel|dirt|mess|notify|...>
mf k2so <agy|claude|codex|grok|fork|harness>
mf c3po [release run [--dry-run] | release timer status | editorial edit]
mf l337 <mcp|harvest|dream|sync|search|remember|forget|status>
mf r3x  [open|play|serve|reload|config]
```

## Documentation

See [`docs/index.md`](docs/index.md) for local development, architecture, deployment, operations, OpenSpec specifications, and the C-3PO OpenAPI contract.
