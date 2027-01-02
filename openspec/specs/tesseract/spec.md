# tesseract Specification

## Purpose

Define the public tesseract command: a tmux session browser whose snapshots persist through nebula.
## Requirements
### Requirement: Session snapshots persist through nebula

Tesseract SHALL store session snapshots in a sqlite file it owns, `$XDG_RUNTIME_DIR/tesseract/tesseract.sqlite`, SHALL mirror that file atomically and fsynced to `~/.tesseract/state/tesseract.sqlite`, and SHALL back that file up through nebula's `s3` command to `s3://backups/tesseract.sqlite` after a snapshot that saves at least one session. It MUST NOT call nebula's `sql` command. When the runtime file is missing and no local mirror exists, it SHALL be fetched from s3 before it is opened and a get error other than not found SHALL fail without creating a file. When the runtime file is missing and a local mirror exists, tesseract SHALL try s3 with a bounded timeout and SHALL fall back to the local mirror when s3 is unreachable or has no object; when both exist, tesseract SHALL keep the copy with the later `saved_snapshot.captured_at` (or, for databases without `saved_snapshot`, the local mirror when an unpushed `.pending` marker exists and s3 otherwise). When `SQLX_ROOT` is set, mirroring and s3 SHALL be skipped. The shared code lives in `internal/appdb`.

#### Scenario: A snapshot is written

- **GIVEN** `s3` from nebula is on `PATH`
- **WHEN** tesseract saves a session snapshot
- **THEN** it MUST write the sqlite file `tesseract.sqlite` under the runtime directory
- **AND** it MUST atomically mirror that file to `~/.tesseract/state/tesseract.sqlite`
- **AND** it MUST put that file to `s3://backups/tesseract.sqlite`
- **AND** it MUST NOT call `sql`

#### Scenario: Cold boot offline restores from the local durable mirror

- **GIVEN** `$XDG_RUNTIME_DIR/tesseract/tesseract.sqlite` is missing after power loss
- **AND** `~/.tesseract/state/tesseract.sqlite` holds a saved snapshot
- **AND** `s3 get` fails because the network is unreachable
- **WHEN** tesseract opens the session database to restore sessions
- **THEN** it MUST restore the runtime database from `~/.tesseract/state/tesseract.sqlite`
- **AND** it MUST NOT fail the restore

#### Scenario: Newer local mirror wins over a stale s3 backup

- **GIVEN** `$XDG_RUNTIME_DIR/tesseract/tesseract.sqlite` is missing after an offline power loss
- **AND** `~/.tesseract/state/tesseract.sqlite` holds a snapshot captured later than `s3://backups/tesseract.sqlite`
- **WHEN** tesseract opens the session database
- **THEN** it MUST restore the runtime database from the local mirror rather than overwriting it with the older s3 copy

### Requirement: km is the tesseract binary

The public command `km` SHALL invoke the tesseract binary for keyd sticky-keys actions. There MUST NOT be a separate km product.

#### Scenario: km reports the tesseract version

- **GIVEN** `km` is the installed tesseract binary
- **WHEN** the operator runs `km version`
- **THEN** it MUST print the tesseract version

### Requirement: musica is the tesseract binary

The public command `musica` SHALL invoke the tesseract binary for the player. `tesseract musica` SHALL run that same player. There MUST NOT be a separate musica product or checkout.

#### Scenario: musica reports the tesseract version

- **GIVEN** `musica` is the installed tesseract binary
- **WHEN** the operator runs `musica version`
- **THEN** it MUST print the tesseract version

#### Scenario: The player stays in this module

- **GIVEN** the operator runs `musica serve` or `tesseract musica serve`
- **WHEN** the player command runs
- **THEN** it MUST run from the tesseract binary
- **AND** `github.com/ryangerardwilson/tesseract/player` MUST be the public `Run` package

