## 1. Config home

- [x] 1.1 Read desks and Slack config from `~/.tesseract/config`
- [x] 1.2 Move a leftover `~/.config/tesseract` file on install

## 2. Check

- [x] 2.1 Validate with `openspec validate move-tesseract-config-home --strict`
- [x] 2.2 Run `GOWORK=off go test ./internal/slack/app ./`
