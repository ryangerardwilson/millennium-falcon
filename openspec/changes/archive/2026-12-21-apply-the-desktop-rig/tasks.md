## 1. Rig

- [x] 1.1 Snapshot the live desktop into `~/.tesseract/rig`
- [x] 1.2 Apply the rig, the product widgets, and the recorded plugins

## 2. Check

- [x] 2.1 Validate with `openspec validate apply-the-desktop-rig --strict`
- [x] 2.2 Run `GOWORK=off go test ./internal/desktop`