### Requirement: Inactive sessions are dropped after 30 days
Snapshot and restore SHALL drop a tmux session from the saved snapshot, and SHALL kill it when it is live and detached, only when it has not been accessed for more than 30 days. An attached session, the `index` session, and the `super` session SHALL never be dropped or killed for inactivity. Last-access time SHALL persist across tmux server restarts. Tesseract SHALL NOT delete any file outside its own session snapshot for inactivity.

#### Scenario: A session idle for 29 days stays
- **GIVEN** a detached session last accessed 29 days ago
- **WHEN** tesseract snapshots sessions
- **THEN** the session SHALL still exist and SHALL be in the snapshot

#### Scenario: A session idle for 31 days is dropped
- **GIVEN** a detached session last accessed 31 days ago
- **WHEN** tesseract snapshots sessions
- **THEN** the session SHALL be killed and SHALL NOT be in the snapshot

#### Scenario: Root and index are kept
- **GIVEN** the detached `super` and `index` sessions were last accessed 31 days ago
- **WHEN** tesseract snapshots or restores sessions
- **THEN** both SHALL still exist and SHALL be in the snapshot

#### Scenario: Super and index are kept
- **GIVEN** the detached `super` and `index` sessions were last accessed 31 days ago
- **WHEN** tesseract snapshots or restores sessions
- **THEN** both SHALL still exist and SHALL be in the snapshot

### Requirement: tesseract reboot saves before it reboots
`tesseract reboot` SHALL save, in this order: the session snapshot `tesseract snapshot sessions` writes, followed by an s3 upload of each of tesseract's own runtime databases whose put error is checked; `nebula keep sweep`; and `nebula keep flush` with a wait longer than keep's 20 second default, followed by `nebula keep status`. It SHALL NOT add keep targets or name a host, bucket, or keep path list. When any step fails, or any name keep tracks is not caught up when the wait ends, it SHALL print what failed, naming each lagging database, and SHALL NOT reboot. After a clean save it SHALL print one line naming the session snapshot and each saved database, then run `sync` and `systemctl reboot`. It SHALL NOT force a reboot; a refused `systemctl reboot` SHALL be reported with a non-zero exit. It SHALL NOT print file contents, tokens, or rows.

#### Scenario: A failed snapshot stops the reboot
- **GIVEN** the session snapshot or its upload fails
- **WHEN** the operator runs `tesseract reboot`
- **THEN** the failure SHALL be printed, nebula SHALL NOT be called, and the machine SHALL NOT reboot

#### Scenario: A lagging database stops the reboot
- **GIVEN** `nebula keep status` still shows `nlp` as not `ok` after the flush wait
- **WHEN** the operator runs `tesseract reboot`
- **THEN** `nlp` SHALL be printed and the machine SHALL NOT reboot

#### Scenario: A clean save reboots
- **GIVEN** the snapshot is uploaded and every keep name is `ok` after the flush
- **WHEN** the operator runs `tesseract reboot`
- **THEN** it SHALL print what was saved, run `sync`, and then run `systemctl reboot`

#### Scenario: A refused reboot is reported
- **GIVEN** a clean save and polkit refuses `systemctl reboot`
- **WHEN** the operator runs `tesseract reboot`
- **THEN** it SHALL say the reboot was refused and exit non-zero

### Requirement: Quickshell list reports unseen agent work

`tesseract quickshell list` SHALL report `agent_unseen` (`0` or `1`) on every session object. It MUST be `1` only when `agent_total` is above 0, `agent_working` is 0, and the session's saved `agent_settled_at` is later than its saved `agent_seen_at`. Each list poll MUST set `agent_seen_at` to the current unix second while the session is attached and leave it unchanged while detached, except under the restore rule below. Restoring a session MUST mark it seen at that moment: `agent_seen_at` MUST become at least `agent_settled_at`. A restart MUST treat the sessions it restored as seen until the operator attaches them: until a list poll sees a restored session attached, work that starts and stops in it MUST NOT make it unseen and `agent_seen_at` MUST stay at least `agent_settled_at`, because the working state saved before the restore and the work its agents do while they come back up detached are part of the restore. An idle poll MUST NOT end the restore. The list poll that first sees a restored session attached MUST end the restore and set `agent_seen_at` to that poll's time. After that, work that starts and stops while the session is detached MUST be unseen as usual. Restore MUST NOT change the agent values of a session it did not restore. It MUST set `agent_settled_at` to the current unix second when the session goes from working to not working, MUST NOT move it on later idle polls, and MUST clear it when the session has no agent panes. Both values MUST live with the session in the tesseract sqlite snapshot, and a snapshot rewrite MUST keep the values the list poll already recorded.

