# managed-sessions Specification

## Purpose
TBD - created by archiving change add-managed-sessions. Update Purpose after archive.
## Requirements
### Requirement: A managed session is recorded
Tesseract SHALL keep each managed session in the `tesseract-peers` sqlite file with a stable id, a name unique among records, a kind of `work` or `super`, and when it was created. `tesseract manage session <name>` SHALL record a live session as kind `work` and SHALL set the tmux session options `@tesseract_managed` and `@tesseract_kind`. Marking an already managed session SHALL keep its id.

#### Scenario: A session becomes managed
- **GIVEN** a live session `abc` with one window
- **WHEN** the operator runs `tesseract manage session abc`
- **THEN** `tesseract list managed` SHALL print `abc` with kind `work` and an id
- **AND** the session option `@tesseract_managed` SHALL be `1`

#### Scenario: A second mark keeps the id
- **GIVEN** `abc` is managed
- **WHEN** the operator runs `tesseract manage session abc` again
- **THEN** its id SHALL be unchanged

### Requirement: Managed names are addressable
A managed session name SHALL be unique among live sessions, SHALL hold only letters, digits, `-`, and `_` (so no whitespace), MAY end in a digit, and SHALL NOT be `super` or `index`. A name that breaks the rule SHALL be refused with a non-zero exit and nothing recorded. An address SHALL stay two words, the name and the position, so `r2d2 1` is position 1 of `r2d2`.

#### Scenario: A trailing digit is accepted
- **WHEN** the operator runs `tesseract manage session r2d2`
- **THEN** the command SHALL exit zero and record `r2d2`
- **AND** `tesseract resolve peer r2d2 1` SHALL print the peer of its first pane

#### Scenario: root is reserved
- **WHEN** the operator runs `tesseract manage session root`
- **THEN** the command SHALL exit zero and record `root`

#### Scenario: super is reserved
- **WHEN** the operator runs `tesseract manage session super`
- **THEN** the command SHALL exit non-zero

### Requirement: A managed session is one row of panes
A managed session SHALL have one window whose panes sit side by side. `tesseract add pane <session> [<dir>]` SHALL add a pane at the right of the row. In a managed session the bindings SHALL refuse a vertical split, a new window, and break-pane. The session SHALL carry hooks that run `tesseract enforce row <session>` after a split, a new window, and a window linked into it. `tesseract enforce row <session>` SHALL kill each pane outside the row that has no peer stamp, SHALL join a stamped pane in another window back at the right, and SHALL lay the window out even-horizontal. A session with more than one window SHALL be refused by `manage session`. Unmanaged sessions SHALL keep their bindings.

#### Scenario: A vertical split is undone
- **GIVEN** `abc` is managed with two panes in a row
- **WHEN** a vertical split adds a third pane below one of them
- **AND** `tesseract enforce row abc` runs
- **THEN** `abc` SHALL have two panes, side by side

#### Scenario: A new window is undone
- **GIVEN** `abc` is managed
- **WHEN** a new window is opened in `abc` and `tesseract enforce row abc` runs
- **THEN** `abc` SHALL have one window

#### Scenario: A pane is added at the right
- **GIVEN** `abc` is managed with one pane
- **WHEN** the operator runs `tesseract add pane abc`
- **THEN** `abc` SHALL have two panes side by side and the new one SHALL be rightmost

#### Scenario: Two windows cannot be marked
- **GIVEN** a live session `two` with two windows
- **WHEN** the operator runs `tesseract manage session two`
- **THEN** the command SHALL exit non-zero

### Requirement: Each pane of a managed session is a stamped peer
Every pane of a managed session SHALL carry a peer id from `k2so harness peer open`, with `--super` in the super session, as the tmux pane option `@peer_id`. A pane SHALL be stamped when `manage session`, `add pane`, or `enforce row` finds it without one. A pane running only a shell SHALL still be stamped and SHALL count for position.

