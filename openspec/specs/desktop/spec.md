# desktop Specification

## Purpose
Define the desktop record: the theme, font, background, and shell plugins the operator configures through tesseract. The record is the source of truth for them, and tesseract performs each change through the Omarchy CLI. Hyprland binds and layer rules and the keyd config are whole files tesseract owns; git holds them, not the record.
## Requirements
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

### Requirement: The record is published after a write

After a write that leaves at least one row in the record, tesseract SHALL put the file to `s3://backups/tesseract-desktop.sqlite`. A failed put MUST be reported on stderr and MUST NOT roll back the local write. An empty record MUST NOT be published. When `SQLX_ROOT` is set, the record SHALL live under `$SQLX_ROOT/data` and s3 MUST NOT be called.

#### Scenario: A failed put keeps the write

- **GIVEN** s3 refuses the put
- **WHEN** a desktop command writes a row
- **THEN** the command MUST succeed
- **AND** stderr MUST name the failed put
- **AND** the row MUST remain in the local record

#### Scenario: An empty record is not published

- **GIVEN** the record has no rows
- **WHEN** the operator runs `tesseract list desktop`
- **THEN** tesseract MUST NOT put the file to s3

#### Scenario: SQLX_ROOT skips s3

- **GIVEN** `SQLX_ROOT` is set
- **WHEN** a desktop command writes a row
- **THEN** the record MUST be `$SQLX_ROOT/data/tesseract-desktop.sqlite`
- **AND** s3 MUST NOT be called

### Requirement: A missing record is fetched from s3

When the local record file is missing, tesseract SHALL run `s3 get s3://backups/tesseract-desktop.sqlite` before it opens the record. When s3 answers not found, tesseract SHALL create a fresh record. Any other get error MUST fail the command without creating a file.

#### Scenario: The record comes back from s3

- **GIVEN** the local record is missing and s3 holds a record
- **WHEN** the operator runs `tesseract list desktop`
- **THEN** it MUST print the rows s3 held

#### Scenario: Another get error creates nothing

- **GIVEN** the local record is missing and `s3 get` fails with an error other than not found
- **WHEN** a desktop command opens the record
- **THEN** the command MUST fail with that error
- **AND** no record file MUST exist afterward

### Requirement: list desktop prints the record

`tesseract list desktop` SHALL print every row of the record, one tab-separated line per row: `setting`, the name, and the value for each setting, then `plugin` with the id and source. Desktop commands MUST NOT prepare or touch tmux.

#### Scenario: An empty record prints nothing

- **GIVEN** the record has no rows
- **WHEN** the operator runs `tesseract list desktop`
- **THEN** it MUST print nothing and exit 0
- **AND** it MUST NOT run tmux

### Requirement: snapshot desktop bootstraps the look

`tesseract snapshot desktop` SHALL read the live theme from `~/.local/state/omarchy/current/theme.name`, the live font from `omarchy font current`, and the live background from the resolved link `~/.local/state/omarchy/current/background`, and SHALL write those three into the record. A value it cannot read MUST fail the command before the record is written. A changed theme MUST clear the recorded theme install source. It is the bootstrap command. No hook SHALL call it.

#### Scenario: The live look becomes the record

- **GIVEN** Omarchy shows theme `tokyo-night`, font `JetBrainsMono Nerd Font`, and a background image
- **WHEN** the operator runs `tesseract snapshot desktop`
- **THEN** `tesseract list desktop` MUST print those three settings

#### Scenario: An unreadable value writes nothing

- **GIVEN** `omarchy font current` prints nothing
- **WHEN** the operator runs `tesseract snapshot desktop`
- **THEN** the command MUST fail
- **AND** the record MUST NOT be written

### Requirement: apply desktop marks its own writes

Apply SHALL set `TESSERACT_DESKTOP_APPLYING=1` on every Omarchy child and SHALL hold the lock file `$XDG_RUNTIME_DIR/tesseract-desktop/applying` for its whole run. A lock held by a live process MUST fail the command. A lock whose process is gone SHALL be taken over. Apply MUST remove the lock when it returns.

#### Scenario: The reload runs under the lock

- **WHEN** the operator runs `tesseract apply desktop`
- **THEN** `omarchy restart hyprctl` MUST run with `TESSERACT_DESKTOP_APPLYING=1` while the lock exists
- **AND** the lock MUST be gone afterward

#### Scenario: A second apply waits its turn

- **GIVEN** a live process holds the lock
- **WHEN** the operator runs `tesseract apply desktop`
- **THEN** the command MUST fail without changing any file

### Requirement: apply desktop needs the record first

Apply SHALL open the record before it changes anything. When the local record is missing and `s3 get` fails for a reason other than not found, apply MUST fail and MUST leave an existing `tesseract.lua` in place.

#### Scenario: An unreachable record changes nothing

- **GIVEN** an existing `tesseract.lua`, no local record, and an s3 get that fails
- **WHEN** the operator runs `tesseract apply desktop`
- **THEN** the command MUST fail
- **AND** `tesseract.lua` MUST be unchanged and Omarchy MUST NOT run

