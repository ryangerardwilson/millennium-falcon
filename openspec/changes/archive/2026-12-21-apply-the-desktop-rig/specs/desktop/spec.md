## ADDED Requirements

### Requirement: The desktop rig lives in the tesseract home

`tesseract snapshot rig` SHALL copy `~/.config/hypr` into `~/.tesseract/rig/hypr`, skipping backup files, and SHALL replace the home directory with `@HOME@`. It SHALL copy `~/.config/omarchy/shell.json` into `~/.tesseract/rig/omarchy/shell.json`, renaming `ryan.clock`, `ryan.notify`, `ryan.workspace`, `ryan.activity`, `ryan.meters`, `ryan.bluetooth`, and `ryan.network` to the matching `tesseract` ids. A plugin that is not one of those widgets SHALL be copied to `~/.tesseract/plugins/<id>` and listed in `~/.tesseract/config/plugins.json`.

`tesseract apply rig` SHALL write the rig back to `~/.config`, expanding `@HOME@`. It SHALL install `tesseract.clock`, `tesseract.notify`, `tesseract.bluetooth`, and `tesseract.network` under `~/.config/omarchy/plugins`, and the three bar widgets under `~/.config/omarchy/bar/modules`. It SHALL install each plugin listed in `plugins.json` from `~/.tesseract/plugins`. It SHALL then apply the desktop record. The `tesseract.clock` widget SHALL run the bar entry's `click` setting on left click.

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

## MODIFIED Requirements

### Requirement: The desktop record is its own database

Tesseract SHALL keep the desktop record in the sqlite database `tesseract-desktop` at `$XDG_RUNTIME_DIR/tesseract-desktop/tesseract-desktop.sqlite`, backed up to `s3://backups/tesseract-desktop.sqlite`. The record MUST be separate from the session database `tesseract.sqlite`. It SHALL hold the tables `desktop_setting` (the theme, font, background, and optional theme install source) and `shell_plugin` (id and source). It MUST NOT hold Hyprland binds or layer rules or the keyd config: those are whole files tesseract owns, and the rig under `~/.tesseract` holds them. Opening a record that still holds the `hypr_override` table or a `keyd_config` setting SHALL drop them and publish the file. The record is the source of truth for the look and the plugins.

#### Scenario: The record lives beside the session database

- **GIVEN** `XDG_RUNTIME_DIR` is set
- **WHEN** a desktop command writes the record
- **THEN** it MUST write `$XDG_RUNTIME_DIR/tesseract-desktop/tesseract-desktop.sqlite`
- **AND** it MUST NOT open the session database `tesseract.sqlite`

#### Scenario: An older record loses the moved rows

- **GIVEN** a record with a plugin, a `hypr_override` table holding a bind, and a `keyd_config` setting
- **WHEN** the operator runs `tesseract list desktop`
- **THEN** it MUST print only the plugin
- **AND** the `hypr_override` table MUST be gone and the file MUST be put to s3

### Requirement: apply desktop installs the Omarchy hooks

Tesseract SHALL ship one hook script in its repository that runs `tesseract apply rig`. `tesseract apply desktop` SHALL install it with `omarchy hook install <type> <file>` for the `post-update`, `theme-set`, and `font-set` hook types, only when the installed copy under `~/.config/omarchy/hooks/<type>.d/` is missing or differs. No hook SHALL snapshot the menu into the record or call `snapshot desktop`.

#### Scenario: Hooks are installed once

- **GIVEN** no tesseract hook is installed
- **WHEN** the operator runs `tesseract apply desktop` twice
- **THEN** `omarchy hook install` MUST run once for each of `post-update`, `theme-set`, and `font-set`
- **AND** each installed copy MUST equal the shipped script

### Requirement: An Omarchy update reapplies the record

The `post-update` hook SHALL run `tesseract apply rig`, so `omarchy update`, which runs `omarchy-hook post-update`, puts the machine back to the rig and then the record.

#### Scenario: The update hook applies

- **GIVEN** the hook is installed and tesseract is not applying
- **WHEN** Omarchy runs the hook
- **THEN** it MUST run `tesseract apply rig`

### Requirement: A menu change is set back to the row

The `theme-set` and `font-set` hooks SHALL run `tesseract apply rig`, so a theme or font picked in Omarchy's menu is set back to the recorded row. The hook MUST exit 0 at once when `TESSERACT_DESKTOP_APPLYING` is set or the applying lock file exists.

#### Scenario: The menu picks another theme

- **GIVEN** the record holds theme `nord` and the hooks are installed
- **WHEN** Omarchy's menu runs `omarchy theme set tokyo-night`
- **THEN** the hook MUST run `tesseract apply rig` once
- **AND** that apply MUST set the live theme back to `nord`

#### Scenario: Apply does not chase its own write

- **GIVEN** the hooks are installed
- **WHEN** `tesseract apply desktop` or `tesseract set font` runs an Omarchy command that fires a hook
- **THEN** the hook MUST exit 0 without running tesseract
