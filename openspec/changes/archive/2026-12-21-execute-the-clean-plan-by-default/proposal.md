## Why

`tesseract clean disk` and `tesseract clean run` write a plan and then stop when `clean.json` is missing. The operator asked the cleaner to execute that plan. A missing config should run the built-in classes. Plan-only remains available when the config asks for it.

## What Changes

- A missing `clean.json` accepts the `cache` and `sessions` classes and executes the plan.
- `plan_only: true` in that file still leaves every planned path on disk.
- An `accept` list still limits which classes a run may remove.
- `tesseract clean plan` still deletes nothing.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `clean`: a run executes the plan unless the config stays plan-only.

## Impact

- `internal/clean`, CLI help, README.
