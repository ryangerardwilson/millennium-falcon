## Why

Disk hygiene is a periodic machine job. It should not be a Looptab entry, and it should not live in a one-off script. Tesseract already owns the desktop timers. The cleaner should plan first, delete only named regenerable caches and ended session scratch, and show the run on the top bar the way a Looptab job does.

## What Changes

- `tesseract clean plan` writes a plan and deletes nothing.
- `tesseract clean run` plans, then removes only accepted classes. A missing config stays plan-only.
- `tesseract clean status` prints whether a run is active, for the bar.
- Machine floors, accepted classes, and whether Grok reviews the plan live in `~/.tesseract/config/clean.json`.
- The public repo owns the classes, the allowlisted roots, and the refusal rules. It does not name this machine's paths.
- Grok Build CLI may review the plan. It MUST NOT delete.
- Install writes a daily user timer. The activity widget shows a running clean with the same elapsed mark as a Looptab job.

## Capabilities

### New Capabilities

- `clean`: the disk cleaner, its config, and the bar mark.

### Modified Capabilities

None.

## Impact

- `internal/clean`, CLI help, install units, bar status, activity widget.