### Requirement: The look is set through Omarchy and then recorded

`tesseract set theme <id>` SHALL run `omarchy theme set <id>`, `tesseract set font <name>` SHALL run `omarchy font set <name>`, and `tesseract set background <path>` SHALL run `omarchy theme bg set <path>`. Each SHALL write its row only after the Omarchy command exits 0, and a failed command MUST write nothing. The theme row SHALL hold the id Omarchy stores. The background row SHALL hold the resolved absolute path. `set` SHALL carry `TESSERACT_DESKTOP_APPLYING=1` on the Omarchy child.

#### Scenario: A refused theme is not recorded

- **GIVEN** `omarchy theme set` exits 1
- **WHEN** the operator runs `tesseract set theme "Tokyo Night"`
- **THEN** the command MUST fail
- **AND** the record MUST hold no theme

#### Scenario: A theme is recorded as Omarchy names it

- **WHEN** the operator runs `tesseract set theme "Tokyo Night"` and Omarchy succeeds
- **THEN** the record MUST hold theme `tokyo-night`

### Requirement: A theme can record where it installs from

`tesseract set theme <id> --from <git-url>` SHALL record the URL as the theme install source. When `omarchy theme dir <id>` names a directory that does not exist, it SHALL run `omarchy theme install <git-url>` first, and SHALL run `omarchy theme set <id>` only when the live theme still differs. A `--from` that is not a git URL MUST be refused. Setting another theme without `--from` SHALL clear the source.

#### Scenario: A missing theme is installed from its source

- **GIVEN** theme `ember` is not installed
- **WHEN** the operator runs `tesseract set theme ember --from https://github.com/example/omarchy-ember-theme.git`
- **THEN** tesseract MUST run `omarchy theme install` with that URL
- **AND** the record MUST hold theme `ember` and that source

### Requirement: apply desktop puts the look back

Apply SHALL compare the live theme, font, and background with their rows, in that order, and SHALL run `omarchy theme set`, `omarchy font set`, or `omarchy theme bg set` only for a value that differs. A value with no row MUST be left alone. A desktop that matches the record MUST NOT run any of those commands.

#### Scenario: Nothing changed

- **GIVEN** the live look matches the record
- **WHEN** `tesseract apply desktop` runs
- **THEN** it MUST NOT run `omarchy theme set`, `omarchy font set`, or `omarchy theme bg set`

#### Scenario: The menu changed the theme

- **GIVEN** the record holds theme `nord` and a background, and the menu switched to `tokyo-night` with its own background
- **WHEN** `tesseract apply desktop` runs
- **THEN** it MUST run `omarchy theme set nord` and then `omarchy theme bg set` with the recorded background
- **AND** it MUST NOT run `omarchy font set`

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

### Requirement: Shell plugins are registered with their source

`tesseract register plugin <id> <source>` SHALL write a `shell_plugin` row with the id and the source the operator passes, a git URL or a local path. A local path SHALL be stored absolute. A registration without a source MUST be refused. `tesseract unregister plugin <id>` SHALL remove the row and MUST fail when the record has none. Neither SHALL run Omarchy.

#### Scenario: A plugin is recorded

- **WHEN** the operator runs `tesseract register plugin acme.weather https://github.com/acme/omarchy-weather.git`
- **THEN** `tesseract list desktop` MUST print the plugin with that source

### Requirement: apply desktop enables plugins through Omarchy

Apply SHALL read `omarchy plugin list --json`. A recorded plugin Omarchy lists as disabled SHALL be enabled with `omarchy plugin enable <id>`. A recorded plugin Omarchy does not list SHALL be added from its git URL with `omarchy plugin add <git-url> --enable --yes`, and MUST be listed afterward. A plugin already enabled MUST be left alone. A plugin with a local path source that Omarchy does not list MUST be reported as an error. Tesseract MUST NOT clone, copy, or modify a plugin checkout. A failing plugin MUST NOT stop the other plugins or the Hyprland step.

#### Scenario: Enable and add

- **GIVEN** `acme.clock` is listed and disabled, `acme.radio` is listed and enabled, and `acme.weather` is not listed and has a git URL
- **WHEN** `tesseract apply desktop` runs
- **THEN** it MUST run `omarchy plugin enable acme.clock` and `omarchy plugin add <url> --enable --yes` for `acme.weather`
- **AND** it MUST NOT run Omarchy for `acme.radio`

#### Scenario: A local plugin Omarchy does not know

- **GIVEN** `acme.clock` is recorded from a local path and Omarchy does not list it
- **WHEN** `tesseract apply desktop` runs
- **THEN** the command MUST fail and name `acme.clock`
- **AND** `hyprland.lua` MUST still end with the guard line

### Requirement: restore desktop rebuilds a new machine in order

