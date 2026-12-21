## 1. Trigger and schedule

- [x] 1.1 Make `tesseract clean disk` start the same run as `tesseract clean run`
- [x] 1.2 Set the cleaner timer to 05:00 local time

## 2. Check

- [x] 2.1 Validate with `openspec validate run-the-cleaner-at-five-and-on-clean-disk --strict`
- [x] 2.2 Run `GOWORK=off go test ./internal/clean ./internal/cli`
