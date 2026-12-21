package tesseract

import "embed"

// Assets contains the files the installed binary writes into ~/.tesseract/app.
//
//go:embed install.sh quickshell/session-picker/*.qml quickshell/space-navigator/*.qml tmux/*
//go:embed tmux/tmux.conf.d/*.conf tmux/scripts/*
//go:embed chromium/bin/tesseract-ensure-chromium chromium/policies/managed/*.json
//go:embed chromium/extension/manifest.json chromium/extension/src/* chromium/extension/theme/manifest.json
//go:embed alacritty/alacritty.toml zathura/zathurarc
var Assets embed.FS
