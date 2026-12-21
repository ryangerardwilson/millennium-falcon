# Design

`forkAgent` keeps the agent check, the live-pane check, `resolve peer`, and `k2so fork --check`. On success it `forkExec`s `k2so fork <session> <position> <agent>` with this process's environment. `syscall.Exec` replaces the shell that ran the command, which is the pane the operator is typing in. A failed check returns before the exec, so nothing is created.

The prefix binding is a tmux `run-shell`, not that shell. Exec there would start the agent outside any pane. The menu resolves the active pane, then `split-window -h` a sibling whose command is `tesseract fork <session> <position> <agent>`. The sibling's process becomes the agent. The active pane is not respawned, so a super Grok pane is still alive when k2so reads its `--resume` id.
