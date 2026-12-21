## Tasks

- [x] Validate the change with `npm exec -- openspec validate manage-alacritty-and-zathura --strict --no-interactive`
- [x] Add `alacritty/alacritty.toml` and `zathura/zathurarc` to the tesseract checkout matching the live configs without changing `theme/alacritty.toml`
- [x] Update `install.sh` (`OWNED_FILES` and `install_owned_files`) to gate and install `alacritty/alacritty.toml` and `zathura/zathurarc`
- [x] Embed `alacritty/alacritty.toml` and `zathura/zathurarc` in `assets.go`, expose write helpers in `internal/assets`, and wire them into `tesseract apply desktop`
- [x] Add and update Go tests in `install_test.go` and `internal/desktop/` and run `GOWORK=off go test ./...`
- [x] Apply the live `~/.config/alacritty/alacritty.toml` and `~/.config/zathura/zathurarc` files from the new tesseract source via `install -m 0644`
- [x] Archive the change and run `npm exec -- openspec validate --all --strict --no-interactive`
