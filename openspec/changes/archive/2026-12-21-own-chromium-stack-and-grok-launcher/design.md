# Design: own-chromium-stack-and-grok-launcher

## Boundaries and Ownership

- **Single source of truth**: `chromium/` in the tesseract repository owns the
  extension (`chromium/extension/`), black theme (`chromium/extension/theme/`),
  managed policy templates (`chromium/policies/managed/`), and ensure script
  (`chromium/bin/tesseract-ensure-chromium`). Runtime assets are embedded via
  `assets.go` and materialized under `~/.tesseract/app/chromium/` plus
  `~/.tesseract/bin/tesseract-ensure-chromium`.
- **Single write path for Chromium repair**: Both `install.sh` and
  `tesseract apply desktop` (via `internal/desktop/chromium.go`) materialize the
  assets and execute `~/.tesseract/bin/tesseract-ensure-chromium`. The
  `tesseract-theme` hook invokes that same script.
- **Portable extension IDs**: Unpacked Chromium extension IDs are the first 32
  hex nibbles of SHA-256 of the absolute filesystem path mapped `0-f` to `a-p`.
  `chromium/policies/managed/tesseract-extension-settings.json` stores
  `@TESSERACT_EXT_ID@` and `@TESSERACT_THEME_ID@` placeholders so git never
  holds user-specific paths or IDs. `tesseract-ensure-chromium` computes the IDs
  from the resolved extension and theme directories when installing managed
  policies.
- **Chromium flags contract**: `tesseract-ensure-chromium` guarantees:
  - `--ozone-platform=wayland`
  - `--ozone-platform-hint=wayland`
  - `--enable-features=TouchpadOverscrollHistoryNavigation,OverlayScrollbar,AcceleratedVideoDecodeLinuxGL,AcceleratedVideoDecodeLinuxZeroCopyGL,AcceleratedVideoEncoder`
  - `--load-extension=<copy-url>,<ext>,<theme>` with absolute paths
  - `--password-store=gnome-libsecret`
  - `--no-default-browser-check`
  while preserving any other durable non-comment lines already present in
  `~/.config/chromium-flags.conf` and deduplicating managed lines.
- **Privileged policy failure behavior**: `tesseract-ensure-chromium` updates
  user-level `~/.config/chromium-flags.conf` and `~/.config/chromium/Local State`
  before touching `/etc/chromium/policies/managed/`. If the policy directory is
  not writable and `sudo -n true` fails, user-level files remain valid and the
  command reports the remaining privileged policy installation step.
- **Retired `rgwos` policy cleanup**: Installing policies removes
  `color.json`, `rgwos-chromium-extension.json`, `rgwos-extension-settings.json`,
  and `rgwos-notifications.json` from the managed policy directory.
- **Single Grok CLI**: Omarchy places `~/.local/state/omarchy/agent-accounts/bin`
  first on `PATH` in login, uwsm, and interactive shells (ahead of `/usr/bin`
  and `~/.local/bin`). When `~/.grok/bin/grok` exists, tesseract writes:
  - `~/.local/bin/grok` -> `~/.grok/bin/grok`
  - `~/.local/state/omarchy/agent-accounts/bin/grok` selecting `GROK_HOME` via
    `omarchy-agent-account-home grok` when unset and directly executing
    `exec "$HOME/.grok/bin/grok" "$@"` (never `k2so grok` and never
    `/usr/bin/grok`).
  When `~/.grok/bin/grok` is absent, neither file is created or overwritten.

## Trade-offs and Risks

- Running `internal/desktop` and `install_test.go` tests on a host where
  passwordless `sudo -n` works could mutate `/etc/chromium/policies/managed/` if
  tests do not isolate `TESSERACT_CHROMIUM_POLICY_DIR`. Test harnesses in
  `internal/desktop/env_test.go` and `install_test.go` MUST redirect
  `TESSERACT_CHROMIUM_POLICY_DIR` and `TESSERACT_CHROMIUM_COPY_URL` into
  `t.TempDir()` (and `install_test.go` defaults `TESSERACT_INSTALL_CHROMIUM=0`
  except in dedicated Chromium install tests).
- `internal/desktop` imports `internal/assets` to write embedded Chromium assets
  during `apply desktop`; `architecture_test.go` is updated to allow this
  inward dependency (`internal/assets` imports only root `""`).
