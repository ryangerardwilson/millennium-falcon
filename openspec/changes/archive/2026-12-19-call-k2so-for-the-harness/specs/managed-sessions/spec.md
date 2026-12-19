## MODIFIED Requirements

### Requirement: Each pane of a managed session is a stamped peer
Every pane of a managed session SHALL carry a peer id from `k2so harness peer open`, with `--root` in the root session, as the tmux pane option `@peer_id`. A pane SHALL be stamped when `manage session`, `add pane`, or `enforce row` finds it without one. A pane running only a shell SHALL still be stamped and SHALL count for position.

#### Scenario: A new pane is stamped
- **GIVEN** `abc` is managed
- **WHEN** the operator runs `tesseract add pane abc`
- **THEN** the new pane SHALL carry a peer id that k2so printed

### Requirement: A notice is one line on an idle peer's border
`tesseract notice peer <peer-id> <line>` SHALL show the line on the pane border of that peer once its agent is idle and SHALL NOT type anything into the pane. Control characters SHALL become spaces and the line SHALL be cut to 160 runes. While the agent is mid-turn the line SHALL wait and SHALL be shown when the agent settles. An empty line SHALL clear the notice. A peer that is not in a live managed session SHALL be an error.

#### Scenario: A report notice
- **GIVEN** peer p1 sits idle at `xyz 1`
- **WHEN** k2so runs `tesseract notice peer p1 "report 4 from abc 3: k2so harness read 4"`
- **THEN** `xyz 1`'s border SHALL show that line
- **AND** the pane's text SHALL be unchanged

### Requirement: Tesseract places a peer and grants links by address
`tesseract locate peer <peer-id>` SHALL print the peer's live address. `tesseract grant link <session> <position> <session> <position> report|task|ask` SHALL resolve both addresses to peer ids and SHALL call `k2so harness link grant` with the ids and the kind. `tesseract revoke link <id>` and `tesseract list links` SHALL call `k2so harness link`, the list showing each peer at its live address.

#### Scenario: Grant by address
- **GIVEN** `abc 2` is p3 and `xyz 1` is p2
- **WHEN** the operator runs `tesseract grant link abc 2 xyz 1 task`
- **THEN** tesseract SHALL run `k2so harness link grant p3 p2 task`

#### Scenario: Grant an ask link
- **GIVEN** `abc 1` is p1 and `xyz 1` is p2
- **WHEN** the operator runs `tesseract grant link abc 1 xyz 1 ask`
- **THEN** tesseract SHALL run `k2so harness link grant p1 p2 ask`

### Requirement: The peer view shows each peer through c3po
`tesseract list peers [--json]` SHALL print every peer of every live managed session in left-to-right order with its live address, peer id, kind, what runs in its pane, its harness Session, its unread message count, and its running task count. The kind, Session, and counts SHALL come from `k2so harness peer status --json`, and tesseract SHALL store none of them.

#### Scenario: Counts beside addresses
- **GIVEN** `abc 1` is peer p1 and k2so reports p1 with session s1, 2 unread, and 1 running assignment
- **WHEN** the operator runs `tesseract list peers`
- **THEN** the first line SHALL show `abc 1`, p1, session s1, inbox 2, and tasks 1

### Requirement: The peer view marks stale Sessions
`tesseract list peers` SHALL mark a peer whose harness Session k2so reports stale with `stale: restart`, and `--json` SHALL carry `stale`. Tesseract SHALL NOT restart the Session.

#### Scenario: A peer on an older harness
- **GIVEN** k2so reports peer p1's Session stale
- **WHEN** the operator runs `tesseract list peers`
- **THEN** p1's line SHALL end with `stale: restart`

### Requirement: An ask is typed into an idle agent's conversation
`tesseract ask peer <peer-id> <line>` SHALL type the line into that peer's pane as its agent's next prompt and submit it, and SHALL show it on the border. It SHALL type only when a claude, codex, or grok process runs in the pane, and SHALL refuse a pane without one. While the agent is mid-turn, or the pane is in copy or another mode, the line SHALL wait after any ask already waiting and SHALL be typed when the pane settles, joined with the others into one line. Control characters SHALL become spaces. An empty line, or a peer that is not in a live managed session, SHALL be an error. Tesseract SHALL store no message.

#### Scenario: An ask reaches the agent
- **GIVEN** peer p1 at `xyz 1` runs an idle agent
- **WHEN** k2so runs `tesseract ask peer p1 "ask 4 from abc 3: read it with k2so harness read 4 and answer with k2so harness reply 4"`
- **THEN** the agent SHALL receive that line as its next prompt

#### Scenario: A shell is never typed into
- **GIVEN** peer p1's pane runs only a shell
- **WHEN** k2so runs `tesseract ask peer p1 <line>`
- **THEN** the command SHALL fail and the pane's text SHALL be unchanged