`tesseract restore desktop` SHALL open the record, fetching it from s3 when the local file is missing, and SHALL then run, in this order: the theme (install from the recorded source with `omarchy theme install` when `omarchy theme dir` names a missing directory, then `omarchy theme set` when the live theme still differs), the font, the background, the plugins, the Hyprland guard line and its reload, and last `km apply` from the working directory's tesseract checkout. When the theme directory already exists, `omarchy theme set` SHALL be enough. Restore MUST NOT restore secrets, the session sqlite, compositor state, windows, workspaces, `monitors.lua`, Omarchy toggles, plugin or theme source bytes, image bytes, `apps.json`, `tesseract.lua`, or a keyd config.

#### Scenario: A new machine comes back

- **GIVEN** a record with a theme and its source, a font, a background, and a plugin, a machine with none of them, and a working directory that is a tesseract checkout on `origin/main`
- **WHEN** the operator runs `tesseract restore desktop`
- **THEN** it MUST run `omarchy theme install`, `omarchy font set`, `omarchy theme bg set`, `omarchy plugin add`, and `omarchy restart hyprctl` in that order
- **AND** it MUST run `km apply` of the checkout's `keyd/keyd.config` after all of them

#### Scenario: An installed theme is only set

- **GIVEN** the recorded theme's directory exists
- **WHEN** the operator runs `tesseract restore desktop`
- **THEN** it MUST run `omarchy theme set` and MUST NOT run `omarchy theme install`

### Requirement: restore desktop stops on a missing font

When `omarchy font list` does not hold the recorded font, restore MUST stop with an error naming the font, and MUST NOT run any later step, `km apply` included. It MUST NOT guess a package to install.

#### Scenario: The font is not installed

- **GIVEN** the record holds a font that `omarchy font list` does not print
- **WHEN** the operator runs `tesseract restore desktop`
- **THEN** the command MUST fail and name the font
- **AND** Hyprland MUST NOT be reloaded and `km apply` MUST NOT run

### Requirement: restore desktop needs the record first

When the local record is missing and `s3 get` fails for a reason other than not found, restore MUST fail before it runs Omarchy and MUST leave an existing `tesseract.lua` in place.

#### Scenario: An unreachable record

- **GIVEN** an existing `tesseract.lua`, no local record, and an s3 get that fails
- **WHEN** the operator runs `tesseract restore desktop`
- **THEN** the command MUST fail and `tesseract.lua` MUST be unchanged

### Requirement: apply theme writes a theme directory onto the live copies

`tesseract apply theme [<dir>]` SHALL read the theme directory `<dir>`, `./theme` when none is named, and SHALL refuse, writing nothing, a directory without `colors.toml` or one holding a symlink or any file that is not regular. It SHALL then refuse, writing nothing, unless `<dir>` is inside a git worktree, `<dir>` has no uncommitted or untracked change, and the worktree's HEAD is an ancestor of `origin/main`. A copied directory with no git metadata MUST be refused. The gate is cleanliness and ancestry only; it MUST NOT demand a version change. It SHALL skip `.git`. It SHALL write every file of the theme, with its mode, onto `~/.config/omarchy/themes/tesseract`, and, while `theme.name` in `~/.local/state/omarchy/current` is `tesseract`, onto `~/.local/state/omarchy/current/theme`. While another theme is live it MUST NOT write the current copy. A file whose bytes and mode already match SHALL NOT be rewritten, and files a destination holds that the theme does not SHALL stay. It MUST NOT run `install.sh` or `omarchy theme set`, and SHALL hold the apply lock while it writes. When the background link resolves to one of the theme's files in the current copy, it SHALL run `omarchy shell background setInstant <path>` with `TESSERACT_DESKTOP_APPLYING=1`; any other background SHALL be left alone.

#### Scenario: A theme edit reaches the screen

- **GIVEN** tesseract is the live theme, the background link points at `backgrounds/0-mono-dark.png` in the current copy, and `<dir>` is committed in a checkout whose HEAD is `origin/main`
- **WHEN** the operator runs `tesseract apply theme <dir>` with a changed `alacritty.toml` and background
- **THEN** both copies SHALL hold the new files, the generated files of the current copy SHALL stay
- **AND** `omarchy shell background setInstant` SHALL run with that path

#### Scenario: Another theme is live

- **GIVEN** `tokyo-night` is the live theme
- **WHEN** the operator runs `tesseract apply theme <dir>`
- **THEN** only `~/.config/omarchy/themes/tesseract` SHALL be written and no Omarchy command SHALL run

#### Scenario: A directory that is not a theme

- **WHEN** the operator runs `tesseract apply theme <dir>` on a directory without `colors.toml`, or with a symlink in it
- **THEN** the command SHALL fail and nothing SHALL be written

#### Scenario: A copied theme is refused

- **GIVEN** `<dir>` is a theme directory outside any git worktree
- **WHEN** the operator runs `tesseract apply theme <dir>`
- **THEN** the command SHALL fail and nothing SHALL be written

#### Scenario: An uncommitted or unlanded theme is refused

- **GIVEN** `<dir>` has an uncommitted edit, or its checkout's HEAD is a commit `origin/main` does not contain
- **WHEN** the operator runs `tesseract apply theme <dir>`
- **THEN** the command SHALL fail and nothing SHALL be written

