# Proposal: Enable Chrome CDP via non-default user-data-dir

## Why
Google Chrome 136+ ignores `--remote-debugging-port=9222` when launched with its default `~/.config/google-chrome` data directory, leaving `omarchy-launcher/tabs.sh` unable to list or switch tabs.

## What Changes
- Update `tesseract-ensure-chromium` to write `--user-data-dir=<home>/.config/google-chrome-cdp` and `--remote-debugging-port=9222` into `~/.config/chrome-flags.conf` (stripping duplicates on rewrite) so every Google Chrome launch (Super+B, prewarm, Slack, `xdg-open`, `tabs.sh`) shares one non-default profile with CDP enabled on port 9222, while isolated launchers passing explicit trailing `--user-data-dir`/`--remote-debugging-port` flags (e.g. OpenClaw) still override via Chrome's last-flag-wins behavior.
- Update tests in `internal/desktop/chromium_test.go` and `install_test.go`.
