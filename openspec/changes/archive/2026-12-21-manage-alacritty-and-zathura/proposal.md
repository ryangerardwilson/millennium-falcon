# Manage Alacritty and Zathura config in tesseract

## Why

The personal Alacritty terminal config (`~/.config/alacritty/alacritty.toml`) and personal Zathura monochrome reader config (`~/.config/zathura/zathurarc`) are currently tracked in the home repository instead of tesseract, even though `~/.tesseract` and tesseract own desktop customizations above vanilla Omarchy. Moving both whole-file configs into the tesseract checkout and having both `install.sh` and `tesseract apply desktop` write them keeps all desktop customizations in one source of truth and restores them after Omarchy updates.

## What Changes

- Add `alacritty/alacritty.toml` (importing `~/.local/state/omarchy/current/theme/alacritty.toml` and setting TERM, OSC 52, font, padding, decorations, and keyboard bindings) and `zathura/zathurarc` (personal monochrome reader settings including `map = zoom in`) to the tesseract repository.
- Include `alacritty/alacritty.toml` and `zathura/zathurarc` in `OWNED_FILES` in `install.sh` so checkout installs gate them on a clean commit on `origin/main` and install them to `~/.config/alacritty/alacritty.toml` and `~/.config/zathura/zathurarc` with mode `0644`.
- Embed `alacritty/alacritty.toml` and `zathura/zathurarc` in the tesseract binary (`assets.go`) and have `tesseract apply desktop` (and therefore `tesseract apply rig`) write them when missing or changed.
- Leave `theme/alacritty.toml` and its opacity contract untouched.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tesseract`: add `alacritty/alacritty.toml` and `zathura/zathurarc` to the owned whole files installed by `install.sh`.
- `desktop`: add writing `~/.config/alacritty/alacritty.toml` and `~/.config/zathura/zathurarc` from the embedded config files during `tesseract apply desktop`.

## Impact

- Scope: `alacritty/alacritty.toml`, `zathura/zathurarc`, `assets.go`, `internal/assets/assets.go`, `internal/desktop/`, `install.sh`, and their tests.
- Non-goals: changing `theme/alacritty.toml` opacity/colors; altering other terminals or readers; committing, pushing, or running `install.sh` on this machine.
