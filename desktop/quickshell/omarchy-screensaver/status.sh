#!/usr/bin/env bash
set -euo pipefail

python3 - <<'PY'
from __future__ import annotations

import json
import os
import shutil
import subprocess
import time
from pathlib import Path


def cpu_percent() -> int:
    def snapshot() -> tuple[int, int]:
        parts = Path("/proc/stat").read_text(encoding="utf-8").splitlines()[0].split()[1:]
        values = [int(value) for value in parts]
        idle = values[3] + values[4]
        total = sum(values)
        return idle, total

    idle_a, total_a = snapshot()
    time.sleep(0.12)
    idle_b, total_b = snapshot()
    idle_delta = idle_b - idle_a
    total_delta = total_b - total_a
    if total_delta <= 0:
        return 0
    return round(max(0, min(100, 100 * (1 - idle_delta / total_delta))))


def memory_percent() -> int:
    values: dict[str, int] = {}
    for line in Path("/proc/meminfo").read_text(encoding="utf-8").splitlines():
        key, raw_value = line.split(":", 1)
        values[key] = int(raw_value.strip().split()[0])
    total = values.get("MemTotal", 1)
    available = values.get("MemAvailable", 0)
    return round(max(0, min(100, 100 * (1 - available / total))))


def battery() -> tuple[int | None, str, bool]:
    power_root = Path("/sys/class/power_supply")
    supplies = sorted(power_root.glob("BAT*"))
    bat_cap: int | None = None
    bat_status = "AC"
    for supply in supplies:
        capacity_path = supply / "capacity"
        status_path = supply / "status"
        try:
            capacity = int(capacity_path.read_text(encoding="utf-8").strip())
            status = status_path.read_text(encoding="utf-8").strip().upper()
        except OSError:
            continue
        bat_cap = max(0, min(100, capacity))
        bat_status = status
        break
    if bat_cap is None:
        return None, "AC", True
    has_mains = False
    mains_online = False
    for supply in sorted(power_root.iterdir()):
        type_path = supply / "type"
        online_path = supply / "online"
        try:
            if type_path.read_text(encoding="utf-8").strip() == "Mains":
                has_mains = True
                if online_path.read_text(encoding="utf-8").strip() == "1":
                    mains_online = True
                    break
        except OSError:
            continue
    on_ac = mains_online if has_mains else (bat_status != "DISCHARGING")
    return bat_cap, bat_status, on_ac


def tmux_ai() -> tuple[int, int]:
    try:
        proc = subprocess.run(
            ["@HOME@/.local/bin/mf", "quickshell", "list"],
            capture_output=True,
            text=True,
            check=False,
            timeout=1.2,
        )
    except (OSError, subprocess.TimeoutExpired):
        return 0, 0
    if proc.returncode != 0:
        return 0, 0
    try:
        sessions = json.loads(proc.stdout).get("sessions", [])
    except json.JSONDecodeError:
        return 0, 0
    total = sum(int(session.get("agent_total") or 0) for session in sessions)
    working = sum(int(session.get("agent_working") or 0) for session in sessions)
    return working, total


def powersaver_enabled() -> bool:
    path = Path(os.environ.get("POWERSAVER_STATE_FILE") or "@HOME@/.mf/state/powersaver")
    try:
        return path.read_text(encoding="utf-8").strip().lower() == "on"
    except OSError:
        return False


disk = shutil.disk_usage(str(Path.home()))
battery_percent, battery_status, on_ac = battery()
powersaver = powersaver_enabled()
animations_enabled = on_ac and not powersaver
ai_working, ai_total = tmux_ai()

print(
    json.dumps(
        {
            "cpu": cpu_percent(),
            "memory": memory_percent(),
            "storage": round(100 * disk.used / disk.total),
            "battery": battery_percent,
            "battery_status": battery_status,
            "on_ac": on_ac,
            "powersaver": powersaver,
            "animations_enabled": animations_enabled,
            "ai_working": ai_working,
            "ai_total": ai_total,
        },
        separators=(",", ":"),
    )
)
PY
