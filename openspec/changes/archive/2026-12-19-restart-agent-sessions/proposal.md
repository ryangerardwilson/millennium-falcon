# Restart agent sessions

## Why
After a harness change, each live agent pane has to be restarted by hand. `tesseract list peers` marks a stale Session `stale: restart` and does not restart it. The operator wants one command that restarts every live agent and resumes the same conversation.

## What Changes
- Add `tesseract restart sessions`. It restarts every live pane that is running `claude`, `codex`, or `grok`, and resumes that pane's conversation.
- A Grok pane starts in the workspace directory that stored the session.
- The pane this command is running in is left alone, so the caller is not killed.
- A shell pane is left alone. An agent pane whose conversation id cannot be read is left running and named in the output.
- `tesseract list peers` still does not restart a Session.
- The version becomes 4.1.0.

## Non-goals
- Restarting shell panes, tmux sessions, or the tmux server.
- Changing snapshot restore.

## Capabilities
- `managed-sessions`

## Migration
The new command is optional. Existing commands stay as they are.
