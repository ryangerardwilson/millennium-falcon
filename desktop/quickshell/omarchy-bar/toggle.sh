#!/usr/bin/env bash
set -euo pipefail

config_dir="@HOME@/.config/quickshell/omarchy-bar"
config_file="$config_dir/shell.qml"

if quickshell list --all 2>/dev/null | grep -Fq "Config path: $config_file"; then
  quickshell kill --path "$config_dir" >/dev/null 2>&1 || true
else
  uwsm-app -- quickshell --no-duplicate --daemonize --path "$config_dir" >/dev/null 2>&1
fi
