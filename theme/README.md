# Tesseract

Omarchy theme for this desktop. Tesseract's `install.sh` copies this directory
to `~/.config/omarchy/themes/tesseract` and removes `~/.config/omarchy/themes/rgwos`.

The still is `backgrounds/0-mono-dark.png`. Its intro is
`backgrounds/intros/0-mono-dark.mp4`: a silent 15-second clip that opens on
black and ends on the still. Its loop is `backgrounds/loops/0-mono-dark.mp4`,
a quiet breath of the same dim grey mark.

The installed copy has no `.git` directory, so Omarchy keeps `alacritty.toml`
(font size 7, background opacity 0.0, and opaque cell backgrounds so the
selection bar stays visible).

`tesseract apply theme` writes an edit of this directory onto the installed
copy and the live one without a reinstall. The theme owns Alacritty's opacity,
so `~/.config/alacritty/alacritty.toml` must not set its own.