#### Scenario: A new pane is stamped
- **GIVEN** `abc` is managed
- **WHEN** the operator runs `tesseract add pane abc`
- **THEN** the new pane SHALL carry a peer id that k2so printed

### Requirement: An address resolves to a peer id at send time
`tesseract resolve peer <session> <position>` SHALL print the peer id of the pane at that position, 1 being the leftmost, read from tmux's live left-to-right order. It SHALL fail when the session is not a live managed session or has no pane at that position. `tesseract resolve pane <pane-id>` SHALL print the pane's peer id and SHALL fail outside a managed session. Position SHALL NOT be stored.

#### Scenario: An address moves when a pane closes
- **GIVEN** `abc` has peers p1, p2, p3 from left to right
- **WHEN** the pane of p2 is closed
- **THEN** `tesseract resolve peer abc 2` SHALL print p3
- **AND** `tesseract resolve peer abc 3` SHALL fail

### Requirement: A peer id survives snapshot and restore
The pane snapshot SHALL keep `harness_session_id`, `worktree`, `scratch_dir`, and `leases` and SHALL add `peer_id`. Restore SHALL stamp each saved `peer_id` on the pane it makes for it, and `restore sessions` and `attach session` SHALL put each managed record's options, hooks, and row back on its live session without opening new peers for restored panes.

#### Scenario: Restore keeps the ids
- **GIVEN** `abc` has peers p1 and p2 and a snapshot was taken
- **WHEN** `abc` is killed and the saved sessions are restored
- **THEN** `tesseract resolve peer abc 1` SHALL print p1 and `abc 2` SHALL print p2
- **AND** no new peer SHALL be opened

### Requirement: Tesseract places a peer and grants links by address
`tesseract locate peer <peer-id>` SHALL print the peer's live address. `tesseract grant link`, `tesseract revoke link`, and `tesseract list links` SHALL be unknown commands.

#### Scenario: Grant by address
- **GIVEN** `abc 2` is p3 and `xyz 1` is p2
- **WHEN** the operator runs `tesseract grant link abc 2 xyz 1 task`
- **THEN** the command SHALL exit non-zero

#### Scenario: Grant an ask link
- **GIVEN** `abc 1` is p1 and `xyz 1` is p2
- **WHEN** the operator runs `tesseract grant link abc 1 xyz 1 ask`
- **THEN** the command SHALL exit non-zero

### Requirement: The peer view shows each peer through c3po
`tesseract list peers [--json]` SHALL print every peer of every live managed session in left-to-right order with its live address, peer id, kind, what runs in its pane, and its harness Session. The kind and Session SHALL come from `k2so harness peer status --json`, and tesseract SHALL store none of them. The view SHALL NOT print an inbox count or a task count.

#### Scenario: Counts beside addresses
- **GIVEN** `abc 1` is peer p1 and k2so reports p1 with session s1
- **WHEN** the operator runs `tesseract list peers`
- **THEN** the first line SHALL show `abc 1`, p1, and session s1
- **AND** the line SHALL NOT show an inbox count or a task count

### Requirement: The peer view marks stale Sessions
`tesseract list peers` SHALL mark a peer whose harness Session k2so reports stale with `stale: restart`, and `--json` SHALL carry `stale`. Tesseract SHALL NOT restart the Session.

#### Scenario: A peer on an older harness
- **GIVEN** k2so reports peer p1's Session stale
- **WHEN** the operator runs `tesseract list peers`
- **THEN** p1's line SHALL end with `stale: restart`

