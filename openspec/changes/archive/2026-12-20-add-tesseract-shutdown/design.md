## Context

`internal/reboot` already owns the save path: snapshot and upload, `nebula keep sweep`, flush, and status. After a clean save it runs `sync` and `systemctl reboot`.

## Decision

`tesseract shutdown` reuses that save path. After a clean save it runs `sync` and `systemctl poweroff`. Messages name `tesseract shutdown` and say it is not shutting down. `tesseract reboot` keeps `systemctl reboot`. Neither command forces the power action.

## Failure

A failed snapshot, sweep, flush, or lagging keep name prints the failure and does not power off. A refused `systemctl poweroff` prints the refusal and exits non-zero. The save already done stands.

## Rollback

Remove the `shutdown` command. `tesseract reboot` is unchanged.
