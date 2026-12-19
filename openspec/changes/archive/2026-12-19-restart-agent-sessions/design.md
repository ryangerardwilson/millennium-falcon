# Design

`tesseract restart sessions` walks every live pane. A pane with a claude, codex, or grok process is an agent pane. The conversation id comes from the same process evidence snapshot restore uses, plus a Claude `--resume` argument when one is present.

The pane is respawned with the same login-shell fallback restore uses, so the bare agent name reaches the current launcher. Grok starts in the workspace directory that stored the session.

The caller's `TMUX_PANE` is skipped. Restarting it would kill the command that is doing the restart.

A pane with no conversation id is not killed. The command prints that pane and continues, and exits 1 if any agent pane was left running.
