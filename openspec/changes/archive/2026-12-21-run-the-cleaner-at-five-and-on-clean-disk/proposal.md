## Why

The disk cleaner should run every day at 05:00 local time, and the operator should be able to start that same run by hand. The timer currently fires at midnight, and the command accepts only plan, run, and status.

## What Changes

- Install writes a user timer that starts `tesseract clean run` at 05:00 local time.
- `tesseract clean disk` starts the same run as `tesseract clean run`. A missing config stays plan-only.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `clean`: the daily timer runs at 05:00, and `clean disk` starts a run.

## Impact

- `internal/clean`, CLI help, README, install timer.