#### Scenario: Work finishes while detached

- **GIVEN** a detached session whose agent was working on the previous list poll
- **WHEN** a list poll sees no agent working in that session
- **THEN** `agent_settled_at` MUST become the poll time
- **AND** that session MUST report `agent_unseen` 1

#### Scenario: Work finishes while attached

- **GIVEN** an attached session whose agent was working on the previous list poll
- **WHEN** a list poll sees no agent working in that session
- **THEN** `agent_seen_at` MUST be at least `agent_settled_at`
- **AND** that session MUST report `agent_unseen` 0

#### Scenario: Attaching after the work settled

- **GIVEN** a session that reports `agent_unseen` 1
- **WHEN** the operator attaches it and the next list poll runs
- **THEN** that session MUST report `agent_unseen` 0

#### Scenario: Working wins

- **GIVEN** a session with an earlier `agent_settled_at` later than its `agent_seen_at`
- **WHEN** a list poll sees an agent working in that session
- **THEN** that session MUST report `agent_unseen` 0

#### Scenario: A restart restores sessions

- **GIVEN** saved sessions whose agents were working when the computer shut down
- **WHEN** restore brings them back detached, a list poll sees their agents idle while they start, a later list poll sees them working, and a later list poll sees them idle again
- **THEN** each restored session MUST report `agent_unseen` 0
- **AND** a saved session that restore skipped because it was already live MUST keep reporting its own `agent_unseen`

#### Scenario: Work settles after a restore

- **GIVEN** a restored session that a list poll has seen attached since the restore
- **WHEN** its agent works and then stops while the session is detached
- **THEN** that session MUST report `agent_unseen` 1

#### Scenario: Attaching ends a restore

- **GIVEN** a restored session that no list poll has seen attached since the restore
- **WHEN** a list poll sees it attached
- **THEN** that poll MUST end the restore and set `agent_seen_at` to the poll time
- **AND** that session MUST report `agent_unseen` 0

#### Scenario: A snapshot rewrites the session rows

- **GIVEN** a list poll has recorded `agent_settled_at` and `agent_seen_at` for a session
- **WHEN** a snapshot rewrites the session table
- **THEN** both values MUST be unchanged afterwards

### Requirement: km apply installs keyd.config from a clean commit on main

The source of the keyd config SHALL be `keyd/keyd.config` in a tesseract checkout: the one named by `km apply <checkout>` or `km config <checkout>`, or the git worktree that holds the working directory. `km apply` and `tesseract km apply` SHALL install it to `/etc/keyd/sticky_keys.conf` and reload keyd only when the checkout is a git worktree, `keyd/keyd.config` has no uncommitted change, and HEAD is an ancestor of `origin/main`; otherwise they MUST fail and install nothing. `km config` SHALL open that file in the editor. Neither SHALL read or write `~/.config/km/keyd.config` or store the config in any record. The gate SHALL live in `internal/cli`; the keyd package MUST import no module package.

#### Scenario: A committed config on main is installed

- **GIVEN** a checkout whose HEAD is `origin/main` with `keyd/keyd.config` committed
- **WHEN** the operator runs `km apply <checkout>`
- **THEN** it MUST run `install -Dm644 <checkout>/keyd/keyd.config /etc/keyd/sticky_keys.conf`
- **AND** `tesseract list desktop` MUST print no keyd row

