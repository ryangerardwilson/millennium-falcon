## MODIFIED Requirements

### Requirement: Tesseract owns the Chromium extension, flags, policies, and ensure script

Tesseract SHALL own the browser extension `tesseract-chromium-extension`, its managed policy templates (`tesseract-chromium-extension.json`, `tesseract-extension-settings.json`, `tesseract-notifications.json`, `tesseract-password-manager.json`), and its executable ensure script `tesseract-ensure-chromium`, targeting **Google Chrome**. Tesseract SHALL NOT ship or load a companion browser theme extension (`extension/theme`), letting Omarchy's managed `BrowserThemeColor` policy (`color.json`) style the Chrome frame without triggering `DISABLE_BLOCKED_BY_POLICY`.

`install.sh` and `tesseract apply desktop` (and therefore `tesseract apply rig`) SHALL materialize the extension and policy templates under `~/.tesseract/app/chromium/`, remove any leftover `~/.tesseract/app/chromium/extension/theme` directory, and install the executable ensure script at `~/.tesseract/bin/tesseract-ensure-chromium`, then run that ensure script to repair the live Google Chrome setup.

`tesseract-ensure-chromium` SHALL:
- Write `~/.config/chrome-flags.conf` with `--ozone-platform=wayland`, `--ozone-platform-hint=wayland`, `--enable-features=TouchpadOverscrollHistoryNavigation,OverlayScrollbar,AcceleratedVideoDecodeLinuxGL,AcceleratedVideoDecodeLinuxZeroCopyGL,AcceleratedVideoEncoder`, `--password-store=gnome-libsecret`, `--no-default-browser-check`, `--no-first-run`, `--user-data-dir=<home>/.config/google-chrome-cdp`, and `--remote-debugging-port=9222`, omitting `--load-extension` (stripping any stale `--load-extension=`, `--user-data-dir=`, or `--remote-debugging-port=` lines and never writing a leading `~` or companion theme extension), while preserving other non-comment durable flags already present.
- Generate a persistent local RSA-2048 signing key at `~/.tesseract/app/chromium/crx/extension.pem` (`0600`) when absent (reusing it on subsequent runs so the extension ID stays stable), pack `~/.tesseract/app/chromium/extension/` into a signed CRX3 at `~/.tesseract/app/chromium/crx/tesseract-extension.crx` (`0644`), and write `~/.tesseract/app/chromium/crx/updates.xml` (`0644`) with the derived CRX3 extension ID and manifest version.
- Render `tesseract-extension-settings.json` with `PolicyDictionaryMultipleSourceMergeList: ["ExtensionSettings"]`, `ExtensionSettings.<ext_id>` set to `installation_mode: "force_installed"` and `update_url: "file://<updates_xml>"`, and `ExtensionSettings.aeblfdkhhhdcdjpifhhbdiojplfjncoa` (1Password) set to `installation_mode: "force_installed"` and `update_url: "https://clients2.google.com/service/update2/crx"`.
- Install `tesseract-password-manager.json` with `PasswordManagerEnabled: false`, `PasswordManagerPasskeysEnabled: false`, `PasswordLeakDetectionEnabled: false`, `PasswordSharingEnabled: false`, and `SyncTypesListDisabled: ["passwords"]` so Chrome's built-in password manager and Google Account password/passkey sync remain disabled in favor of 1Password.
- Install all managed policy files into `/etc/opt/chrome/policies/managed/` (using passwordless `sudo -n` with `root:root` ownership and mode `0644` when needed), preserve `/etc/opt/chrome/policies/managed/color.json`, `omarchy.json`, and `omarchy-extensions.json` when present, and remove retired `rgwos-chromium-extension.json`, `rgwos-extension-settings.json`, and `rgwos-notifications.json` when present.
- Update user-level files (`chrome-flags.conf`, CRX3, and `updates.xml`) before touching `/etc/opt/chrome/policies/managed/`, and when the policy directory is not writable without interactive root, leave user-level files updated and report the remaining privileged step.

