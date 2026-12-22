# Design: Chrome CDP User Data Dir

- Placing `--user-data-dir=<home>/.config/google-chrome-cdp` and `--remote-debugging-port=9222` in `~/.config/chrome-flags.conf` ensures all `/usr/bin/google-chrome-stable` invocations share a single profile and expose CDP on `127.0.0.1:9222` (verified on `google-chrome 158.0.8127.107-1`).
- `/usr/bin/google-chrome-stable` passes `$CHROME_USER_FLAGS` before `"$@"`, and Chrome's `CommandLine` uses the last flag value when a switch repeats, so isolated tools passing `--user-data-dir=... --remote-debugging-port=18800` continue to stay isolated.
- `tesseract-ensure-chromium` supports `TESSERACT_CHROMIUM_USER_DATA_DIR` for override in tests and defaults to `$HOME_DIR/.config/google-chrome-cdp`.
