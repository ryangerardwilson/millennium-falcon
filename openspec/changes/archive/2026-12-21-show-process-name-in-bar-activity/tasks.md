# Tasks: show-process-name-in-bar-activity

- [x] 1. Update `desktop/omarchy/bar/modules/tesseract.activity.qml` to format active Looptab jobs as `[<process_name>:<timer>]` and active clean runs as `[clean:<timer>]`.
- [x] 2. Update `desktop/quickshell/omarchy-bar/shell.qml` with the matching `[<process_name>:<timer>]` formatter.
- [x] 3. Add a Go unit test exercising both QML formatters.
- [x] 4. Run `GOWORK=off go test ./...`, archive the OpenSpec change, bump version, push, and install `tesseract`.
