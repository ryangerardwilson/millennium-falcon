## 1. Execute

- [x] 1.1 Make a missing config execute the built-in classes
- [x] 1.2 Keep `plan_only` as the way to leave the plan unexecuted

## 2. Check

- [x] 2.1 Validate with `openspec validate execute-the-clean-plan-by-default --strict`
- [x] 2.2 Run `GOWORK=off go test ./internal/clean ./internal/cli`