`theme/hooks/tesseract-theme` SHALL invoke `~/.tesseract/bin/tesseract-ensure-chromium` when theme `tesseract` is set and MUST NOT invoke `~/.local/bin/rgwos-ensure-chromium`.

The keyboard extension MUST keep Manifest V3 keyboard commands (`Alt+t`, `Alt+w`, `Alt+h`, `Alt+l`), content mappings (`j`, `k`, `Ctrl+i`, `Ctrl+m`, `Alt+s`, `Alt+n`, `Alt+p`, leaving plain `w` and editable fields alone), `<all_urls>` content script matching compatible with Google Chrome (no `chrome://` content script match schemes), and a pure black `#000000` new tab override (`chrome_url_overrides.newtab` -> `src/newtab.html`).

`hypr/launch-chromium-devtools.sh`, `desktop/quickshell/omarchy-launcher/tabs.sh`, and `tesseract slack` SHALL default to `/usr/bin/google-chrome-stable` (`pgrep -x chrome` and `google-chrome` Hyprland window class, while keeping `chromium` focus/handoff compatibility).

#### Scenario: Apply desktop repairs flags, Local State, and managed policies

- **GIVEN** `~/.config/chrome-flags.conf` was rewritten by Omarchy with a `--load-extension` line and a custom durable flag, `/etc/opt/chrome/policies/managed/color.json`, `omarchy-extensions.json`, and retired `rgwos-*.json` policies exist, and a stale `~/.tesseract/app/chromium/extension/theme` directory exists
- **WHEN** `tesseract apply desktop` runs
- **THEN** `~/.tesseract/app/chromium/extension/manifest.json` MUST name `tesseract-chromium-extension` without `chrome://` content script match schemes and declare `chrome_url_overrides.newtab`
- **AND** `~/.tesseract/app/chromium/extension/theme` MUST be absent
- **AND** `~/.tesseract/bin/tesseract-ensure-chromium` MUST be executable
- **AND** `~/.config/chrome-flags.conf` MUST hold Wayland ozone flags, `OverlayScrollbar` and accelerated video features, `--password-store=gnome-libsecret`, `--no-default-browser-check`, `--no-first-run`, `--user-data-dir=<home>/.config/google-chrome-cdp`, `--remote-debugging-port=9222`, and the preserved custom flag, with no `--load-extension` line
- **AND** `~/.tesseract/app/chromium/crx/tesseract-extension.crx` MUST be a valid CRX3 archive signed by `~/.tesseract/app/chromium/crx/extension.pem`, and `~/.tesseract/app/chromium/crx/updates.xml` MUST reference that CRX3 and extension ID
- **AND** managed policy files `tesseract-chromium-extension.json`, `tesseract-extension-settings.json` (merging `ExtensionSettings` with the computed CRX3 extension ID, `updates.xml` `file://` URL, and 1Password `aeblfdkhhhdcdjpifhhbdiojplfjncoa` force-install), `tesseract-notifications.json`, and `tesseract-password-manager.json` (disabling Chrome's built-in password manager, passkeys, leak detection, password sharing, and `passwords` sync) MUST be installed
- **AND** `/etc/opt/chrome/policies/managed/color.json` and `omarchy-extensions.json` MUST be preserved while retired `rgwos-*.json` policy files MUST be absent

#### Scenario: Theme hook calls tesseract ensure path

- **GIVEN** `theme/hooks/tesseract-theme` is installed
- **WHEN** the hook runs for theme `tesseract`
- **THEN** it MUST invoke `~/.tesseract/bin/tesseract-ensure-chromium`
- **AND** it MUST NOT invoke `~/.local/bin/rgwos-ensure-chromium`

#### Scenario: Unwritable policy directory still updates user files

- **GIVEN** the managed policy directory is not writable and passwordless sudo is unavailable
- **WHEN** `tesseract-ensure-chromium` runs
- **THEN** `~/.config/chrome-flags.conf`, `~/.tesseract/app/chromium/crx/tesseract-extension.crx`, and `~/.tesseract/app/chromium/crx/updates.xml` MUST be updated
- **AND** stderr MUST report that the managed policy directory could not be written