### Requirement: An agent outside tmux gets its own managed session
`tesseract start session <dir> [--attach] [--env NAME=VALUE]... -- <command...>` SHALL make a new detached tmux session in the directory and mark it a managed work session, which stamps its pane. It SHALL then run the command in that pane, in the directory, with each `--env` added, and print the session name and pane id. The name SHALL be the directory's last element with each run of characters other than letters, digits, `-`, and `_` made `-`, with none at either end, or `agent` when nothing is left. When that name is reserved, live, or already recorded, it SHALL be followed by the first free `-2`, `-3`, and so on. A recorded name SHALL count as already recorded only while its tmux session exists or the saved snapshot holds a session of that name for restore to bring back; records SHALL first follow sessions renamed in tmux. A recorded work name with neither SHALL be free, and its `managed_session` row SHALL be removed when `start session` takes the name, so the new session gets a new record. The super record SHALL never be removed. The name SHALL never be `super` or `index`. With `--attach`, the process SHALL become the new session's tmux client. No other live session SHALL be killed, renamed, or rearranged. A missing directory, a missing command, or an `--env` without `=` SHALL be refused.

#### Scenario: A session for a repository
- **WHEN** a caller runs `tesseract start session /src/my repo.x --env FOO=bar -- k2so claude`
- **THEN** a managed work session `my-repo-x` SHALL run `k2so claude` with `FOO=bar` in `/src/my repo.x`
- **AND** a second start for the same directory SHALL make `my-repo-x-2`

#### Scenario: A directory named root
- **WHEN** a caller starts a session for a directory named `root`
- **THEN** the session SHALL be named `root`

#### Scenario: A directory named super
- **WHEN** a caller starts a session for a directory named `super`
- **THEN** the session SHALL be named `super-2` and the super session SHALL be untouched

#### Scenario: A recorded name whose session is gone
- **GIVEN** `my-repo-x` and `my-repo-x-2` are recorded, `my-repo-x-2` is live, and no tmux session or saved snapshot entry is named `my-repo-x`
- **WHEN** a caller starts a session for `/src/my repo.x`
- **THEN** the session SHALL be named `my-repo-x`, with a new record in place of the old row
- **AND** `my-repo-x-2` SHALL keep its record

#### Scenario: A name restore brings back
- **GIVEN** `abc` is recorded and held in the saved snapshot, and no tmux session `abc` exists yet
- **WHEN** a caller starts a session for a directory named `abc`
- **THEN** the session SHALL be named `abc-2` and the record of `abc` SHALL stay for restore

### Requirement: tesseract fork hands a peer's agent to c3po in this pane
`tesseract fork <session> <position>` SHALL take the same address as `tesseract resolve peer`. It SHALL refuse, with a non-zero exit and nothing created, a missing or extra word, a position that is not a positive number, a process with `C3PO_SESSION` set, a process outside tmux, a `TMUX_PANE` that is not a live pane, and an address `tesseract resolve peer` refuses. The session `super` SHALL be a valid source. Otherwise it SHALL exec `k2so fork <session> <position>` in its own process, so the agent k2so starts takes this pane. It SHALL NOT call `tesseract fork` back, create a tmux session, split a pane, or kill, move, or close a pane. k2so SHALL start the agent.

`tesseract fork <session> <position> <agent>` SHALL accept only `claude`, `grok`, `agy`, or `codex` as `<agent>`. It SHALL refuse, with a non-zero exit and no pane, peer, or session created: an unknown agent, extra words, a position that is not a positive number, a process with `C3PO_SESSION` set, a process outside tmux, a `TMUX_PANE` that is not a live pane, an address `tesseract resolve peer` refuses, or a source that `k2so fork --check <session> <position> <agent>` refuses. The session `super` SHALL be a valid source. Before starting the agent, it SHALL verify the source and conversation with `k2so fork --check <session> <position> <agent>`. When the check succeeds, it SHALL exec `k2so fork <session> <position> <agent>` in its own process, so the agent takes this pane. It SHALL NOT add a pane, create a tmux session, or print a pane id. The source pane SHALL keep running when this pane is not that source pane.

The managed tmux source (`tmux/tmux.conf.d/40-pane-controls.conf`) prefix menu (`bind f`) SHALL resolve the active pane's managed session and position and SHALL start `tesseract fork <session> <position> <agent>` in a new pane beside the active pane, with choices `claude`, `codex`, `grok`, and `agy`, so the active pane keeps running.

