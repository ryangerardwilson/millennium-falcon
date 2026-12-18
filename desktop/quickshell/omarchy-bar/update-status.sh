#!/usr/bin/env bash
set -euo pipefail

command -v omarchy-update-available >/dev/null 2>&1 || exit 1
update="$(omarchy-update-available 2>/dev/null)" || exit 1
[[ -n "$update" && "$update" != "Omarchy is up to date" ]] || exit 1
printf 'Omarchy update available (packages)\n'
