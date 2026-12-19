# Remove jfdi, interventionist, and the root pane fill

## Why
Root panes that are not focused get a blue background. Tesseract paints that fill with `window-style bg=#1c1026`, and tmux applies `window-style` only to inactive panes. The same look system paints a jfdi pane dark red and an interventionist pane dark blue. The operator wants the jfdi and interventionist feature gone, and the inactive-pane fill gone with it.

## What
- Keep the permanent root session, root peers, and the operator starting an unconfined agent by typing `claude`, `codex`, or `grok` in a root pane.
- Remove `free root pane`, `start root`, `end root`, `mark request`, `release`, `decline request`, `list requests`, `list unexplained`, and the prefix `g` and `G` release keys.
- Stop setting a root window or pane background. `ensure root` and `enforce root` clear a leftover root `window-style` and any leftover pane mode style, so a live root session loses the fill.
- Root panes keep the red borders.

## Non-goals
- The root session itself stays.
- Work-session peer messaging stays.

## Capabilities
- `managed-sessions`