### Requirement: Hyprland binds and layer rules live in git

The source of `~/.config/hypr/tesseract.lua` SHALL be `hypr/tesseract.lua` in the tesseract repo, and `install.sh` SHALL install it. `tesseract register bind`, `register layer`, `unregister bind`, and `unregister layer` MUST fail with an error that names `hypr/tesseract.lua`, and MUST NOT write the record, edit any Hyprland file, or run Omarchy. `register plugin` and `unregister plugin` are unchanged.

#### Scenario: A bind registration is refused

- **GIVEN** `~/.config/hypr/hyprland.lua` exists
- **WHEN** the operator runs `tesseract register bind "SUPER + E" nautilus`
- **THEN** the command MUST fail and name `hypr/tesseract.lua`
- **AND** no record file MUST be written and `hyprland.lua` MUST be unchanged

### Requirement: apply desktop guards hyprland.lua and leaves tesseract.lua

`tesseract apply desktop` SHALL append `if package.searchpath("hypr.tesseract", package.path) then require("hypr.tesseract") end` to the end of `hyprland.lua` only when that line is missing, then reload through `omarchy restart hyprctl` and run `hyprctl configerrors`, failing with any errors it prints. It MUST NOT reload when the line is already there. It MUST NOT create, write, or remove `tesseract.lua`, MUST NOT create a missing `hyprland.lua`, MUST NOT render `bindings.conf` or `hyprland.conf` mirrors, and MUST NOT run `km apply`.

#### Scenario: The entry is guarded once

- **GIVEN** an installed `tesseract.lua` and a `hyprland.lua` without the guard
- **WHEN** the operator runs `tesseract apply desktop` twice
- **THEN** `hyprland.lua` MUST end with the guard line exactly once
- **AND** Hyprland MUST be reloaded once
- **AND** `tesseract.lua` MUST be unchanged

#### Scenario: No tesseract.lua is created

- **GIVEN** no `tesseract.lua`
- **WHEN** the operator runs `tesseract apply desktop`
- **THEN** `tesseract.lua` MUST still not exist

### Requirement: restore desktop writes no keyd config

Restore MUST NOT write `~/.config/km/keyd.config` or any other keyd config. Its last step SHALL be `km apply` from the working directory's checkout, which installs `keyd/keyd.config` only from a clean commit on `origin/main`. A refused `km apply` SHALL fail the restore after the other steps ran.

#### Scenario: Restore outside a checkout

- **GIVEN** the working directory is not inside a git worktree
- **WHEN** the operator runs `tesseract restore desktop`
- **THEN** the command MUST fail naming `km apply`
- **AND** nothing MUST be installed under `/etc/keyd`

### Requirement: The Tesseract theme ships the Mono Dark intro and loop

The theme directory `theme/` SHALL contain `backgrounds/0-mono-dark.png`, `backgrounds/intros/0-mono-dark.mp4`, and `backgrounds/loops/0-mono-dark.mp4`. Both videos SHALL be silent H.264 at 3840x2160. The intro SHALL end on the still. The loop SHALL start and end on the still. `install.sh` and `tesseract apply theme` SHALL copy those files with the rest of the theme.

#### Scenario: The shipped theme carries the motion files

- **GIVEN** the tesseract checkout
- **WHEN** `theme/backgrounds` is read
- **THEN** it MUST hold `0-mono-dark.png`, `intros/0-mono-dark.mp4`, and `loops/0-mono-dark.mp4`

#### Scenario: The clips are silent 4K video

- **WHEN** either motion file is read
- **THEN** it MUST be an MP4 with a video stream and no audio stream
- **AND** the video MUST be 3840x2160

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

### Requirement: The Tesseract theme hook keeps tmux pane backgrounds transparent

When `theme/hooks/tesseract-theme` runs for theme `tesseract` while a tmux server is running, it SHALL set global tmux `window-style` and `window-active-style` to `fg=#ffffff,bg=default`, SHALL write OSC 111 (`\033]111\007`) to every live tmux pane PTY under `/dev/pts/*` so each pane's dynamic background (`pane_bg`) returns to `default`, and SHALL refresh every attached tmux client so open terminal windows immediately render default-background cells transparently without restarting Alacritty or killing tmux sessions. When invoked for any theme other than `tesseract`, it MUST exit 0 without modifying tmux. `theme/alacritty.toml` SHALL keep `window.opacity = 0.0`, `transparent_background_colors = false`, `font.size = 7`, and `#ffffff`/`#000000` selection colors. After `install.sh` runs `omarchy theme set tesseract`, it SHALL run the installed `tesseract-theme` hook directly so non-interactive installs do not leave tmux panes opaque while Omarchy's detached hook queue runs.

#### Scenario: Hook clears omarchy-theme-set-tmux window style and per-pane OSC 11 background

