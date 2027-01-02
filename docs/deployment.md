# Deployment

Building, installing `mf` on an Omarchy workstation, and deploying the C-3PO website.

## Installing `mf` from a Clean Checkout

Every install must come from a clean commit that is an ancestor of `origin/main` with a bumped semantic version in `internal/version/version.go`:

```sh
GOWORK=off go test ./...
./install.sh from "$PWD"
```

`install.sh` builds `./cmd/mf` beside the live binary, verifies the commit and version via `mf r2d2 version check`, atomically swaps `~/.mf/bin/mf`, writes the `mf` public launcher `~/.local/bin/mf` (deferring to Omarchy's packaged `/usr/bin/grok` when installed, falling back to `~/.grok/bin/grok` only when absent), installs Quickshell/Omarchy/tmux/Chrome/Cockpit assets, and enables the `mf-*.service` and `mf-*.timer` systemd user units while retiring legacy `tesseract-*` and `c3po-snapshot` units.

## Deploying `bots/c3po/site` (`ryangerardwilson.com`)

```sh
cd bots/c3po/site
nebula run .
nebula run logs rgw
```
