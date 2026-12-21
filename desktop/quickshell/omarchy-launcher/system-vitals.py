#!/usr/bin/env python3
"""Collect exact CPU, memory, root disk, and battery metrics for omarchy-launcher."""

from __future__ import annotations

import glob
import json
import math
import os
import time
from pathlib import Path

GIB = 1024.0 ** 3
KIB_PER_GIB = 1024.0 ** 2


def read_text(path: Path) -> str:
    try:
        return path.read_text(encoding="utf-8", errors="replace").strip()
    except OSError:
        return ""


def read_int(path: Path) -> int | None:
    raw = read_text(path)
    if not raw:
        return None
    try:
        return int(raw)
    except ValueError:
        return None


def parse_proc_stat(stat_path: Path) -> tuple[int, int, int]:
    total = 0
    idle_all = 0
    cores = 0
    try:
        lines = stat_path.read_text(encoding="utf-8", errors="replace").splitlines()
    except OSError:
        return 0, 0, 0

    for line in lines:
        parts = line.split()
        if not parts:
            continue
        if parts[0] == "cpu":
            vals = [int(x) for x in parts[1:9]]
            if len(vals) >= 5:
                total = sum(vals)
                idle_all = vals[3] + vals[4]
        elif parts[0].startswith("cpu") and parts[0][3:].isdigit():
            cores += 1
    return total, idle_all, cores


def read_cpu_freq_ghz(sys_root: Path) -> float:
    pattern = str(sys_root / "devices/system/cpu/cpu[0-9]*/cpufreq/scaling_cur_freq")
    freqs: list[int] = []
    for raw_path in glob.glob(pattern):
        val = read_int(Path(raw_path))
        if val is not None and val > 0:
            freqs.append(val)
    if not freqs:
        return 0.0
    return round((sum(freqs) / len(freqs)) / 1_000_000.0, 2)


def read_load_1m(proc_root: Path) -> float | None:
    raw = read_text(proc_root / "loadavg")
    if not raw:
        return None
    try:
        return round(float(raw.split()[0]), 2)
    except (IndexError, ValueError):
        return None


def sample_cpu_percent(stat_path: Path, state_path: Path, sample_sec: float) -> tuple[float, int]:
    now = time.time()
    prev_total = prev_idle = 0
    prev_ok = False
    try:
        st = state_path.stat()
        if 0 <= (now - st.st_mtime) <= 10.0:
            parts = state_path.read_text(encoding="utf-8").split()
            if len(parts) >= 2:
                prev_total, prev_idle = int(parts[0]), int(parts[1])
                prev_ok = True
    except (OSError, ValueError):
        prev_ok = False

    total, idle_all, cores = parse_proc_stat(stat_path)
    if total == 0:
        return 0.0, cores

    if prev_ok and (total - prev_total) > 0:
        total_delta = total - prev_total
        idle_delta = max(0, idle_all - prev_idle)
    else:
        t1, i1 = total, idle_all
        if sample_sec > 0:
            time.sleep(sample_sec)
        total, idle_all, cores2 = parse_proc_stat(stat_path)
        if cores2 > 0:
            cores = cores2
        total_delta = max(0, total - t1)
        idle_delta = max(0, idle_all - i1)

    try:
        state_path.parent.mkdir(parents=True, exist_ok=True)
        tmp = state_path.with_suffix(".tmp")
        tmp.write_text(f"{total} {idle_all}\n", encoding="utf-8")
        tmp.replace(state_path)
    except OSError:
        pass

    if total_delta <= 0:
        return 0.0, cores
    pct = max(0.0, min(100.0, 100.0 * (total_delta - idle_delta) / total_delta))
    return pct, cores


def collect_cpu(proc_root: Path, sys_root: Path, state_path: Path, sample_sec: float) -> dict:
    pct_exact, cores = sample_cpu_percent(proc_root / "stat", state_path, sample_sec)
    if cores <= 0:
        cores = os.cpu_count() or 1
    pct = int(round(pct_exact))
    active_cores = round((pct_exact / 100.0) * cores, 1)
    freq_ghz = read_cpu_freq_ghz(sys_root)
    load_1m = read_load_1m(proc_root)

    if freq_ghz > 0:
        detail = f"{active_cores:.1f} / {cores}C · {freq_ghz:.2f} GHz"
    elif load_1m is not None:
        detail = f"{active_cores:.1f} / {cores}C · L {load_1m:.2f}"
    else:
        detail = f"{active_cores:.1f} / {cores}C"

    return {
        "ok": True,
        "percent": pct,
        "active_cores": active_cores,
        "cores": cores,
        "freq_ghz": freq_ghz,
        "load_1m": load_1m if load_1m is not None else 0.0,
        "detail": detail,
    }


def collect_memory(proc_root: Path) -> dict:
    mem_total = 0
    mem_avail = 0
    mem_free = 0
    try:
        for line in (proc_root / "meminfo").read_text(encoding="utf-8", errors="replace").splitlines():
            if line.startswith("MemTotal:"):
                mem_total = int(line.split()[1])
            elif line.startswith("MemAvailable:"):
                mem_avail = int(line.split()[1])
            elif line.startswith("MemFree:"):
                mem_free = int(line.split()[1])
    except (OSError, ValueError, IndexError):
        return {"ok": False, "percent": 0, "used_gib": 0.0, "total_gib": 0.0, "detail": "UNAVAILABLE"}

    if mem_total <= 0:
        return {"ok": False, "percent": 0, "used_gib": 0.0, "total_gib": 0.0, "detail": "UNAVAILABLE"}

    avail = mem_avail if mem_avail > 0 else mem_free
    used = max(0, mem_total - avail)
    used_gib = round(used / KIB_PER_GIB, 1)
    total_gib = round(mem_total / KIB_PER_GIB, 1)
    pct = max(0, min(100, int(round((used * 100.0) / mem_total))))
    return {
        "ok": True,
        "percent": pct,
        "used_gib": used_gib,
        "total_gib": total_gib,
        "detail": f"{used_gib:.1f} / {total_gib:.1f} GiB",
    }


