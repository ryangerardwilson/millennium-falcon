# Design: Manage Alacritty and Zathura config in tesseract

## Boundaries

- `alacritty/alacritty.toml` and `zathura/zathurarc` are whole files tesseract owns and no other program writes. They hold no secrets, tokens, or `/home/<user>` paths (`alacritty.toml` uses `~` for the Omarchy theme import).
- `theme/alacritty.toml` remains the Omarchy theme's Alacritty file with its existing `window.opacity = 0.0`, `transparent_background_colors = false`, `font.size = 7`, and monochrome palette contract. The personal `alacritty/alacritty.toml` imports `~/.local/state/omarchy/current/theme/alacritty.toml` and layers personal terminal settings on top.
- Both `install.sh` (`install_owned_files`) and `tesseract apply desktop` (via embedded `Assets`) write `~/.config/alacritty/alacritty.toml` and `~/.config/zathura/zathurarc` with mode `0644`.

## Failure Behavior

- `install.sh` refuses to install if `alacritty/alacritty.toml` or `zathura/zathurarc` has uncommitted changes or if HEAD is not an ancestor of `origin/main`, matching the existing `OWNED_FILES` gate.
- `tesseract apply desktop` writes via `writeIfChanged` so identical live files are not rewritten unnecessarily, and reports any filesystem write error as a failed step in `applySteps` without blocking subsequent steps.

## Trade-offs

- Keeping both files in `OWNED_FILES` (checked by `install.sh`) and embedded in `Assets` (written by `apply desktop`) ensures checkout installs obey the clean-`origin/main` gate while `tesseract apply rig` / `post-update` hooks can also repair drifted or overwritten user configs without needing the checkout path.
