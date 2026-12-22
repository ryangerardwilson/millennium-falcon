# Tasks: tesseract-align-space-navigator

- [x] 1. Rewrite `quickshell/space-navigator/SpaceSphere.qml` as a GPU-batched 4D rotating hypercube with zero dark-glass circle, zero `Canvas`, and zero `QtQuick3D`.
- [x] 2. Update `quickshell/space-navigator/SpaceBody.qml`, `SpaceSatellite.qml`, and `SpaceStage.qml` to remove planetary wisps/moons, add gyroscopic orbital hairlines, diamond window nodes, and a single shared `FrameAnimation` phase.
- [x] 3. Visually verify offscreen renders (follow mode over desktop & interactive mode) and `qmllint`.
- [x] 4. Add/update assertions in `internal/assets/assets_test.go`, run `GOWORK=off go test ./...`, and validate OpenSpec strictly.
- [x] 5. Archive OpenSpec change, bump version, commit, push to `origin/main`, and install with `./install.sh from "$PWD"`.
