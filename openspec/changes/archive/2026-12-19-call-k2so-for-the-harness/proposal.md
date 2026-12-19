# Call k2so for the harness

## Why
tesseract still opens peers, grants links, and forks through `c3po harness` and `c3po fork`. Those commands now live on k2so.

## What
- Peer, link, and status calls go to `k2so harness`.
- `tesseract fork` execs `k2so fork`.
- `K2SO_BIN` overrides the binary. `C3PO_BIN` is no longer read.
- The version becomes 4.0.0, because the old c3po calls used to succeed.

## Non-goals
- Changing tmux layout, snapshots, or the desktop.
- Renaming `C3PO_SESSION`.

## Capabilities
- `managed-sessions`

## Migration
Install k2so before tesseract. Peer commands need `k2so` on PATH.
