## REMOVED Requirements

### Requirement: A notice is one line on an idle peer's border
**Reason**: Peer messaging is removed.
**Migration**: There is no notice command.

### Requirement: An ask is typed into an idle agent's conversation
**Reason**: Peer messaging is removed.
**Migration**: There is no ask command.

## MODIFIED Requirements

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