`tesseract continue` SHALL NOT be a command.

#### Scenario: A fork from another managed session
- **GIVEN** managed sessions `abc` and `xyz`, with this pane in `xyz`
- **WHEN** the operator runs `tesseract fork abc 1`
- **THEN** tesseract SHALL exec `k2so fork abc 1`
- **AND** no tmux session SHALL be created

#### Scenario: A missing position
- **WHEN** the operator runs `tesseract fork abc`
- **THEN** it SHALL exit non-zero and SHALL NOT run k2so or create a session

#### Scenario: Root is not a target
- **GIVEN** pane `super 1` resolves to a live peer
- **WHEN** the operator runs `tesseract fork super 1`
- **THEN** tesseract SHALL exec `k2so fork super 1`

#### Scenario: Super is not a target
- **GIVEN** pane `super 1` resolves to a live peer, `k2so fork --check super 1 agy` succeeds, and this pane is not `super 1`
- **WHEN** the operator runs `tesseract fork super 1 agy`
- **THEN** tesseract SHALL exec `k2so fork super 1 agy` in this process
- **AND** `super` SHALL NOT gain a pane and `super 1` SHALL keep running

#### Scenario: Named-agent fork opens a new pane in the target session
- **GIVEN** managed sessions `abc` and `xyz`, with the operator's shell pane in `xyz` and `k2so fork --check abc 1 agy` succeeds
- **WHEN** the operator runs `tesseract fork abc 1 agy`
- **THEN** tesseract SHALL exec `k2so fork abc 1 agy` in this process
- **AND** `abc` SHALL NOT gain a pane, `abc 1` SHALL keep running, and `xyz` SHALL keep its existing pane count
- **AND** no new tmux session SHALL be created

#### Scenario: A refused named-agent fork creates nothing
- **GIVEN** managed session `abc` with one pane and `k2so fork --check abc 1 grok` fails because the pane has no live conversation
- **WHEN** the operator runs `tesseract fork abc 1 grok`
- **THEN** the command SHALL exit non-zero
- **AND** `abc` SHALL still have one pane and no new peer or session SHALL be created

#### Scenario: Unknown agent and super are refused for named-agent fork
- **WHEN** the operator runs `tesseract fork abc 1 bogus`
- **THEN** the command SHALL exit non-zero, SHALL NOT call `k2so`, and SHALL create no pane or session

#### Scenario: Continue is not a command
- **WHEN** the operator runs `tesseract continue abc 1 claude`
- **THEN** the command SHALL exit non-zero and SHALL NOT call `k2so` or create a pane or session

### Requirement: Restart sessions resumes every live agent
`tesseract restart sessions` SHALL restart every live pane that is running `claude`, `codex`, `grok`, or `agy`, and SHALL resume that pane's conversation (`claude --resume <id>`, `codex [--profile <p>] resume <id>`, `grok --resume <id>`, or `agy --conversation <id>`). A Grok pane SHALL start in the workspace directory that stored the session. For `agy`, tesseract SHALL read the conversation id from the live process's open conversation/presence file descriptors or its `--conversation`/`--resume`/`-r` arguments. For `claude`, tesseract SHALL read the session id from its `--resume`/`-r` arguments, `~/.claude/sessions/<pid>.json`, or open project transcript file descriptors. The pane named by `TMUX_PANE` SHALL be left alone. A pane with no agent SHALL be left alone. An agent pane whose conversation id cannot be read SHALL be left running, SHALL be named in the output, and the command SHALL exit 1. The command SHALL NOT kill a tmux session. `tesseract list peers` SHALL still not restart a Session.

#### Scenario: A stale Grok pane is resumed
- **GIVEN** pane `super 1` is running Grok session `g1` from workspace `/work`
- **WHEN** the operator runs `tesseract restart sessions` from another pane
- **THEN** that pane SHALL run `grok --resume g1` in `/work`

