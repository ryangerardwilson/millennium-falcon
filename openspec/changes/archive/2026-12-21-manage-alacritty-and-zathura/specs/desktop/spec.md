## ADDED Requirements

### Requirement: apply desktop writes Alacritty and Zathura config

`tesseract apply desktop` (and therefore `tesseract apply rig`) SHALL ensure `~/.config/alacritty/alacritty.toml` matches `alacritty/alacritty.toml` and `~/.config/zathura/zathurarc` matches `zathura/zathurarc` from the embedded assets, with mode `0644`. `alacritty/alacritty.toml` SHALL import `~/.local/state/omarchy/current/theme/alacritty.toml` and set the personal TERM, OSC 52, font, window padding/decorations, and keyboard bindings without modifying `theme/alacritty.toml`. `zathura/zathurarc` SHALL keep the personal monochrome reader settings including `map = zoom in`. When a target file already matches bytes and mode, apply SHALL leave it untouched.

#### Scenario: Apply desktop restores Alacritty and Zathura config

- **GIVEN** `~/.config/alacritty/alacritty.toml` was overwritten or is missing and `~/.config/zathura/zathurarc` is missing
- **WHEN** the operator runs `tesseract apply desktop`
- **THEN** `~/.config/alacritty/alacritty.toml` MUST equal `alacritty/alacritty.toml` and import `~/.local/state/omarchy/current/theme/alacritty.toml`
- **AND** `~/.config/zathura/zathurarc` MUST equal `zathura/zathurarc` and include `map = zoom in`

#### Scenario: Matching Alacritty and Zathura files are left untouched

- **GIVEN** `~/.config/alacritty/alacritty.toml` and `~/.config/zathura/zathurarc` already match the embedded bytes and mode `0644`
- **WHEN** the operator runs `tesseract apply desktop`
- **THEN** neither file MUST be rewritten