def collect_disk(disk_path: str) -> dict:
    try:
        st = os.statvfs(disk_path)
    except OSError:
        return {
            "ok": False,
            "percent": 0,
            "used_gib": 0.0,
            "total_gib": 0.0,
            "avail_gib": 0.0,
            "detail": "UNAVAILABLE",
        }

    total_bytes = st.f_blocks * st.f_frsize
    free_bytes = st.f_bfree * st.f_frsize
    avail_bytes = st.f_bavail * st.f_frsize
    used_bytes = max(0, total_bytes - free_bytes)
    usable_bytes = used_bytes + avail_bytes
    pct = max(0, min(100, int(math.ceil((used_bytes * 100.0) / usable_bytes)))) if usable_bytes > 0 else 0

    used_gib = round(used_bytes / GIB, 1)
    total_gib = round(total_bytes / GIB, 1)
    avail_gib = round(avail_bytes / GIB, 1)

    if total_gib >= 1024.0:
        detail = f"{used_bytes / (GIB * 1024.0):.2f} / {total_bytes / (GIB * 1024.0):.2f} TiB"
    else:
        detail = f"{used_gib:.1f} / {total_gib:.1f} GiB"

    return {
        "ok": True,
        "percent": pct,
        "used_gib": used_gib,
        "total_gib": total_gib,
        "avail_gib": avail_gib,
        "detail": detail,
    }


def battery_energy_wh(bat_dir: Path) -> tuple[float, float]:
    energy_now = read_int(bat_dir / "energy_now")
    energy_full = read_int(bat_dir / "energy_full")
    if energy_now is not None and energy_full is not None and energy_full > 0:
        return round(energy_now / 1_000_000.0, 1), round(energy_full / 1_000_000.0, 1)

    charge_now = read_int(bat_dir / "charge_now")
    charge_full = read_int(bat_dir / "charge_full")
    voltage = read_int(bat_dir / "voltage_min_design") or read_int(bat_dir / "voltage_now")
    if charge_now is not None and charge_full is not None and charge_full > 0 and voltage and voltage > 0:
        return round((charge_now * voltage) / 1e12, 1), round((charge_full * voltage) / 1e12, 1)

    return 0.0, 0.0


def battery_watts(bat_dir: Path) -> float:
    power_now = read_int(bat_dir / "power_now")
    if power_now is not None:
        return round(abs(power_now) / 1_000_000.0, 1)

    current_now = read_int(bat_dir / "current_now")
    voltage_now = read_int(bat_dir / "voltage_now")
    if current_now is not None and voltage_now is not None:
        return round(abs(current_now * voltage_now) / 1e12, 1)

    return 0.0


def battery_tag(status: str, watts: float) -> tuple[str, str]:
    if status == "Charging":
        return "CHG", (f"+{watts:.1f}W" if watts >= 0.5 else "CHG")
    if status == "Discharging":
        return "BAT", (f"-{watts:.1f}W" if watts >= 0.5 else "BAT")
    if status == "Full":
        return "FULL", "FULL"
    if status == "Not charging":
        return "AC", "AC"
    tag = status.upper() if status else "BAT"
    return tag, tag


def collect_battery(sys_root: Path) -> dict:
    ps_dir = sys_root / "class/power_supply"
    candidates = sorted(ps_dir.glob("BAT*")) if ps_dir.is_dir() else []
    if not candidates:
        return {
            "ok": False,
            "present": False,
            "percent": 0,
            "status": "",
            "wh_now": 0.0,
            "wh_full": 0.0,
            "watts": 0.0,
            "state_tag": "NONE",
            "detail": "NO BATTERY",
        }

    bat_dir = candidates[0]
    status = read_text(bat_dir / "status")
    wh_now, wh_full = battery_energy_wh(bat_dir)
    watts = battery_watts(bat_dir)
    cap = read_int(bat_dir / "capacity")
    if cap is None:
        cap = int(round((wh_now * 100.0) / wh_full)) if wh_full > 0 else 0
    pct = max(0, min(100, cap))
    state_tag, suffix = battery_tag(status, watts)
    detail = f"{wh_now:.1f} / {wh_full:.1f} Wh · {suffix}" if wh_full > 0 else suffix

    return {
        "ok": True,
        "present": True,
        "percent": pct,
        "status": status,
        "wh_now": wh_now,
        "wh_full": wh_full,
        "watts": watts,
        "state_tag": state_tag,
        "detail": detail,
    }


def main() -> int:
    proc_root = Path(os.environ.get("VITALS_PROC_ROOT", "/proc"))
    sys_root = Path(os.environ.get("VITALS_SYS_ROOT", "/sys"))
    disk_path = os.environ.get("VITALS_DISK_PATH", "/")
    runtime_dir = os.environ.get("XDG_RUNTIME_DIR") or "/tmp"
    state_path = Path(os.environ.get("VITALS_STATE_FILE", os.path.join(runtime_dir, "omarchy-launcher-vitals-cpu")))
    try:
        sample_sec = float(os.environ.get("VITALS_SAMPLE_SEC", "0.12"))
    except ValueError:
        sample_sec = 0.12

    payload = {
        "ok": True,
        "cpu": collect_cpu(proc_root, sys_root, state_path, sample_sec),
        "memory": collect_memory(proc_root),
        "disk": collect_disk(disk_path),
        "battery": collect_battery(sys_root),
    }
    print(json.dumps(payload, separators=(",", ":")))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
