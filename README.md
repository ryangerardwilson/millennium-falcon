# tesseract

`tesseract` is a small tmux session browser. Session snapshots live in its own sqlite under `$XDG_RUNTIME_DIR`, mirrored atomically to `~/.tesseract/state/` for offline power-loss recovery and backed up through [nebula](https://github.com/ryangerardwilson/nebula) `s3`.

This replaces shell-function glue and custom tmux chooser bindings with a real terminal app.

Session snapshots every 5 minutes, before sleep, and on low battery (plus restore at login with offline fallback) keep parallel agent work durable and inspectable. A crashed, power-lost, or restarted environment comes back with its sessions, panes, and Codex, Grok, Claude, and Agy conversations.

## Install

Install the latest tagged release with:

```bash
curl -fsSL https://raw.githubusercontent.com/ryangerardwilson/tesseract/main/install.sh | bash
```

The installer keeps app state under `~/.tesseract`, publishes the user-facing command
at `~/.local/bin/tesseract`, and regenerates the repo-managed tmux config under
`~/.config/tmux/` on every install or upgrade. It also copies the tesseract
Omarchy theme, without a `.git` directory, and enables `tesseract-slack.timer`
without refreshing the desk.

If `~/.local/bin` is not already on your `PATH`, add it once to `~/.bashrc`
and reload your shell:

```bash
export PATH="$HOME/.local/bin:$PATH"
source ~/.bashrc
```

The public launcher is `~/.local/bin/tesseract`. The internal runtime still lives
under `~/.tesseract/bin/tesseract`, with the release bundle in `~/.tesseract/app`.

`tesseract` also owns the keyd sticky-keys config. Its source is
`keyd/keyd.config` in this repo. `tesseract km config [<checkout>]` opens it,
`tesseract km apply [<checkout>]` installs it as `/etc/keyd/sticky_keys.conf`
only when the checkout's HEAD is an ancestor of `origin/main` and the file is
committed, and `tesseract km status` inspects the service. The checkout defaults
to the working directory's. The `km` command is the
same installed binary. `musica` is that same binary for the player: `musica`
and `tesseract musica` open the Musica center, and `musica serve` keeps the
session that center draws.

Installer shortcuts:

- `./install.sh help`: installer help
- `./install.sh version`: print the latest release version
- `./install.sh version 0.1.0`: install a specific release
- `./install.sh upgrade`: upgrade to the latest release if newer
- `./install.sh upgrade tmux key F8`: override the tmux index shortcut if you want a different key
- `./install.sh from <checkout>`: build and install a checkout; `c3po version check`
  must pass
- `./install.sh from <binary>`: install a local binary only when the commit it
  embeds is an ancestor of `origin/main`; a binary with no commit is refused

Whole files tesseract owns, which no other program writes, live in this repo
and are installed only from a clean commit on `origin/main`. Run from a checkout,
`install.sh` installs `hypr/tesseract.lua` as `~/.config/hypr/tesseract.lua`, with
`@HOME@` replaced by your home, `hypr/launch-chromium-devtools.sh` as
`~/.config/hypr/launch-chromium-devtools.sh`, `claude/keybindings.json` as
`~/.claude/keybindings.json`, and `agy/keybindings.json` as
`~/.gemini/antigravity-cli/keybindings.json`. It refuses when those files are uncommitted or HEAD
is not on `origin/main`. Sqlite keeps only single keys inside files another
program also writes, and never the same bytes as git.

`./push_release_upgrade.sh` tags and publishes a release only when the tree is
clean and HEAD is the commit `origin/main` points at.

The installer never edits shell startup files automatically. If `~/.local/bin`
is already on your `PATH`, no shell change is needed.

`tesseract` owns the managed tmux layer under `~/.config/tmux/`: a thin
`tmux.conf` loader, ordered `tmux.conf.d/*.conf` fragments, and helper scripts
under `scripts/`. Persistent tmux config changes should be made in the `tesseract`
repo and then installed or upgraded through `tesseract`, not hand-edited in
`~/.config/tmux/`.

`tesseract` does not depend on `~/.tmux.conf`. During install or upgrade it removes
tesseract-managed legacy shims such as `~/.tmux.conf`, `~/.tmux/tm.conf`, and
`~/.config/tmux/tm.conf` so Omarchy and tmux both converge on the same
`~/.config/tmux/tmux.conf` entrypoint.

The managed config keeps the session-picker shortcut repo-owned instead of
hand-maintained. That shortcut runs `tesseract open picker`, which opens the Quickshell
radial session picker when a graphical Wayland session is available. The
default shortcut key is `M-i`. You can still override it with
`tmux key <key>` if you want a different tmux key name.

The managed prefix-`q` reload now runs `tesseract reload bindings`, which first unbinds the
tesseract-managed key set from the live tmux server and then re-sources
`~/.config/tmux/tmux.conf`. That entrypoint then sources the ordered fragments
under `~/.config/tmux/tmux.conf.d/`. Use prefix-`q` after upgrading `tesseract` if
your current tmux server was started with an older binding set.

Alt+Enter equalizes the splits already open in every window of the current
session. A window that is already one horizontal row keeps that arrangement
and its panes are spread evenly. Any other layout becomes one even horizontal
row, without adding or removing panes. A single pane stays as it is.
Alt+2 through Alt+9 still add panes up to that count and lay them out in one
even row.

The managed tmux config keeps the session-picker shortcut and the pane, window,
session, copy-mode, and status-bar setup repo-owned in separate ordered
fragments while still sourcing the active Omarchy theme from
`~/.config/omarchy/current/theme/tmux.conf`.

The installer writes and enables `tesseract-restore.service`,
`tesseract-snapshot.timer`, and `tesseract-sleep-snapshot.service` under
`~/.config/systemd/user/`, and installs `~/.config/omarchy/hooks/battery-low.d/tesseract-snapshot`.
Login restore runs from `tesseract-restore.service` (retrying on failure and falling
back to the local durable mirror under `~/.tesseract/state/` when offline), the timer
invokes `tesseract snapshot sessions` every 5 minutes, `tesseract-sleep-snapshot.service`
checkpoints sessions and mirrors before suspend/hibernate via `systemd-inhibit --mode=delay`,
and the `battery-low` hook checkpoints sessions and flushes `nebula keep` when battery is low.
Looptab remains available for general automation but does not schedule `tesseract` snapshots.

The snapshot command does not overwrite the saved state when there are no live
non-index tmux sessions, so a fresh login cannot erase the last useful restore
snapshot before restore has a chance to run.

## Usage

```bash
tesseract
tesseract help
tesseract open picker
tesseract open browser
tesseract open space
tesseract quickshell list
tesseract quickshell select super
tesseract space list
tesseract space new
tesseract space focus 3 0x55d0000000d4
tesseract space move 2 0x55d0000000d4
tesseract space close 4
tesseract display status
tesseract display pin 3
tesseract display watch
tesseract reload bindings
tesseract restore sessions
tesseract snapshot sessions
tesseract watch sleep
tesseract reboot
tesseract shutdown
tesseract attach session super
tesseract list desktop
tesseract apply desktop
tesseract snapshot rig
tesseract apply rig
tesseract slack show
tesseract slack refresh
tesseract manage session abc
tesseract resolve peer abc 3
tesseract fork abc 3
tesseract fork abc 3 agy
tesseract list peers
tesseract ensure super
tesseract version
tesseract upgrade
```

`tesseract version` prints the installed runtime version, the semantic version
alone. A source install prints the `internal/version` constant; tagged release
artifacts stamp the release version during the release workflow. The git commit
is not part of the version.

### Radial Session Picker

```bash
tesseract open picker
```

`tesseract open picker` opens a transparent Quickshell radial picker for live tmux sessions.
Choosing a session switches your current tmux client to it from inside tmux or
attaches to it from outside tmux. Bare `tesseract` shows help.
The picker shows up to 30 matching sessions; at higher counts it switches to
smaller tiles and hides the outer labels so the ring stays readable.

Core actions:

- `j` / `k`, `h` / `l`, tab, or arrow keys: rotate selection
- `enter`, `ctrl+m`, or space: switch to the selected session
- `1` through `9`: switch directly to a visible session
- `/`: type a starts-with filter, then `enter` or `ctrl+m` to apply it
- `n`: create a named session
- `x`: kill the selected session
- `,rn`: rename the selected session
- `esc`: clear the filter or close the picker

Sessions with working AI panes show an animated orbit on their tile. Sessions
with idle AI panes show a quieter static marker.
Sessions are placed clockwise in tmux's current last-opened/last-attached
order.

If Quickshell is unavailable, `tesseract open picker` falls back to the terminal browser
from an interactive terminal or to the managed `index` session from a
non-interactive tmux binding.

### External Quickshell API

```bash
tesseract quickshell list
tesseract quickshell select writing
```

`tesseract quickshell` is the stable integration point for user-owned Quickshell
config. It exposes session data and session selection only; create, delete, and
rename remain hidden picker internals so the public API stays small.
`select` switches existing tmux clients to the chosen session and creates that
session first if it is missing.

Payload shape:

```json
{
  "sessions": [
    {
      "name": "work",
      "attached": 1,
      "windows": 2,
      "last_attached": 1710000000,
      "agent_total": 1,
      "agent_working": 1,
      "agent_idle": 0
    }
  ],
  "preferred": "work"
}
```

`preferred` is present when an action should keep or move focus to a specific
session.

### Terminal Browser

```bash
tesseract open browser
```

`tesseract open browser` opens the persistent terminal session browser.

The installed systemd timer writes an automatic restore snapshot every 5 minutes.
The persistent terminal browser also writes a snapshot in the background.
Direct named-session flows and `tesseract open browser` also ensure the managed
`index` session exists and that its `index` window is running `tesseract open browser`.

Core actions:

- `j` / `k` or arrow keys: move
- `l`: switch to the selected session
- `m`: mark or unmark the current session
- `v`: toggle visual selection for a contiguous range
- `x`: kill the current session, marked sessions, or the visual selection
- `n`: create a new named session
- `,rn`: rename the current session
- `?`: toggle help
- `q`: quit the picker

Outside tmux, `l` attaches to the selected session. Inside tmux, it switches the current client to that session.
In the managed `index` session, the picker stays running in its original tmux pane after a switch and refreshes the session list, so ordering is updated when you jump back to it later.
Sessions with actively working AI panes (Codex or Grok Build) show the same compact animated pulse used in `loc`.

### Space Navigator

The Super+T menu does not open this navigator. Super+Shift+H and Super+Shift+L
show its planets over the current workspace while those keys are held, and
hide them on release. That hold overlay opens and turns with a short snap.
`tesseract open space` still opens the interactive navigator.

```bash
tesseract open space
tesseract space list
tesseract space new
tesseract space focus 3 0x55d0000000d4
tesseract space move 2 0x55d0000000d4
tesseract space close 4
```

`tesseract open space` opens a Quickshell overlay that shows the Hyprland
desktop as an atom with two axes. X is the normal workspaces (positive ids), by
id; `special:` workspaces are not on it. The selected workspace is the nucleus,
a glowing glass sphere at the centre with its number on it, and the other
workspaces are smaller spheres on one orbit around it, seen nearly edge-on:
lower ids to the left, higher ids to the right, smaller and dimmer as the orbit
turns away. Z is the windows of the selected workspace, electrons on concentric
shells around the nucleus: the front app's shell is the tight, bright one,
each deeper app's shell is wider and dimmer, and each shell carries one
satellite with its window's class and title. A window is an app of the one
workspace its `workspace.id` names, so a pinned window is not repeated on every
workspace. Hidden and unmapped windows are not apps.

Apps are ordered by `focusHistoryID` from `hyprctl clients -j`, compared only
among the windows of one workspace: the lowest value, the window that workspace
focused most recently, is the front app.

Core actions:

- `h` / `l` or left / right: turn the orbit so the workspace on the left or right swings to the front and becomes the nucleus, at its front app
- `k` or up: step one shell inward, toward the front app
- `j` or down: step one shell outward, to the next deeper app; the shells ease inward until it is the tight, bright one
- `enter` or Ctrl+M: the chosen satellite rushes toward you, the overlay closes, and that workspace and window are focused once the overlay's layer is gone
- `s`: pick up the lit app; the carried electron grows brighter on its tight shell
- while carrying, `h` / `l`: carry it to the workspace on the left or right, which swings to the front with the carried electron lit on its tight shell, as its front app
- while carrying, `j` / `k`: carry it one shell deeper or one shell toward the front; the other apps keep their order, and both wrap
- while carrying, `s`: put it down; in a new place, the overlay closes and moves the window through `tesseract space move`
- while carrying, `q` or `esc`: put the picture back where it was before the first `s` and dispatch nothing; `enter` and Ctrl+M do nothing
- `n`: add the workspace one past the highest id and select it; the overlay closes and you land on it through `tesseract space new`, and no window moves
- `d`, then `d` again within about 400 ms: close the selected workspace; it leaves the orbit, the overlay closes, and `tesseract space close` asks each of its apps to close. A single `d`, Ctrl+D, a held `d`, or a `d` before another key closes nothing, and that key still does its job. `n` and `d` do nothing while carrying, and `dd` does nothing when only one workspace is left
- `c`: pin the selected workspace to the external screen, which stops mirroring the laptop and shows that workspace while the laptop switches workspaces; `c` on the pinned workspace returns the screen to the mirror, and `c` on another workspace moves the pin to it. The overlay stays open, and the headline of the pinned workspace ends in `ON EXTERNAL SCREEN`. With no external screen connected, with Shift, Ctrl, Alt, or Super held, while carrying, or while the `?` modal is open, `c` pins nothing. See [External Screen](#external-screen)
- `q` or `esc`: close and leave the desktop as it was
- `?`: open a modal that lists these keys, with the `SHIFT` keys while an app is carried; a second `?` closes it. No key legend is painted at rest. While it is open, `esc` closes the whole menu and every other key does nothing. The terminal navigator shows its key footer only after `?`, and a second `?` hides it

The interactive overlay opens with the camera falling in toward the nucleus
while the orbit settles out of a slow spin onto the active workspace. The
hold overlay opens with a short snap. Both draw their spheres and rings with
Qt Quick shapes and do not need Qt Quick 3D.
Moving and carrying never change anything; `enter`, Ctrl+M, the second `s`,
`n`, `c`, and `dd` are the only changes. A window put down at the front of another workspace is moved
with one dispatch. Put down behind another window, or in a new place on its
own workspace, it is moved and then focused, so it lands on top:
`/usr/share/hypr` documents no arguments for a z-order dispatcher. The
overlay reads the space from `tesseract space list`, focuses through
`tesseract space focus`, moves through `tesseract space move`, adds through
`tesseract space new`, closes through `tesseract space close`, and pins
through `tesseract display pin`; it never
runs `hyprctl` itself. If the overlay cannot
run, `tesseract open space` opens the same navigator in the terminal, with the
same keys except `c`, which only the overlay takes.

The navigator is one component, `quickshell/space-navigator/SpaceNavigator.qml`.
It owns the space, the selection, the keys, and the commands, and `SpaceStage`
only draws. The overlay's `shell.qml` hosts it in a full-screen panel, and
another Quickshell shell can host the same component: the host names the
tesseract binary, calls `open()`, passes it the keys, hides its own window on
`hideRequested()`, and closes on `finished()` and `closeRequested()`. A host
with its own backdrop can clear the black void with `voidOpacity`. Bare `m` is
not a navigator key, so a host can bind it.

`tesseract space list` prints the space as JSON. `active` is the active
workspace when it is on the X axis.

```json
{
  "workspaces": [
    {
      "id": 3,
      "name": "3",
      "layers": [
        {"address": "0x55d0000000d4", "class": "omarchy-terminal", "title": "Terminal"},
        {"address": "0x55d0000000c3", "class": "org.pwmt.zathura", "title": "book.pdf"}
      ]
    }
  ],
  "active": 3
}
```

`tesseract space focus <workspace-id> <address>` checks that the address is
still an app of that workspace, then runs
`hyprctl dispatch 'hl.dsp.focus({ workspace = "<workspace-id>" })'` and
`hyprctl dispatch 'hl.dsp.focus({ window = "address:<address>" })'`. It never
moves a window.

`tesseract space move <workspace-id> <address>` checks that the address is
still an app, then runs one dispatch,
`hyprctl dispatch 'hl.dsp.window.move({ workspace = "<workspace-id>", window = "address:<address>" })'`.
A window already on that workspace is not moved.

`tesseract space new` focuses the workspace one past the highest positive id,
`hyprctl dispatch 'hl.dsp.focus({ workspace = "<id>" })'`, which Hyprland
creates on focus. Free ids below the highest are not reused, and no window
moves.

`tesseract space close <workspace-id>` lists the space afresh and sends each
app on that workspace one graceful close,
`hyprctl dispatch 'hl.dsp.window.close({ window = "address:<address>" })'`,
front app first. It never kills, never sends a second close, and refuses the
only workspace and a workspace off the X axis. When the closed workspace was
the active one and no window is left on it after about 1.5 s, it focuses the
next lower workspace, or else the next higher, so Hyprland drops the empty
one. An app that stays, such as one asking to save, keeps the workspace
focused. The navigator runs both commands only after its layer is gone, so a
save dialog can take the keyboard.

## External Screen

```bash
tesseract display watch
tesseract display status
tesseract display pin 3
```

tesseract owns what the external screen shows. The connectors are `HDMI-A-1`,
`DP-1`, and `DP-2`, and the laptop panel is `eDP-1`.

By default each external output mirrors the laptop: preferred mode, auto
position, scale 1, `mirror = "eDP-1"`. Hyprland mirrors a whole output and
cannot mirror one workspace while the laptop shows another, so a pin is a
separate head. `tesseract display pin <workspace-id>` is the navigator's `c`:

- with no external output connected, it changes nothing
- with no workspace pinned, the first connected external output stops
  mirroring and becomes that workspace's monitor, any other connected external
  output mirrors that first one, and focus returns to the laptop. The
  workspace is bound to the head with a persistent workspace rule, so a
  workspace switch on the laptop does not pull it back
- on the pinned workspace, it clears the pin and restores the mirror
- on another workspace, it moves the pin there and sends the workspace that
  was pinned back to the laptop

It prints `pin <workspace-id>` or `mirror`, which is also what
`tesseract display status` prints. The pin is runtime state in
`$XDG_RUNTIME_DIR/tesseract-display/pin`, so a reboot starts in the mirror.

`tesseract display watch` applies the pin, or the mirror with no pin, when it
starts, and again about a quarter of a second after Hyprland reports
`monitoradded`, `monitorremoved`, or `configreloaded` on its event socket: a
config reload drops every rule the watcher stated. With no pin it states the
mirror for all three connectors, so a screen plugged in later mirrors at once.
When Hyprland reports `changeworkspaceid` for the pinned workspace, the pin
follows it to the new id. The installed `tesseract-display.service` runs the
watcher for the graphical session.

Hyprland's Lua config refuses `hyprctl keyword`, so every rule goes through
`hyprctl eval`:

```lua
hl.monitor({ output = "HDMI-A-1", mode = "preferred", position = "auto", scale = 1, mirror = "eDP-1" })
hl.monitor({ output = "HDMI-A-1", mode = "preferred", position = "auto", scale = 1, mirror = "" })
hl.workspace_rule({ workspace = "3", monitor = "HDMI-A-1", persistent = true })
hl.workspace_rule({ workspace = "3" }):set_enabled(false)
```

The Hyprland config itself keeps only the laptop panel's rule.

## Automatic Restore

If a saved snapshot exists and there are no live non-index tmux sessions, `tesseract` restores the snapshot automatically on the next `tesseract` startup.
The installed `tesseract-restore.service` runs the same restore path after the
graphical session environment is ready, before the first delayed snapshot.

Manual commands:

```bash
tesseract restore sessions
tesseract snapshot sessions
```

`tesseract restore sessions` restores missing saved sessions and skips names that
already exist. `tesseract snapshot sessions` saves the current non-index tmux sessions
only when at least one exists. By default, snapshot and restore close or skip
detached sessions other than index and super that have not been accessed for more
than 30 days.
Attached sessions are always protected, and last-access time persists across
tmux server restarts so restoring a session does not reset its age.

If a saved AI pane (Codex, Grok, Claude, or Agy) cannot be resumed, restore falls back to a
shell in the saved working directory and continues restoring the remaining
sessions.

Restore behavior:

- recreates tmux sessions, windows, and pane splits from the latest snapshot (choosing the fresher of `~/.tesseract/state/tesseract.sqlite` and `s3://backups/tesseract.sqlite`, and working offline from the local mirror)
- resumes ordinary Codex panes with `codex resume <thread_id>`
- resumes GLM-via-Codex panes with `codex --profile zai resume <thread_id>`
- resumes Grok panes with `grok --resume <session-id>` (Grok Build TUI sessions in `~/.grok/sessions/`)
- resumes Claude panes with `claude --resume <session-id>`
- resumes Agy panes with `agy --conversation <conversation-id>`
- reopens non-AI panes as shells in the saved working directory
- marks each restored session seen, so the session picker does not show a restart as unseen agent work; work its agents do while they come back up stays seen until the operator attaches the session

This restores tmux layout and AI conversations (Codex, Grok Build, Claude, and Agy). It does not
checkpoint arbitrary in-memory process state mid-flight. Status detection,
Quickshell picker orbits, and the omarchy bar now include both.

### Direct Session

```bash
tesseract attach session super
```

If `super` already exists, `tesseract` attaches to it outside tmux or switches the current client to it inside tmux. If it does not exist yet, `tesseract` creates `super` first and then takes you there.

When killing sessions, `tesseract` moves attached clients off the target session(s) before killing them. If there is no other session available, it creates a temporary fallback session so the kill can complete safely.

## Reboot and shutdown

```bash
tesseract reboot
tesseract shutdown
```

`tesseract reboot` saves first and reboots only when every save succeeded.
`tesseract shutdown` does the same save, then powers off:

1. `tesseract snapshot sessions`, then a checked s3 upload of tesseract's own
   databases (`tesseract`, `tesseract-peers`, `tesseract-desktop`,
   `tesseract-tools`). They live under `$XDG_RUNTIME_DIR`, which a reboot
   empties, so a copy only on local disk is not enough.
2. `nebula keep sweep`, so a database that changed since its last upload is
   marked.
3. `nebula keep flush --timeout 10m`, then `nebula keep status`. Every database
   keep tracks must be caught up.

It prints one line naming what was saved, then runs `sync` and
`systemctl reboot` or `systemctl poweroff`. A failed step, or any keep name
still lagging, is printed and the machine stays up. When polkit or an
inhibitor refuses the power action, the command says so and exits non-zero;
it never forces a reboot or a poweroff. On the next boot
`tesseract-restore.service` restores the sessions from the saved record.

## Clean

`tesseract clean plan` writes what the disk cleaner would remove. `tesseract clean run` and `tesseract clean disk` execute that plan. A missing `~/.tesseract/config/clean.json` removes the built-in cache and session classes. `plan_only` in that file leaves the plan unexecuted. Grok may review the plan and does not delete. The user timer starts a run every day at 05:00.

## Desktop

Tesseract is the layer above Omarchy for every visual change. The personal
Hyprland config, `shell.json`, and personal plugins live under `~/.tesseract`.
`tesseract snapshot rig` saves them, and `tesseract apply rig` writes them
back, installs the tesseract clock, notify, and bar widgets, then matches the
desktop record. A change made in Omarchy's menu is drift, and the hooks run
`tesseract apply rig`.

```bash
tesseract snapshot desktop
tesseract set theme tokyo-night
tesseract set theme ember --from https://github.com/example/omarchy-ember-theme.git
tesseract set font "JetBrainsMono Nerd Font"
tesseract set background ~/Pictures/sky.png
tesseract register plugin acme.weather https://github.com/acme/omarchy-weather.git
tesseract unregister plugin acme.weather
tesseract list desktop
tesseract apply desktop
tesseract snapshot rig
tesseract apply rig
tesseract apply theme
tesseract restore desktop
```

- `snapshot desktop` writes the live theme, font, and background into the
  record. Run it once to start a record.
- `set` runs `omarchy theme set`, `omarchy font set`, or `omarchy theme bg set`
  and records the value only after that command succeeds.
- `register plugin` and `unregister plugin` change the record only.
- The personal Hyprland tree and `shell.json` live in `~/.tesseract/rig`.
  `snapshot rig` copies them there, with the home directory stored as `@HOME@`.
  `apply rig` writes them back, strips any `click` setting from
  `tesseract.clock`, installs `tesseract.clock`, `tesseract.notify`,
  `tesseract.bluetooth`, `tesseract.network`, and the workspace, activity, and
  meter widgets, then installs the plugins listed in `~/.tesseract/config/plugins.json`.
  Left-clicking the clock does nothing.
- `apply desktop` never writes the rig. It adds one guarded `require` line to
  `hyprland.lua` when that line is missing, reloads through
  `omarchy restart hyprctl`, and reports what `hyprctl configerrors` prints.
- `apply desktop` sets only the theme, font, or background that differs,
  points btop at the current Omarchy theme, enables plugins with
  `omarchy plugin enable` or `omarchy plugin add`, and installs the Omarchy
  `post-update`, `theme-set`, and `font-set` hooks that run `apply rig` after
  an update or a menu change.
- `apply theme [<dir>]` writes a theme directory, `./theme` by default, onto
  `~/.config/omarchy/themes/tesseract` and, while tesseract is the live theme,
  onto `~/.local/state/omarchy/current/theme`, the copy Alacritty and the
  background read. It runs neither `install.sh` nor `omarchy theme set`, leaves
  the files `omarchy theme set` generated, and reloads a background on screen
  that is one of the theme's files with `omarchy shell background setInstant`.
  It refuses a directory outside a git worktree, a directory with uncommitted
  changes, and a worktree whose HEAD is not an ancestor of `origin/main`.
  Inside a k2so harness Session the broker stages the Session's `theme/` for the
  operator instead.
- `restore desktop` rebuilds a new machine: theme install then set, font,
  background, plugins, the Hyprland guard line, then `km apply` from the working
  directory's checkout. It stops when the recorded font is not installed. It
  never writes a keyd config; the record holds none.

The record is the sqlite file
`$XDG_RUNTIME_DIR/tesseract-desktop/tesseract-desktop.sqlite`, backed up to
`s3://backups/tesseract-desktop.sqlite` and separate from the session database.
It holds requests and source URLs, never secrets, theme or plugin files, images, windows,
workspaces, or monitors.

## Peers

A managed session is one tmux window whose panes sit side by side. The address of a pane is the session name and its position from the left.

```bash
tesseract manage session abc
tesseract add pane abc
tesseract enforce row abc
tesseract list managed
tesseract resolve peer abc 3
tesseract fork abc 3
tesseract fork abc 3 agy
tesseract list peers
tesseract restart sessions
```

`manage session` marks the session. Its name is letters, digits, `-`, and `_`, with no spaces, and it may end in a digit: `r2d2` is a name, and `r2d2 1` is its first pane. `super` is reserved. New panes are added at the right. A vertical split, a new window, break-pane, or join-pane is put back into that row. Each pane is stamped with a k2so peer id. `resolve peer` reads the live left-to-right order and prints that id. `fork abc 3`, typed in a shell pane, runs `k2so fork abc 3` there, which starts that peer's agent in this pane as a fork with its own worktree. `fork abc 3 agy` runs `k2so fork abc 3 agy` in that same pane. The agent is `claude`, `grok`, `agy`, or `codex`. `list peers` prints every peer's address, what is running there, and its harness Session. A Session that started on an older k2so is marked `stale: restart`. `tesseract restart sessions` restarts every live claude, codex, grok, and agy pane and resumes its conversation. It leaves the pane it was run from, and any pane whose conversation id it cannot read.

Typing `claude`, `codex`, or `grok` in tmux starts the agent in a managed session. The bare name runs `k2so claude` (or `codex`, `grok`), which asks tesseract where the pane is with `tesseract resolve session <pane-id>`. In a work session that is not managed yet, k2so runs `tesseract manage session <name>` first; a name `manage session` refuses is a refusal, and nothing is renamed. Outside tmux, k2so runs the agent in that terminal or pipe and makes no tmux session. `tesseract start session <dir> -- <command>` still makes a detached managed work session named from the directory when something asks (letters, digits, `-`, and `_`, the next free `-2`, `-3` when taken, never `super`), stamps its pane, and runs the command there; with `--attach` the process becomes that session's tmux client. A recorded name holds only while its tmux session is live or the saved snapshot will restore it; otherwise `start session` removes the stale record and takes the name. The super record is never removed. The super session is already managed: k2so stamps a super pane that has no peer with `tesseract stamp pane <pane-id>`, and the agent runs there unconfined.

```bash
tesseract ensure super
```

`ensure super` makes the permanent super session. Once made, it keeps its name, is not killed, and comes back on restore, on attach, and whenever any session closes. Super panes keep red borders and the same background as work panes.

## Slack desk

```bash
tesseract slack show
tesseract slack status
tesseract slack refresh
tesseract slack read <preset> <message_id>
tesseract slack open <preset> <message_id>
```

Accounts stay in the c3po Slack file (`~/.config/c3po/slack/config.json`, or
`~/.config/sluser/config.json` when that is the one present).
`~/.tesseract/config/slack.toml` sets the classifier and the timer:

```toml
model = "grok-4.7"
refresh = "30m"
browser = "/usr/bin/google-chrome-stable"
grok = "grok"
# accounts = "/path/to/config.json"
```

`refresh` is a Go duration. Install maps a trailing `m` to systemd `min` and
enables `tesseract-slack.timer`. Install does not refresh. `SLK_MODEL`,
`SLK_GROK`, `SLK_GLM`, `SLK_CONFIG`, `SLK_BROWSER`, and `SLK_STATE_DIR`
override the file. The classifier runs the real Grok: a bare `grok` is looked
up on PATH past c3po's shims, Omarchy's `agent-accounts/bin` dispatchers, and
account wrappers, and a configured path that is one of those is skipped the
same way, so the refresh never starts `c3po grok` or a tmux session. The board cache is `$XDG_STATE_HOME/tesseract/slack`, or
`~/.local/state/tesseract/slack`. The desk sqlite is `tesseract-slack`,
marked through nebula keep and backed up at
`s3://backups/tesseract-slack.sqlite`. `r2d2 slack` runs `tesseract slack`.

When the desk sqlite is missing, the desk copies a local database left under
the desk's old name, or else restores `tesseract-slack` and, if that backup is
absent, the old backup, then publishes it as `tesseract-slack`. A missing
`board.json` is copied once from the old state directory. The old files and
the old s3 object are left in place. Install disables the old desk timer.

## Agent tools

The Grok, Claude, Codex, and Antigravity TUI themes, Grok memory, the Grok sidebar, the Claude and Antigravity
permission modes, and the Codex key bindings are their own tool kind. They never
go through `tesseract set theme`, the desktop record, or Omarchy; `tesseract set theme`
stays the Omarchy theme. Antigravity `colorScheme` `terminal` follows the terminal
palette, the same way Grok `theme` `terminal` does. Claude stays on `theme` `dark`
and `tui` `fullscreen`.

```bash
tesseract tool snapshot
tesseract tool list
tesseract tool apply codex
tesseract tool vim snapshot
tesseract tool vim apply
tesseract tool set grok theme terminal
tesseract tool set grok vim on
tesseract tool set grok memory on
tesseract tool set grok sidebar off
tesseract tool set grok prompt-bg none
tesseract tool set claude theme dark
tesseract tool set claude tui fullscreen
tesseract tool set claude permission-mode bypassPermissions
tesseract tool set claude skip-permission-prompt on
tesseract tool set codex theme mono-dark
tesseract tool set agy color-scheme terminal
tesseract tool set agy alt-screen always
tesseract tool set agy tool-permission always-proceed
tesseract tool set agy artifact-review always-proceed
tesseract tool bind codex pager scroll_up up,k,ctrl-k
tesseract tool unbind codex composer queue
```

| Tool | File | Owned keys |
| --- | --- | --- |
| Grok | `~/.grok/config.toml` | `[ui] theme`, `[ui] vim_mode`, `[features] terminal_theme`, `[features] sidebar`, `[memory_v2] enabled` |
| Grok | `~/.grok/pager.toml` | `[scrollback.blocks.prompt] bg` |
| Claude | `~/.claude/settings.json` | `theme`, `tui`, `permissions.defaultMode`, `skipDangerousModePermissionPrompt` |
| Codex | `~/.codex/config.toml` | top-level `theme`, `[tui.keymap.global]`, `[tui.keymap.composer]`, `[tui.keymap.pager]` |
| Antigravity | `~/.gemini/antigravity-cli/settings.json` | `colorScheme`, `altScreenMode`, `toolPermission`, `artifactReviewPolicy` |

- `snapshot` with no name reads Grok, Claude, Codex, and Antigravity; `apply`
  with no name writes those four. A missing Antigravity settings file is skipped
  when no tool is named. `set`, `bind`, and `unbind` write the record and then apply that
  one tool. A tool with no rows yet is read from its files first.
- `apply` changes only the owned keys and leaves every other byte alone. It
  never reads Codex's other tables, so provider tokens and hook state stay out
  of the record and the output.
- `~/.claude/keybindings.json` and `~/.gemini/antigravity-cli/keybindings.json`
  are whole files tesseract owns, so their sources are `claude/keybindings.json`
  and `agy/keybindings.json` in this repo and `install.sh` installs them. `tool
  snapshot` and `tool apply` never read or write them, and `tool bind`/`unbind`
  for `claude` and `agy` are refused.
- Only `pager.toml` is created when missing.
  `config.toml` and Claude `settings.json` must exist, or the command fails and
  changes nothing. Naming Antigravity when its settings file is missing also fails.
- Grok has no keybindings file; `vim` is its key setting.
- Grok memory is `[memory_v2] enabled`. `set grok memory on|off` writes `true` or `false`, and apply leaves `[memory] enabled` unchanged.
- Grok sidebar is `[features] sidebar`. `set grok sidebar on|off` writes `true` or `false`. When the key is absent, `tool apply`, `apply desktop`, and `install.sh` write `sidebar = false`.
- When `~/.grok/bin/grok` exists, `tesseract tool apply grok`, `tesseract apply desktop`, and `install.sh` keep `~/.local/bin/grok` linked to `~/.grok/bin/grok` and write `~/.local/state/omarchy/agent-accounts/bin/grok` to select the Omarchy Grok account and directly exec `~/.grok/bin/grok`.
- `chromium/` holds `tesseract-chromium-extension` (keyboard shortcuts and pure-black new tab override), managed policy templates, and `tesseract-ensure-chromium`. `install.sh` and `tesseract apply desktop` materialize them under `~/.tesseract/app/chromium/` and `~/.tesseract/bin/tesseract-ensure-chromium`, pack a locally signed CRX3 and `updates.xml`, and repair `~/.config/chrome-flags.conf` and `/etc/opt/chrome/policies/managed/` while leaving Omarchy's `color.json`, `omarchy.json`, and `omarchy-extensions.json` intact.
- `tool vim snapshot` records `.vimrc`, `.vimrc.d`, `.config/vim`, and the
  `.vim` ftplugin, after, colors, plugin, and syntax directories. `tool vim
  apply` writes those files back. View, undo, and swap files stay local.

The record is the sqlite file
`$XDG_RUNTIME_DIR/tesseract-tools/tesseract-tools.sqlite`, backed up to
`s3://backups/tesseract-tools.sqlite` and separate from the desktop record.

Part of an open-source harness for shipping the smallest inspectable system that agents and operators can run and improve. See also [nebula](https://github.com/ryangerardwilson/nebula), [c3po](https://github.com/ryangerardwilson/c3po), [r2d2](https://github.com/ryangerardwilson/r2d2), [crusade](https://github.com/ryangerardwilson/crusade), [tesseract](https://github.com/ryangerardwilson/tesseract).