- **GIVEN** a running tmux server whose global `window-style` and `window-active-style` are `fg=#ffffff,bg=#000000` and whose live pane PTY received OSC 11 `\033]11;#000000\007` so `pane_bg` is `#000000`
- **WHEN** `theme/hooks/tesseract-theme tesseract` runs
- **THEN** tmux global `window-style` and `window-active-style` MUST be `fg=#ffffff,bg=default`
- **AND** `pane_bg` on every live pane MUST be `default`
- **AND** tmux client output for empty cells MUST NOT emit an explicit `#000000` background escape (`\x1b[48;2;0;0;0m`)

#### Scenario: Hook ignores other themes

- **GIVEN** a running tmux server whose global `window-style` is `fg=#ffffff,bg=#000000` and whose pane `pane_bg` is `#000000`
- **WHEN** `theme/hooks/tesseract-theme tokyo-night` runs
- **THEN** it MUST exit 0 without changing `window-style` or `pane_bg`

#### Scenario: Installer runs the theme hook after activating the tesseract theme

- **GIVEN** `install.sh` installs the tesseract theme with theme activation enabled
- **WHEN** `omarchy theme set tesseract` finishes
- **THEN** `install.sh` MUST run `~/.config/omarchy/hooks/theme-set.d/tesseract-theme tesseract` with `TESSERACT_SKIP_LOGIN_THEME=1`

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

### Requirement: The files launcher opens Folio
The installed `launch-or-focus.sh` SHALL treat `files` as Folio. It MUST focus an existing Folio window when one is already mapped, and otherwise MUST open `/usr/bin/folio`. It MUST NOT launch Flea. The Apps tile for the file manager SHALL be named `Files` and SHALL run `launch-or-focus.sh files`.

#### Scenario: Files opens Folio
- **GIVEN** the tesseract launcher is installed
- **WHEN** `launch-or-focus.sh files` runs
- **THEN** it MUST focus or open Folio
- **AND** it MUST NOT launch `/usr/bin/flea`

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

### Requirement: The Super+T launcher displays a system vitals widget above the Slack panel
In the Super+T launcher's `tmux` view, `desktop/quickshell/omarchy-launcher/shell.qml` SHALL render a borderless `SystemVitals` widget anchored directly above `SlackNotifications` on the right edge, styled like `WorldClock` (floating typographic columns separated by 1px vertical hairlines with no outer border or background box), and visible whenever `root.view === "tmux" && !root.musicaShown && !root.slackShown`. The widget SHALL poll `desktop/quickshell/omarchy-launcher/system-vitals.py` while the `tmux` view is active and SHALL display exact numeric readings alongside percentages for CPU, memory, disk, and battery. When no battery is present on the host, the battery column MUST remain visible in a dimmed unavailable state without failing the other three metrics.

#### Scenario: System vitals collector reports exact numbers and percentages
- **GIVEN** a Linux host with `/proc/stat`, `/proc/meminfo`, a mounted root filesystem, and a battery under `/sys/class/power_supply/BAT*`
- **WHEN** `desktop/quickshell/omarchy-launcher/system-vitals.py` runs
- **THEN** it MUST print valid JSON with `ok: true` and objects for `cpu`, `memory`, `disk`, and `battery`
- **AND** each object MUST include its percentage (`percent`) and exact numeric readings (cores/frequency for CPU, used/total bytes/GiB for memory and disk, and Wh/status for battery)

#### Scenario: Desktop host without a battery degrades cleanly
- **GIVEN** a Linux host with no `BAT*` directory under `/sys/class/power_supply`
- **WHEN** `desktop/quickshell/omarchy-launcher/system-vitals.py` runs
- **THEN** it MUST exit 0 with valid JSON where `battery.present` is `false`
- **AND** `cpu`, `memory`, and `disk` MUST still report valid readings

#### Scenario: SystemVitals anchors above SlackNotifications in the launcher
- **GIVEN** `desktop/quickshell/omarchy-launcher/shell.qml`
- **WHEN** the launcher renders the `tmux` view
- **THEN** `SystemVitals` MUST be anchored to the right edge above `SlackNotifications` without a border or background box
- **AND** `install.sh` MUST install `SystemVitals.qml` and executable `system-vitals.py` into `~/.config/quickshell/omarchy-launcher/`

### Requirement: Top bar activity widget names running background processes

When background processes (Looptab jobs or `tesseract clean`) are active, `desktop/omarchy/bar/modules/tesseract.activity.qml` and `desktop/quickshell/omarchy-bar/shell.qml` SHALL render each active job in the format `[<process_name>:<timer>]`. For a Looptab command job, `<process_name>` SHALL be derived from the command executable basename and its first non-flag subcommand token when present; for an agent job, its agent name; for `tesseract clean`, `clean`.

#### Scenario: Looptab command job displays process name and timer

- **GIVEN** `looptab status json` reports a running job with `command: ["l337", "harvest"]`
- **WHEN** `looptabStatusText` formats the active job
- **THEN** the rendered token MUST match `[l337 harvest:<timer>]`

### Requirement: The Quickshell screensaver renders an interactive 4D tesseract orrery across every screen