#### Scenario: An edited or unlanded config is refused

- **GIVEN** `keyd/keyd.config` has an uncommitted edit, or HEAD is a commit `origin/main` does not contain
- **WHEN** the operator runs `km apply <checkout>`
- **THEN** the command MUST fail and MUST NOT run `install` or `keyd reload`

### Requirement: install.sh installs the owned files only from a clean commit on main

A whole file tesseract owns, which no other program writes, SHALL live in git and SHALL be installed only from a clean commit that is an ancestor of `origin/main`. When the directory `install.sh` runs from holds `hypr/tesseract.lua`, `install.sh` SHALL, before it copies a binary, refuse unless that directory is a git worktree, `hypr/tesseract.lua`, `hypr/launch-chromium-devtools.sh`, `claude/keybindings.json`, `agy/keybindings.json`, `alacritty/alacritty.toml`, and `zathura/zathurarc` have no uncommitted change, and HEAD is an ancestor of `origin/main`. It SHALL install `hypr/tesseract.lua` to `~/.config/hypr/tesseract.lua` with each `@HOME@` replaced by `$HOME`, `hypr/launch-chromium-devtools.sh` to `~/.config/hypr/launch-chromium-devtools.sh` with mode 0755, `claude/keybindings.json` to `~/.claude/keybindings.json`, `agy/keybindings.json` to `~/.gemini/antigravity-cli/keybindings.json` with mode 0644, `alacritty/alacritty.toml` to `~/.config/alacritty/alacritty.toml` with mode 0644, and `zathura/zathurarc` to `~/.config/zathura/zathurarc` with mode 0644. The repo MUST NOT hold a secret, a token, a private key, or a `/home/<user>` path in those files or in `keyd/keyd.config`. Sqlite MUST NOT hold the bytes of any of them.

#### Scenario: The owned files are installed with HOME expanded

- **GIVEN** a clean checkout on `origin/main`
- **WHEN** the operator runs `./install.sh from <binary>` with a binary built from a commit on `origin/main`
- **THEN** `~/.config/hypr/tesseract.lua` MUST equal `hypr/tesseract.lua` with `@HOME@` replaced by the home directory
- **AND** `~/.claude/keybindings.json` MUST equal `claude/keybindings.json`
- **AND** `~/.gemini/antigravity-cli/keybindings.json` MUST equal `agy/keybindings.json`
- **AND** `~/.config/alacritty/alacritty.toml` MUST equal `alacritty/alacritty.toml`
- **AND** `~/.config/zathura/zathurarc` MUST equal `zathura/zathurarc`

#### Scenario: Uncommitted owned files stop the install

- **GIVEN** `hypr/tesseract.lua`, `agy/keybindings.json`, `alacritty/alacritty.toml`, or `zathura/zathurarc` has an uncommitted edit
- **WHEN** the operator runs `./install.sh from <path>`
- **THEN** the installer MUST fail and MUST NOT write `~/.config/hypr/tesseract.lua`, `~/.gemini/antigravity-cli/keybindings.json`, `~/.config/alacritty/alacritty.toml`, or `~/.config/zathura/zathurarc`

### Requirement: install.sh from a local binary needs its commit on main

`install.sh from <file>` SHALL ask the binary for the commit it was built from with `<file> __commit`, which prints the full `vcs.revision` of the Go build, or nothing when the build has no VCS stamp or `vcs.modified` is true. The installer MUST refuse, before it copies anything, a binary that prints no 40-hex commit, a commit the installer's checkout does not hold, or a commit that is not an ancestor of `origin/main`. `install.sh from <directory>` SHALL stay the checkout path and SHALL keep requiring `c3po version check`.

#### Scenario: A binary with no commit is refused

- **GIVEN** a binary whose `__commit` prints nothing
- **WHEN** the operator runs `./install.sh from <binary>`
- **THEN** the installer MUST fail naming the missing commit
- **AND** `~/.tesseract/bin/tesseract` MUST NOT be written

