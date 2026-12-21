## ADDED Requirements

### Requirement: Tesseract owns the Chromium extension, flags, policies, and ensure script

Tesseract SHALL own the renamed Chromium extension `tesseract-chromium-extension`, its companion theme extension `tesseract-chromium-extension Black Theme`, its managed policy templates (`tesseract-chromium-extension.json`, `tesseract-extension-settings.json`, `tesseract-notifications.json`), and its executable ensure script `tesseract-ensure-chromium`.

`install.sh` and `tesseract apply desktop` (and therefore `tesseract apply rig`) SHALL materialize the extension, companion theme, and policy templates under `~/.tesseract/app/chromium/` and install the executable ensure script at `~/.tesseract/bin/tesseract-ensure-chromium`, then run that ensure script to repair the live Chromium setup.

`tesseract-ensure-chromium` SHALL:
- Write `~/.config/chromium-flags.conf` with `--ozone-platform=wayland`, `--ozone-platform-hint=wayland`, `--enable-features=TouchpadOverscrollHistoryNavigation,OverlayScrollbar,AcceleratedVideoDecodeLinuxGL,AcceleratedVideoDecodeLinuxZeroCopyGL,AcceleratedVideoEncoder`, `--load-extension=<copy-url>,<ext>,<theme>` using absolute paths (never a leading `~`), `--password-store=gnome-libsecret`, and `--no-default-browser-check`, while preserving other non-comment durable flags already present.
- Ensure `extensions-on-chrome-urls` is present in `browser.enabled_labs_experiments` inside `~/.config/chromium/Local State`.
- Render `tesseract-extension-settings.json` with the Chromium unpacked extension IDs derived from the resolved extension and theme directories, install all managed policy files into `/etc/chromium/policies/managed/` (using passwordless `sudo -n` when needed), and remove `/etc/chromium/policies/managed/color.json` and retired `rgwos-chromium-extension.json`, `rgwos-extension-settings.json`, and `rgwos-notifications.json` when present.
- Update user-level files before touching `/etc/chromium/policies/managed/`, and when the policy directory is not writable without interactive root, leave user-level files updated and report the remaining privileged step.

`theme/hooks/tesseract-theme` SHALL invoke `~/.tesseract/bin/tesseract-ensure-chromium` when theme `tesseract` is set and MUST NOT invoke `~/.local/bin/rgwos-ensure-chromium`.

The keyboard extension MUST keep Manifest V3 keyboard commands (`Alt+t`, `Alt+w`, `Alt+h`, `Alt+l`), content mappings (`j`, `k`, `Ctrl+i`, `Ctrl+m`, `Alt+s`, `Ctrl+n`, `Ctrl+p`, leaving plain `w` and editable fields alone), and the non-interactive pure black page layer (`id="tesseract-chromium-extension-black-layer"`) on `chrome://` pages only.

#### Scenario: Apply desktop repairs flags, Local State, and managed policies

- **GIVEN** `~/.config/chromium-flags.conf` was rewritten by Omarchy with a tilde `--load-extension` path and missing tesseract paths, and `/etc/chromium/policies/managed/color.json` plus retired `rgwos-*.json` policies exist
- **WHEN** `tesseract apply desktop` runs
- **THEN** `~/.tesseract/app/chromium/extension/manifest.json` MUST name `tesseract-chromium-extension`
- **AND** `~/.tesseract/app/chromium/extension/theme/manifest.json` MUST name `tesseract-chromium-extension Black Theme`
- **AND** `~/.tesseract/bin/tesseract-ensure-chromium` MUST be executable
- **AND** `~/.config/chromium-flags.conf` MUST hold Wayland ozone flags, `OverlayScrollbar` and accelerated video features, `--password-store=gnome-libsecret`, `--no-default-browser-check`, and absolute `--load-extension` paths for `copy-url`, `~/.tesseract/app/chromium/extension`, and `~/.tesseract/app/chromium/extension/theme`
- **AND** `~/.config/chromium/Local State` MUST enable `extensions-on-chrome-urls`
- **AND** managed policy files `tesseract-chromium-extension.json`, `tesseract-extension-settings.json` (with the computed extension and theme IDs), and `tesseract-notifications.json` MUST be installed
- **AND** `color.json` and retired `rgwos-*.json` policy files MUST be absent

#### Scenario: Theme hook calls tesseract ensure path

- **GIVEN** `theme/hooks/tesseract-theme` is installed
- **WHEN** the hook runs for theme `tesseract`
- **THEN** it MUST invoke `~/.tesseract/bin/tesseract-ensure-chromium`
- **AND** it MUST NOT invoke `~/.local/bin/rgwos-ensure-chromium`

#### Scenario: Unwritable policy directory still updates user files

- **GIVEN** the managed policy directory is not writable and passwordless sudo is unavailable
- **WHEN** `tesseract-ensure-chromium` runs
- **THEN** `~/.config/chromium-flags.conf` and `~/.config/chromium/Local State` MUST be updated
- **AND** stderr MUST report that the managed policy directory could not be written