`desktop/quickshell/omarchy-screensaver/shell.qml` SHALL render a fullscreen `PanelWindow` (`WlrLayer.Top`, `WlrKeyboardFocus.Exclusive`, `WlrLayershell.namespace: "omarchy-screensaver"`) for every screen in `Quickshell.screens` via `Variants`. Each screen SHALL display `TesseractField` (a monochrome 4D rotating hypercube with 16 vertices, 32 depth-sorted edges, edge-traveling light pulses, a 3D perspective starfield, precessing 3D orbital shells with electrons, warm core bloom, and expanding harmonic ripples) layered over music-reactive `MatrixRain`. The screensaver SHALL passively watch `$XDG_RUNTIME_DIR/musica/control.sock` (`watch\n`) without sending playback keys or starting/stopping `musica serve`, driving both `TesseractField` and `MatrixRain` from live playback frames and kicks while keeping continuous autonomous motion when no track is playing. Time, date, AI activity, optional now-playing title, and `CPU`/`MEM`/`DSK`/`BAT` vitals SHALL float unobstructed in borderless typographic HUD blocks outside the center stage, and any key press, pointer motion, click, or wheel event after the arming delay SHALL dismiss the screensaver.

#### Scenario: Screensaver installs all animation and HUD components

- **GIVEN** the tesseract repository
- **WHEN** `install.sh` installs `desktop/quickshell/omarchy-screensaver` into `~/.config/quickshell/omarchy-screensaver`
- **THEN** `shell.qml`, `TesseractField.qml`, `MatrixRain.qml`, `CornerTicks.qml`, and executable `status.sh` MUST be installed
- **AND** `shell.qml` MUST instantiate `PanelWindow` per screen via `Variants { model: Quickshell.screens }`
- **AND** `shell.qml` MUST render `TesseractField` and `MatrixRain` and watch `control.sock` passively

#### Scenario: Screensaver animates continuously without active music

- **GIVEN** `musica serve` is not running or no track is playing
- **WHEN** `omarchy-screensaver` runs
- **THEN** `TesseractField` MUST continue rotating the 4D hypercube, precessing the 3D orbital shells, advancing edge pulses, drifting the starfield, and emitting periodic subtle ripples
- **AND** `shell.qml` MUST NOT start `musica serve` or send playback control commands

#### Scenario: Screensaver reacts to live musica frames and dismisses on input

- **GIVEN** `omarchy-screensaver` is armed and `musica serve` streams audio frames with `state: "playing"`
- **WHEN** a frame arrives with `thump`, `levels`, `peaks`, `bass`, and `energy`
- **THEN** `TesseractField` and `MatrixRain` MUST receive the live kick and band signal
- **AND** any key press, mouse movement, click, or wheel input MUST quit the screensaver

### Requirement: Background, Super+T launcher, Musica center, and screensaver share the GPU 4D tesseract orrery, GPU matrix rain, and aligned central nucleus

`desktop/quickshell/omarchy-screensaver`, `desktop/quickshell/musica-underlay`, and `desktop/quickshell/omarchy-launcher` SHALL all use the GPU scene-graph `MatrixRain.qml` (translating cached glyph-atlas columns via `FrameAnimation` with zero software `Canvas`) and the GPU scene-graph `TesseractField.qml` (using cached GPU sprites and batched quads with zero software `Canvas`). `musica-underlay/shell.qml` and `omarchy-screensaver/shell.qml` SHALL render `TesseractField` centered on the screen at `(width / 2, height / 2)` without a central dark-glass circle (`nucleus`). `musica-underlay/shell.qml` SHALL directly thump its background `TesseractField` (4D tesseract and orbits) and `MatrixRain` whenever Musica is playing on AC power without suppressing kicks when windows are open, and `omarchy-launcher/MusicaCenter.qml` SHALL NOT spawn a duplicate `TesseractField` layer. `omarchy-launcher/shell.qml` SHALL NOT render `MusicaNucleus` in the `tmux` radial, instead displaying the centered title and status stack directly in the center of the radial ring. When live Musica audio frames arrive, `TesseractField` SHALL animate the 4D tesseract polygon itself from the beat and 32-band spectrum—driving 4D perspective `wDist` telescoping and scale on kicks, 32-edge width/opacity modulation from the 32 bands, 16-vertex radial elastic displacement, frequency-coupled 4D rotation surges, and kick vertex sparks—in addition to the precessing orbital shells.

#### Scenario: All three Quickshell surfaces install GPU MatrixRain and TesseractField

- **GIVEN** the tesseract repository
- **WHEN** `install.sh` installs `omarchy-screensaver`, `musica-underlay`, and `omarchy-launcher`
- **THEN** each installed directory MUST contain identical GPU `MatrixRain.qml` and `TesseractField.qml` with no software `Canvas {` and no `id: nucleus` circle
- **AND** `musica-underlay/shell.qml` MUST render `TesseractField` and thump directly on Musica playback while `omarchy-launcher/MusicaCenter.qml` MUST NOT spawn a duplicate `TesseractField`

#### Scenario: Central glass circle aligns in position and size across all surfaces