#### Scenario: The caller's pane is left alone
- **GIVEN** the operator runs `tesseract restart sessions` in an agent pane
- **WHEN** the command runs
- **THEN** that pane SHALL keep its agent
- **AND** the output SHALL say that pane was skipped

#### Scenario: A shell pane is left alone
- **GIVEN** a pane is running only a shell
- **WHEN** the operator runs `tesseract restart sessions`
- **THEN** that pane SHALL still be running the shell

#### Scenario: A live Agy pane is resumed via its conversation id
- **GIVEN** pane `super 2` is running `agy` holding open `~/.gemini/antigravity-cli/presence/conv-1.lock`
- **WHEN** the operator runs `tesseract restart sessions` from another pane
- **THEN** that pane SHALL run `agy --conversation conv-1` in its current directory

#### Scenario: A live Claude pane is resumed via its session file
- **GIVEN** pane `abc 1` is running `claude` with `~/.claude/sessions/<pid>.json` recording session id `c1`
- **WHEN** the operator runs `tesseract restart sessions` from another pane
- **THEN** that pane SHALL run `claude --resume c1` in its current directory

### Requirement: The super session is permanent once made
`tesseract ensure super` SHALL make a session named `super`, managed with kind `super`, whose panes are super peers. Once made, tesseract SHALL refuse to kill or rename it, SHALL refuse any other session the name `super`, and SHALL remake it on restore, on attach, and when any session closes. Super panes SHALL keep red pane borders. Tesseract SHALL NOT set a super window or pane background. `ensure super` and `enforce super` SHALL clear a leftover super `window-style` and a leftover pane `window-style`. When a live session named `root` is the recorded permanent operator session and `super` is not live, tesseract SHALL rename that session to `super` and rewrite its record.

#### Scenario: Super comes back
- **GIVEN** the super session was made
- **WHEN** it is killed and tesseract restores sessions
- **THEN** a session named `super` SHALL exist again

#### Scenario: Super keeps its name
- **WHEN** something renames `super` and `tesseract enforce super` runs
- **THEN** the session SHALL be named `super` again

#### Scenario: A leftover super fill is cleared
- **GIVEN** the super window has `window-style` `bg=#1c1026`
- **WHEN** `tesseract enforce super` runs
- **THEN** the super window SHALL have no `window-style`

#### Scenario: A live root session is renamed
- **GIVEN** the permanent operator session is live and named `root`
- **WHEN** `tesseract ensure super` runs
- **THEN** that session SHALL be named `super`

### Requirement: An agent start manages its session, except super
An agent started with a bare `claude`, `codex`, or `grok` in a tmux pane SHALL run in a managed session; one started outside tmux runs in its own terminal or pipe and SHALL NOT make a tmux session. `tesseract resolve session <pane-id>` SHALL print the live pane's session name, its managed kind (`work`, `super`, or `-` when unmanaged), and the pid of the pane's first process, read from tmux when asked, and SHALL fail for a pane that does not exist. When the pane's session is not managed, the agent start SHALL make it managed with `tesseract manage session <name>`, under that command's rules. A name it refuses SHALL stay unmanaged and unrenamed. The super session is already managed, and an agent start SHALL NOT make another one. `tesseract stamp pane <pane-id>` SHALL print the pane's peer id. When the pane has none, it SHALL first stamp the unstamped panes of the row of its managed session, with super peers in the super session. It SHALL NOT kill or move a pane, and it SHALL refuse a pane of an unmanaged session.

#### Scenario: Where a pane is
- **GIVEN** pane `%5` is the first pane of the unmanaged session `abc`
- **WHEN** k2so runs `tesseract resolve session %5`
- **THEN** tesseract SHALL print `abc`, `-`, and the pane's pid
- **AND** after `tesseract manage session abc` it SHALL print `work` for the kind

#### Scenario: A super pane without a peer
- **GIVEN** a pane of the super session whose `@peer_id` is unset
- **WHEN** k2so runs `tesseract stamp pane` for it
- **THEN** the pane SHALL carry a new super peer and tesseract SHALL print it

