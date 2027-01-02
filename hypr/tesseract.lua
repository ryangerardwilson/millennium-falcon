-- Installed by tesseract install.sh from hypr/tesseract.lua in the tesseract repo.
-- Edit it there and install from a clean commit on origin/main; install replaces this file.
hl.unbind("SUPER + A")
o.rebind("SUPER + B", "tesseract", "@HOME@/.config/quickshell/omarchy-launcher/launch-or-focus.sh browser")
o.window("^org[.]omarchy[.]crusade$", { tile = true, pin = false, opacity = "1.0 override 1.0 override" })
o.rebind("SUPER + C", "Crusade", "@HOME@/.config/quickshell/omarchy-launcher/launch-or-focus.sh crusade")
o.rebind("SUPER + X", "Crusade", "@HOME@/.config/quickshell/omarchy-launcher/launch-or-focus.sh crusade")