- **GIVEN** `omarchy-launcher/shell.qml`, `omarchy-launcher/MusicaCenter.qml`, `musica-underlay/shell.qml`, and `omarchy-screensaver/shell.qml`
- **WHEN** the center of each surface is inspected
- **THEN** `omarchy-launcher/shell.qml` MUST NOT instantiate `MusicaNucleus` and `centerStack` MUST display the session title and status centered inside the radial ring
- **AND** `TesseractField.qml` MUST center the 4D hypercube at `(width * 0.5, height * 0.5)` without a dark-glass central circle

#### Scenario: Musica beats and 32-band spectrum drive the 4D tesseract polygon

- **GIVEN** `TesseractField.qml` receives live `playing: true`, `kick`, `bass`, `energy`, `levels`, and `peaks`
- **WHEN** `step()` advances a frame
- **THEN** the 4D projection distance `wDist`, hypercube `cubeScale`, 32 edges, and 16 vertices MUST respond to the beat and frequency bands alongside the orbital shells

### Requirement: The app radial opens Omarchy's default Audio panel
The installed `desktop/quickshell/omarchy-launcher/apps.json` SHALL include an `Audio` entry (rendered uppercase as `AUDIO` by `OrbitTile.qml`) whose `exec` runs `omarchy-shell shell summon omarchy.audio '{}'`.

Tesseract SHALL ship `desktop/omarchy/plugins/tesseract.audio/` cloned from `omarchy.audio` (`"omarchy": { "clonedFrom": "omarchy.audio" }`) so that:
- No Audio icon appears in the top bar (`BarIconButton` is hidden at `0x0`).
- When summoned via `Super+A` (`AUDIO`) or `Super+Ctrl+A`, the Audio `KeyboardPanel` opens centered on the active screen (`centerOnBar: true` with vertical `gap` computed from `panel.screenH`, `panel.contentHeight`, and `panel.barThickness`).
- Multi-port PipeWire sinks (such as built-in analog `Speakers` and 3.5mm jack `Headphones`) are listed as selectable output entries and switch both default sink and active port via `pactl set-sink-port`.

`install.sh` SHALL install `desktop/omarchy/plugins/tesseract.*` into `~/.config/omarchy/plugins/`.

#### Scenario: Audio entry summons omarchy.audio
- **GIVEN** `desktop/quickshell/omarchy-launcher/apps.json` and `desktop/omarchy/plugins/tesseract.audio/` are installed
- **WHEN** the user selects `AUDIO` from the `Super+A` app radial
- **THEN** it MUST invoke `omarchy-shell shell summon omarchy.audio '{}'`
- **AND** `tesseract.audio` MUST hide its top-bar button (`visible: false`, `0x0`), center its `KeyboardPanel` on screen, and support selecting individual ports on multi-port sinks

### Requirement: Continuous background and screensaver animations are contingent on AC power
`TesseractField.qml` and `MatrixRain.qml` SHALL expose `property bool animating: true` gating their `FrameAnimation` and `Timer` loops while remaining byte-identical across `omarchy-screensaver`, `musica-underlay`, and `omarchy-launcher`.

`musica-underlay/shell.qml` and `omarchy-screensaver/shell.qml` SHALL determine AC charger presence (`on_ac`: `true` on desktop hosts with no `BAT*`, `true` when any `Mains` power supply has `online == 1`, `false` when unplugged/discharging):
- On AC power (`on_ac == true`), continuous background and screensaver animations (`TesseractField`, `MatrixRain`, and screensaver backdrop pulse) SHALL run.
- On battery (`on_ac == false`), continuous animations SHALL pause/hide so background and screensaver surfaces do not run continuous GPU animation loops while unplugged (the screensaver SHALL continue showing static time, date, and vitals).

#### Scenario: Unplugged laptop pauses background and screensaver animations
- **GIVEN** a laptop with a battery and `Mains` `online == 0` (`Discharging`)
- **WHEN** `power-state.sh` and `omarchy-screensaver/status.sh` report power state
- **THEN** both MUST report `"on_ac":false`
- **AND** `musica-underlay/shell.qml` and `omarchy-screensaver/shell.qml` MUST bind their `TesseractField` and `MatrixRain` animation loops to `root.onAC`

### Requirement: Apps live inside Super+T as a tabbable view with no standalone Super+A menu
`hypr/tesseract.lua` SHALL unbind `SUPER + A` (`hl.unbind("SUPER + A")`).
`desktop/quickshell/omarchy-launcher/shell.qml` SHALL include `"apps"` in its tabbable `centers` list (`["tmux", "apps", "musica", "slack"]`), SHALL allow `Tab` and `Shift+Tab` to cycle across all four views (`tmux`, `apps`/`shaders`, `musica` outside prompts, and `slack`), SHALL display a top tab strip for those centers, and SHALL NOT map `Super+A` inside `modeForKey`.

