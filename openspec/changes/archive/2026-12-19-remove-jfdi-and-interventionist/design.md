# Design

## Looks
`window-style` is the inactive pane style and `window-active-style` is the active pane style. Setting only the root `window-style` is what made unfocused root panes blue. Root panes use the same pane styles as work panes. `ensure root` unsets the window `window-style` and each root pane's `window-style` and `@root_mode`, so an already running root session drops the old fill. Red pane borders stay, so the root window is still marked.

## Commands
The release keys and the root-run commands exist only for jfdi and interventionist. They go away with that feature. `ensure root` and `enforce root` stay, because the root session is still permanent.