#### Scenario: Asks wait for copy mode
- **GIVEN** peer p1's pane is in copy mode
- **WHEN** two asks arrive
- **THEN** both SHALL wait, and SHALL be typed as one line when copy mode ends

### Requirement: An agent start manages its session, except root
An agent started with a bare `claude`, `codex`, or `grok` in a tmux pane SHALL run in a managed session; one started outside tmux runs in its own terminal or pipe and SHALL NOT make a tmux session. `tesseract resolve session <pane-id>` SHALL print the live pane's session name, its managed kind (`work`, `root`, or `-` when unmanaged), and the pid of the pane's first process, read from tmux when asked, and SHALL fail for a pane that does not exist. When the pane's session is not managed, the agent start SHALL make it managed with `tesseract manage session <name>`, under that command's rules. A name it refuses SHALL stay unmanaged and unrenamed. The root session is already managed, and an agent start SHALL NOT make another one. `tesseract stamp pane <pane-id>` SHALL print the pane's peer id. When the pane has none, it SHALL first stamp the unstamped panes of the row of its managed session, with root peers in the root session. It SHALL NOT kill or move a pane, and it SHALL refuse a pane of an unmanaged session.

#### Scenario: Where a pane is
- **GIVEN** pane `%5` is the first pane of the unmanaged session `abc`
- **WHEN** k2so runs `tesseract resolve session %5`
- **THEN** tesseract SHALL print `abc`, `-`, and the pane's pid
- **AND** after `tesseract manage session abc` it SHALL print `work` for the kind

#### Scenario: A root pane without a peer
- **GIVEN** a pane of the root session whose `@peer_id` is unset
- **WHEN** k2so runs `tesseract stamp pane` for it
- **THEN** the pane SHALL carry a new root peer and tesseract SHALL print it

### Requirement: An agent outside tmux gets its own managed session
`tesseract start session <dir> [--attach] [--env NAME=VALUE]... -- <command...>` SHALL make a new detached tmux session in the directory and mark it a managed work session, which stamps its pane. It SHALL then run the command in that pane, in the directory, with each `--env` added, and print the session name and pane id. The name SHALL be the directory's last element with each run of characters other than letters, digits, `-`, and `_` made `-`, with none at either end, or `agent` when nothing is left. When that name is reserved, live, or already recorded, it SHALL be followed by the first free `-2`, `-3`, and so on. A recorded name SHALL count as already recorded only while its tmux session exists or the saved snapshot holds a session of that name for restore to bring back; records SHALL first follow sessions renamed in tmux. A recorded work name with neither SHALL be free, and its `managed_session` row SHALL be removed when `start session` takes the name, so the new session gets a new record. The root record SHALL never be removed. The name SHALL never be `root` or `index`. With `--attach`, the process SHALL become the new session's tmux client. No other live session SHALL be killed, renamed, or rearranged. A missing directory, a missing command, or an `--env` without `=` SHALL be refused.

#### Scenario: A session for a repository
- **WHEN** a caller runs `tesseract start session /src/my repo.x --env FOO=bar -- k2so claude`
- **THEN** a managed work session `my-repo-x` SHALL run `k2so claude` with `FOO=bar` in `/src/my repo.x`
- **AND** a second start for the same directory SHALL make `my-repo-x-2`

#### Scenario: A directory named root
- **WHEN** a caller starts a session for a directory named `root`
- **THEN** the session SHALL be named `root-2` and the root session SHALL be untouched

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

`tesseract fork <session> <position>` SHALL take the same address as `tesseract resolve peer`. It SHALL refuse, with a non-zero exit and nothing created, a missing or extra word, a position that is not a positive number, the session `root`, a process with `C3PO_SESSION` set, a process outside tmux, a `TMUX_PANE` that is not a live pane, and an address `tesseract resolve peer` refuses. Otherwise it SHALL exec `k2so fork <session> <position>` in its own process, so the agent k2so starts takes this pane. It SHALL NOT call `tesseract fork` back, create a tmux session, split a pane, or kill, move, or close a pane. k2so SHALL start the agent.

#### Scenario: A fork from another managed session

- **GIVEN** managed sessions `abc` and `xyz`, with this pane in `xyz`
- **WHEN** the operator runs `tesseract fork abc 1`
- **THEN** tesseract SHALL exec `k2so fork abc 1`
- **AND** no tmux session SHALL be created

#### Scenario: A missing position

- **WHEN** the operator runs `tesseract fork abc`
- **THEN** it SHALL exit non-zero and SHALL NOT run k2so or create a session

#### Scenario: Root is not a target

- **WHEN** the operator runs `tesseract fork root 1`
- **THEN** it SHALL exit non-zero and SHALL NOT run k2so
