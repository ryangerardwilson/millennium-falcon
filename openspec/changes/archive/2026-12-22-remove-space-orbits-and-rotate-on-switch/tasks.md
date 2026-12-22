# Tasks: remove-space-orbits-and-rotate-on-switch

- [x] 1. Remove orbital rings from `quickshell/space-navigator/SpaceBody.qml` and `SpaceStage.qml` (including equatorial ring, window shells, and orbital dust).
- [x] 2. Add eased `cubeTurn` in `SpaceStage.qml` and couple 4D hypercube rotation directly to `turn` in `SpaceSphere.qml` so moving workspaces rotates the tesseract directionally.
- [x] 3. Visually verify offscreen renders and update `internal/assets/assets_test.go`.
- [x] 4. Validate and archive OpenSpec change, bump version, run `GOWORK=off go test ./...`, commit, push, and install `tesseract`.