#### Scenario: A binary off main is refused

- **GIVEN** a binary built from a commit `origin/main` does not contain
- **WHEN** the operator runs `./install.sh from <binary>`
- **THEN** the installer MUST fail and MUST NOT install the binary

### Requirement: A release is tagged only from origin/main

`push_release_upgrade.sh` SHALL fetch `origin main` and SHALL release only when the tree is clean and HEAD is the commit `origin/main` points at. Otherwise it MUST fail before it runs tests, builds, pushes, or tags. It MUST NOT push or tag a task branch.

#### Scenario: A task branch is not released

- **GIVEN** a clean task branch one commit ahead of `origin/main`
- **WHEN** the operator runs `./push_release_upgrade.sh`
- **THEN** it MUST fail naming `origin/main`
- **AND** no tag MUST be created or pushed

### Requirement: install.sh replaces the binary by rename

`install.sh from <directory>` SHALL build `./cmd/tesseract` to a temp file in `~/.tesseract/bin` and SHALL rename that file onto `~/.tesseract/bin/tesseract`. `install.sh from <file>` SHALL copy the binary to a temp file in that directory and SHALL rename it onto `~/.tesseract/bin/tesseract`. The installer MUST NOT write the live binary in place. When the build or the copy fails, the installed binary SHALL stay as it was.

#### Scenario: A source install renames the new binary into place

- **GIVEN** a clean checkout on `origin/main`
- **WHEN** the operator runs `./install.sh from <checkout>`
- **THEN** `~/.tesseract/bin/tesseract` SHALL be the newly built binary
- **AND** the installer SHALL NOT have written that path until the rename

#### Scenario: A failed build leaves the installed binary

- **GIVEN** `~/.tesseract/bin/tesseract` is already installed
- **WHEN** `./install.sh from <checkout>` fails while building
- **THEN** the installed binary SHALL be unchanged

### Requirement: tesseract shutdown saves before it powers off

`tesseract shutdown` SHALL save with the same steps, in the same order, as `tesseract reboot`. When any step fails, or any name keep tracks is not caught up when the wait ends, it SHALL print what failed, naming each lagging database, and SHALL NOT power off. After a clean save it SHALL print one line naming the session snapshot and each saved database, then run `sync` and `systemctl poweroff`. It SHALL NOT force a poweroff; a refused `systemctl poweroff` SHALL be reported with a non-zero exit. It SHALL NOT print file contents, tokens, or rows. `tesseract reboot` SHALL still reboot.

#### Scenario: A failed snapshot stops the shutdown
- **GIVEN** the session snapshot or its upload fails
- **WHEN** the operator runs `tesseract shutdown`
- **THEN** the failure SHALL be printed, nebula SHALL NOT be called, and the machine SHALL NOT power off

#### Scenario: A lagging database stops the shutdown
- **GIVEN** `nebula keep status` still shows `nlp` as not `ok` after the flush wait
- **WHEN** the operator runs `tesseract shutdown`
- **THEN** `nlp` SHALL be printed and the machine SHALL NOT power off

#### Scenario: A clean save powers off
- **GIVEN** the snapshot is uploaded and every keep name is `ok` after the flush
- **WHEN** the operator runs `tesseract shutdown`
- **THEN** it SHALL print what was saved, run `sync`, and then run `systemctl poweroff`

#### Scenario: A refused poweroff is reported
- **GIVEN** a clean save and polkit refuses `systemctl poweroff`
- **WHEN** the operator runs `tesseract shutdown`
- **THEN** it SHALL say the poweroff was refused and exit non-zero

### Requirement: Tesseract config lives in the tesseract home

Tesseract config SHALL live in `~/.tesseract/config`. The desk list SHALL be `~/.tesseract/config/desks.json`, unless `TESSERACT_DESKS` names another file. The Slack desk config SHALL be `~/.tesseract/config/slack.toml`. Install SHALL create `~/.tesseract/config`. When `~/.tesseract/config/desks.json` is absent and `~/.config/tesseract/desks.json` exists, install SHALL move that file to the new path. When `~/.tesseract/config/slack.toml` is absent and `~/.config/tesseract/slack.toml` exists, install SHALL move that file to the new path. Install MUST NOT leave `~/.config/tesseract` as the config directory.

