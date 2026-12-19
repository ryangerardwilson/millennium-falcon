## 1. Install

- [x] 1.1 Build a source install to a temp file in `~/.tesseract/bin` and rename it onto `tesseract`
- [x] 1.2 Copy a local-binary install to a temp file in that directory and rename it onto `tesseract`
- [x] 1.3 Leave the installed binary unchanged when the build or copy fails

## 2. Check

- [x] 2.1 Cover the rename install in `install_test.go`
- [x] 2.2 Validate with `openspec validate install-the-binary-by-rename --strict`
- [x] 2.3 Run `GOWORK=off go test .`
- [x] 2.4 Run `c3po version bump patch --root /home/ryan/OpenSource/tesseract`