#### Scenario: Super+T cycles TMUX, APPS, MUSICA, and SLACK via Tab
- **GIVEN** `omarchy-launcher/shell.qml` and `hypr/tesseract.lua` are installed
- **WHEN** inspecting `centers`, `tabCenter`, and `hypr/tesseract.lua`
- **THEN** `centers` MUST be `["tmux", "apps", "musica", "slack"]`
- **AND** `Tab`/`Shift+Tab` MUST cycle from `apps` as well as `tmux`, `musica`, and `slack`
- **AND** `hypr/tesseract.lua` MUST unbind `SUPER + A`

### Requirement: Musica cassette and song menu aligns with the launcher radial set
`desktop/quickshell/omarchy-launcher/MusicaCenter.qml` SHALL remain in radial mode (`dialShown` whenever a frame is present and downloads are not shown) using `RingField` and `OrbitTile` arranged on the same radial orbit geometry (`stageSize`, `orbitRadius`, `tileSize`) and centered title/divider/subtitle stack as the `TMUX` session and `APPS` radials, relying on the background `musica-underlay` for the thumping tesseract and orbits. `musica serve` SHALL emit track `duration` and `progress` (`0..1`), SHALL keep the radial menu open across play/pause/resume/`m`, and SHALL restrict pause/resume to the Musica menu. `MusicaCenter.qml` SHALL display track progress via a circular inner-ring progress sweep with a diamond playhead and a center progress readout (`elapsed / duration`) that toggles pause/resume on click or `Space`.

#### Scenario: Musica menu uses RingField and OrbitTile on matching radial geometry
- **GIVEN** `desktop/quickshell/omarchy-launcher/MusicaCenter.qml` is installed
- **WHEN** inspecting the cassette/track menu UI
- **THEN** it MUST render `RingField` and `OrbitTile` over `center.frame.rows` with matching `orbitRadius` and `tileSize` geometry passed from `shell.qml`

### Requirement: The app radial launches or focuses DOOM
The installed `desktop/quickshell/omarchy-launcher/apps.json` SHALL include a `DOOM` entry whose `exec` runs `@HOME@/.config/quickshell/omarchy-launcher/launch-or-focus.sh doom`.

`desktop/quickshell/omarchy-launcher/launch-or-focus.sh` SHALL accept `doom`, target the active workspace, focus an existing DOOM Retro window when one is already open, and otherwise launch DOOM via `@HOME@/.local/bin/doom` (falling back to `/usr/bin/doomretro` with `SDL_SOUNDFONTS=/usr/share/soundfonts/FluidR3_GM.sf2`).

#### Scenario: DOOM entry launches or focuses DOOM Retro
- **GIVEN** `desktop/quickshell/omarchy-launcher/apps.json` and `desktop/quickshell/omarchy-launcher/launch-or-focus.sh` are installed
- **WHEN** the user selects `DOOM` from tesseract's app radial
- **THEN** it MUST invoke `@HOME@/.config/quickshell/omarchy-launcher/launch-or-focus.sh doom`
- **AND** `launch-or-focus.sh doom` MUST focus an existing DOOM Retro window if open, or launch DOOM on the active workspace

### Requirement: Quickshell animation frame-time budget
Animated Quickshell surfaces under `desktop/quickshell/` MUST target 60 FPS (`<= 16.6 ms` frame time) while on AC power and halt continuous animations when on battery or when `mf powersaver on` is active.

#### Scenario: Animated underlay and screensaver on AC power
- **WHEN** AC power is connected and powersaver is off
- **THEN** `MatrixRain` and `TesseractField` animate smoothly within the 60 FPS (`16.6 ms`) frame budget.

#### Scenario: Reduced motion and battery gating
- **WHEN** AC power is disconnected or `mf powersaver on` is enabled
- **THEN** continuous background and screensaver animations pause immediately to save battery.

### Requirement: Low battery at or below 10% activates the red screen shader throughout
`desktop/quickshell/omarchy-bar/power-state.sh` (invoked periodically by `omarchy-bar/status.sh` and `musica-underlay/shell.qml`) SHALL monitor battery capacity:
- Whenever a battery is present and its capacity is at or below `10` (`0..10`), `power-state.sh` SHALL activate the `red` shader via `~/.config/hypr/apply-screen-shader.sh apply red`, record the prior shader in `~/.local/state/hypr/low-battery-red-shader`, and keep `red` applied.
- While `~/.local/state/hypr/low-battery-red-shader` exists, `desktop/quickshell/omarchy-launcher/launch-or-focus.sh` MUST NOT clear `decoration:screen_shader` on workspace switches.
- Once battery capacity returns above `10` (`>= 11`), `power-state.sh` SHALL remove `~/.local/state/hypr/low-battery-red-shader` and restore the saved prior shader if `red` is still active.

#### Scenario: Battery at or below 10% activates red shader and restores once > 10%
- **GIVEN** a fake `POWER_SUPPLY_DIR` with `BAT0/capacity = 10` and a shader helper recording calls
- **WHEN** `power-state.sh` runs
- **THEN** it MUST invoke `<shader-helper> apply red` and create `low-battery-red-shader`
- **AND** when `BAT0/capacity` rises to `11` and `power-state.sh` runs again, it MUST remove `low-battery-red-shader` and restore the previous shader