#### Scenario: Install moves the old desk file

- **GIVEN** `~/.config/tesseract/desks.json` exists and `~/.tesseract/config/desks.json` does not
- **WHEN** the operator installs tesseract
- **THEN** `~/.tesseract/config/desks.json` MUST hold that desk list
- **AND** `~/.config/tesseract/desks.json` MUST be gone

#### Scenario: Slack refresh reads the new config

- **GIVEN** `~/.tesseract/config/slack.toml` sets `refresh = "15m"`
- **WHEN** the operator installs tesseract
- **THEN** the Slack timer MUST use that refresh interval

### Requirement: Tesseract checkpoints sessions before sleep and on low battery

`tesseract watch sleep` SHALL watch `org.freedesktop.login1.Manager` `PrepareForSleep` signals and, on `boolean true`, SHALL run a bounded-timeout session snapshot, mirror all existing own runtime databases (`tesseract`, `tesseract-peers`, `tesseract-desktop`, `tesseract-tools`) to `~/.tesseract/state/`, flush disk buffers, and exit 0 so a `systemd-inhibit --what=sleep --mode=delay` wrapper releases the sleep lock promptly. `install.sh` SHALL install `tesseract-sleep-snapshot.service` running `tesseract watch sleep` under `systemd-inhibit --what=sleep --mode=delay`, SHALL install `~/.config/omarchy/hooks/battery-low.d/tesseract-snapshot` to checkpoint sessions and flush `nebula keep` on low battery, SHALL set `tesseract-snapshot.timer` to 5 minutes, and SHALL configure `tesseract-restore.service` with `Restart=on-failure`.

#### Scenario: PrepareForSleep triggers a bounded checkpoint and exits

- **GIVEN** `tesseract watch sleep` is reading `PrepareForSleep` events
- **WHEN** `boolean true` is received
- **THEN** tesseract MUST snapshot live sessions, mirror existing runtime databases locally, and exit 0 without waiting indefinitely on an offline s3 upload

#### Scenario: Installer writes sleep service, low-battery hook, 5-minute timer, and restore retry

- **GIVEN** a clean checkout on `origin/main`
- **WHEN** the operator runs `./install.sh from <binary>`
- **THEN** `~/.config/systemd/user/tesseract-sleep-snapshot.service` MUST run `systemd-inhibit` with `--what=sleep --mode=delay` and `tesseract watch sleep`
- **AND** `~/.config/omarchy/hooks/battery-low.d/tesseract-snapshot` MUST exist and be executable
- **AND** `~/.config/systemd/user/tesseract-snapshot.timer` MUST use `5min`
- **AND** `~/.config/systemd/user/tesseract-restore.service` MUST set `Restart=on-failure`

### Requirement: Snapshot and restore preserve claude and agy panes

`tesseract snapshot sessions` SHALL record live `claude` panes with kind `claude` and their conversation id (from `--resume`/`-r`, `~/.claude/sessions/<pid>.json`, or open project transcript file descriptors), and live `agy` panes with kind `agy` and their conversation id (from open conversation/presence file descriptors or `--conversation`/`--resume`/`-r`). `tesseract restore sessions` SHALL restore `claude` panes with `claude --resume <id>` and `agy` panes with `agy --conversation <id>` in their saved working directory, wrapped in the login-shell fallback. Opening a schema version 3 snapshot database SHALL migrate `pane_snapshot` to version 4 in one transaction while keeping all existing rows, `peer_id`, and harness columns intact.

#### Scenario: Claude and agy panes survive snapshot and restore

