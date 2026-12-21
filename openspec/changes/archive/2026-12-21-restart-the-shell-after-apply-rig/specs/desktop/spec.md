## MODIFIED Requirements

### Requirement: The desktop rig lives in the tesseract home

`tesseract snapshot rig` SHALL copy `~/.config/hypr` into `~/.tesseract/rig/hypr`, skipping backup files, and SHALL replace the home directory with `@HOME@`. It SHALL copy `~/.config/omarchy/shell.json` into `~/.tesseract/rig/omarchy/shell.json`, renaming `ryan.clock`, `ryan.notify`, `ryan.workspace`, `ryan.activity`, `ryan.meters`, `ryan.bluetooth`, and `ryan.network` to the matching `tesseract` ids. A plugin that is not one of those widgets SHALL be copied to `~/.tesseract/plugins/<id>` and listed in `~/.tesseract/config/plugins.json`.

`tesseract apply rig` SHALL write the rig back to `~/.config`, expanding `@HOME@`. It SHALL install `tesseract.clock`, `tesseract.notify`, `tesseract.bluetooth`, and `tesseract.network` under `~/.config/omarchy/plugins`, and the three bar widgets under `~/.config/omarchy/bar/modules`. It SHALL install each plugin listed in `plugins.json` from `~/.tesseract/plugins`. It SHALL then apply the desktop record and restart the Omarchy shell. The `tesseract.clock` widget SHALL run the bar entry's `click` setting on left click.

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

#### Scenario: Apply restarts the shell

- **GIVEN** a saved desktop rig
- **WHEN** the operator runs `tesseract apply rig`
- **THEN** the Omarchy shell MUST be restarted
