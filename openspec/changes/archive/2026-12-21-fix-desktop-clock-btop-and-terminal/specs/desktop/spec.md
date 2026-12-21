## MODIFIED Requirements

### Requirement: The desktop rig lives in the tesseract home

`tesseract snapshot rig` SHALL copy `~/.config/hypr` into `~/.tesseract/rig/hypr`, skipping backup files, and SHALL replace the home directory with `@HOME@`. It SHALL copy `~/.config/omarchy/shell.json` into `~/.tesseract/rig/omarchy/shell.json`, renaming `ryan.clock`, `ryan.notify`, `ryan.workspace`, `ryan.activity`, `ryan.meters`, `ryan.bluetooth`, and `ryan.network` to the matching `tesseract` ids, and SHALL strip any `click` setting from `tesseract.clock`. A plugin that is not one of those widgets SHALL be copied to `~/.tesseract/plugins/<id>` and listed in `~/.tesseract/config/plugins.json`.

`tesseract apply rig` SHALL write the rig back to `~/.config`, expanding `@HOME@` and stripping any `click` setting from `tesseract.clock` in `~/.config/omarchy/shell.json`. It SHALL install `tesseract.clock`, `tesseract.notify`, `tesseract.bluetooth`, and `tesseract.network` under `~/.config/omarchy/plugins`, and the three bar widgets under `~/.config/omarchy/bar/modules`. It SHALL install each plugin listed in `plugins.json` from `~/.tesseract/plugins`. It SHALL then apply the desktop record, reload Hyprland (verifying `hyprctl configerrors`) when the rig changed `~/.config/hypr` and `apply desktop` did not already reload it, and restart the Omarchy shell. Left-clicking the `tesseract.clock` widget SHALL do nothing; right-clicking SHALL cycle the clock format and middle-clicking SHALL open the timezone menu.

The post-update, theme-set, and font-set hooks SHALL run `tesseract apply rig`.

#### Scenario: Apply writes the rig keymap

- **GIVEN** `~/.tesseract/rig/hypr/bindings.lua` contains `@HOME@/.config/hypr/open-tui-popup.sh`
- **WHEN** the operator runs `tesseract apply rig`
- **THEN** `~/.config/hypr/bindings.lua` MUST contain that path with the home directory expanded

#### Scenario: The clock is the tesseract widget

- **GIVEN** a rig whose `shell.json` names `tesseract.clock`
- **WHEN** the operator runs `tesseract apply rig`
- **THEN** `~/.config/omarchy/plugins/tesseract.clock/manifest.json` MUST exist
- **AND** `shell.json` MUST name `tesseract.clock`

#### Scenario: The clock ignores left click

- **GIVEN** a live or saved `shell.json` whose clock entry carries a `click` command
- **WHEN** the operator runs `tesseract snapshot rig` or `tesseract apply rig`
- **THEN** `shell.json` MUST omit any `click` setting on `tesseract.clock`
- **AND** `tesseract.clock`'s `BarWidget.qml` MUST NOT run a command on left click

#### Scenario: Apply restarts the shell

- **GIVEN** a saved desktop rig
- **WHEN** the operator runs `tesseract apply rig`
- **THEN** the Omarchy shell MUST be restarted

#### Scenario: Apply reloads Hyprland when rig Hyprland files change

- **GIVEN** a saved desktop rig whose `hyprland.lua` already holds the tesseract guard line and differs from `~/.config/hypr/hyprland.lua`
- **WHEN** the operator runs `tesseract apply rig`
- **THEN** Hyprland MUST be reloaded through `omarchy restart hyprctl` and checked with `hyprctl configerrors`

## ADDED Requirements

### Requirement: apply desktop points btop at the current Omarchy theme

`tesseract apply desktop` (and therefore `tesseract apply rig`) SHALL ensure `~/.config/btop/themes/current.theme` is a symlink to `~/.local/state/omarchy/current/theme/btop.theme` and SHALL ensure `~/.config/btop/btop.conf` sets `color_theme = "current"` while leaving every other line of `btop.conf` intact. When `btop.conf` does not exist, it SHALL create it with `color_theme = "current"`. When either the symlink or `btop.conf` changes, it SHALL signal running `btop` through `omarchy-restart-btop`.

#### Scenario: Default btop theme is switched to current

- **GIVEN** `~/.config/btop/btop.conf` contains `color_theme = "Default"` alongside other settings such as `theme_background = true` and `update_ms = 2000`
- **WHEN** the operator runs `tesseract apply desktop`
- **THEN** `~/.config/btop/btop.conf` MUST contain `color_theme = "current"`
- **AND** `theme_background = true`, `update_ms = 2000`, and all other lines MUST remain unchanged
- **AND** `~/.config/btop/themes/current.theme` MUST link to `~/.local/state/omarchy/current/theme/btop.theme`

#### Scenario: Matching btop config is left untouched

- **GIVEN** `~/.config/btop/btop.conf` already sets `color_theme = "current"` and `~/.config/btop/themes/current.theme` already links to `~/.local/state/omarchy/current/theme/btop.theme`
- **WHEN** the operator runs `tesseract apply desktop`
- **THEN** `btop.conf` MUST NOT be rewritten and `omarchy-restart-btop` MUST NOT run