- **GIVEN** a live tmux session with a `claude` pane holding session `c1` and an `agy` pane holding conversation `a1`
- **WHEN** tesseract snapshots sessions and later restores them
- **THEN** the `claude` pane SHALL restore with `claude --resume 'c1'` in its saved directory
- **AND** the `agy` pane SHALL restore with `agy --conversation 'a1'` in its saved directory

#### Scenario: Version 3 database upgrades cleanly to version 4

- **GIVEN** a version 3 `tesseract.sqlite` containing panes with `peer_id` and harness columns
- **WHEN** tesseract opens the database
- **THEN** `PRAGMA user_version` SHALL become `4`
- **AND** existing rows, `peer_id`, and harness columns SHALL be preserved
- **AND** `pane_snapshot` SHALL accept `claude` and `agy` kinds

### Requirement: Tesseract keeps a live WAYLAND_DISPLAY in tmux sessions and restored panes

`install.sh` SHALL configure `~/.config/systemd/user/tesseract-restore.service` with `After=graphical-session.target` so session restore starts after the graphical session environment (including `PATH` and `WAYLAND_DISPLAY`) is imported.

When restoring sessions, starting a managed session, ensuring `super`, restarting agent panes, or forking a pane, tesseract SHALL resolve a live Wayland socket (`WAYLAND_DISPLAY` when accepting connections, or the first live `$XDG_RUNTIME_DIR/wayland-*` Unix socket skipping `*.lock`), SHALL update `api.Env["WAYLAND_DISPLAY"]`, and SHALL update tmux's global `WAYLAND_DISPLAY` environment so tmux sessions, respawned panes, copy-mode `wl-copy`, and launched `k2so` brokers inherit the live Wayland display.

#### Scenario: Restore service orders after graphical-session.target
- **GIVEN** a clean checkout on `origin/main`
- **WHEN** the operator runs `./install.sh from <binary>`
- **THEN** `~/.config/systemd/user/tesseract-restore.service` MUST set `After=graphical-session.target`

#### Scenario: SyncWaylandDisplay repairs unset or stale WAYLAND_DISPLAY on tmux
- **GIVEN** `api.Env` has `WAYLAND_DISPLAY` unset or pointing to a dead `wayland-0`
- **AND** `$XDG_RUNTIME_DIR` contains a live Unix socket `wayland-1` alongside `wayland-1.lock`
- **WHEN** `api.SyncWaylandDisplay()` runs
- **THEN** `api.Env["WAYLAND_DISPLAY"]` SHALL be set to `wayland-1`
- **AND** tmux's global `WAYLAND_DISPLAY` environment SHALL be set to `wayland-1`

### Requirement: mf watch battery safely shuts down at or below 5% battery when not charging

`mf watch battery` SHALL monitor `/sys/class/power_supply` (or `POWER_SUPPLY_DIR` when overridden) and, whenever a battery is present with capacity `<= 5` (`0..5`) and the laptop is not charging (no `Mains` supply with `online == 1` and battery status neither `Charging` nor `Full`), SHALL run a bounded emergency shutdown sequence:
- Notify the operator with critical urgency that battery is critical and shutdown is starting.
- Run a bounded-timeout tmux session snapshot and mirror all existing own runtime databases (`tesseract`, `tesseract-peers`, `tesseract-desktop`, `tesseract-tools`) locally to `~/.mf/state/`.
- Best-effort run `nebula keep sweep` and `nebula keep flush --timeout 15s`, logging failures without blocking poweroff.
- Run `sync`.
- Re-check power state immediately before powering off; if the laptop is now charging, cancel poweroff, notify the operator, and re-arm.
- Otherwise run `systemctl poweroff`.

Desktop hosts without a readable `BAT*` power supply SHALL be a no-op. `install.sh` SHALL install and enable `~/.config/systemd/user/mf-battery-guard.service` running `mf watch battery` under `default.target`.

#### Scenario: Battery at or below 5% while discharging triggers bounded safe shutdown

- **GIVEN** a laptop with `BAT0/capacity = 5`, `BAT0/status = Discharging`, and `AC/online = 0`
- **WHEN** `mf watch battery` evaluates power state
- **THEN** it MUST notify, snapshot sessions and mirror runtime databases, attempt bounded `nebula keep sweep` and `nebula keep flush`, run `sync`, re-check charging state, and run `systemctl poweroff` even if `nebula` is offline

#### Scenario: Charging at or below 5% does not shut down

- **GIVEN** a laptop with `BAT0/capacity = 4` and `AC/online = 1` (or `BAT0/status = Charging`)
- **WHEN** `mf watch battery` evaluates power state
- **THEN** it MUST NOT snapshot or run `systemctl poweroff`

#### Scenario: Plugging in charger during save cancels poweroff

- **GIVEN** a laptop starts emergency shutdown at `BAT0/capacity = 5` while discharging
- **AND** `AC/online` becomes `1` before the final pre-poweroff check
- **WHEN** the save phase completes
- **THEN** it MUST cancel `systemctl poweroff`, notify the operator, and remain running

#### Scenario: Installer installs and enables mf-battery-guard.service

- **GIVEN** a clean checkout on `origin/main`
- **WHEN** the operator runs `./install.sh from <binary>`
- **THEN** `~/.config/systemd/user/mf-battery-guard.service` MUST run `mf watch battery` under `default.target`
- **AND** `install.sh` MUST enable and restart `mf-battery-guard.service`

### Requirement: Reboot and shutdown preserve and restore tiled workspace applications
When running inside a live Hyprland session (`HYPRLAND_INSTANCE_SIGNATURE` set), `mf reboot` and `mf shutdown` MUST snapshot the tiled Hyprland workspace layout with `pending_restore: true` before invoking `systemctl reboot` or `systemctl poweroff`, and MUST refuse the power action if that snapshot fails. When running headless without Hyprland, `mf reboot` and `mf shutdown` MUST proceed without failing on workspace capture.

`install.sh` MUST install and enable `mf-space-restore.service` ordered after `graphical-session.target` and `mf-restore.service` (gated by `ConditionEnvironment=HYPRLAND_INSTANCE_SIGNATURE`) to execute `mf space restore --pending` on login so tmux sessions are restored before tiled workspace applications reattach and tile into place.

#### Scenario: Reboot refuses power action if live Hyprland layout snapshot fails
- **GIVEN** `HYPRLAND_INSTANCE_SIGNATURE` is set and Hyprland layout snapshotting returns an error
- **WHEN** the user runs `mf reboot`
- **THEN** `mf reboot` MUST report the error, exit non-zero, and MUST NOT run `systemctl reboot`

#### Scenario: Post-reboot login restores tmux sessions before replaying tiled apps
- **GIVEN** `mf reboot` saved both tmux sessions and `~/.mf/state/workspace-layout.json` with `pending_restore: true`
- **WHEN** the graphical Hyprland session starts on next login
- **THEN** `mf-restore.service` MUST restore tmux sessions first and `mf-space-restore.service` MUST then run `mf space restore --pending` to restore every workspace's tiled applications in their exact positions

### Requirement: Reboot persists active Musica playback for post-login resume

`mf reboot` and `mf shutdown` SHALL snapshot any active Musica playback state with `pending_restore: true` (and clear stale pending state when idle) before flushing `nebula keep` and invoking `systemctl`. If saving the Musica snapshot fails, the power action MUST be refused. `install.sh` SHALL install and enable `mf-musica-restore.service` ordered after `graphical-session.target`, `pipewire.service`, `pipewire-pulse.service`, and `wireplumber.service` to run `mf r3x restore --pending` on graphical login.

#### Scenario: Reboot saves active Musica track before power action

- **GIVEN** Musica is playing a track when `mf reboot` runs
- **WHEN** `mf reboot` executes its save sequence
- **THEN** it MUST persist the Musica resume snapshot with `pending_restore: true` before invoking `systemctl reboot`
- **AND** if persisting the snapshot fails it MUST refuse to reboot

