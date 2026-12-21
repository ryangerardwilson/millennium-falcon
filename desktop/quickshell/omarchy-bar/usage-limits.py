#!/usr/bin/env python3
"""Emit cached Codex, Grok, and GLM plan remaining for the Quickshell bar."""
from __future__ import annotations

import fcntl
import json
import os
import subprocess
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from datetime import datetime, timezone
from pathlib import Path

CACHE_TTL = 90
RUNTIME = Path("/run/user/1000")
if not RUNTIME.is_dir():
    import os

    RUNTIME = Path(os.environ.get("XDG_RUNTIME_DIR") or "/tmp")
CACHE = RUNTIME / "omarchy-bar-usage.json"
CLAUDE_COOLDOWN = RUNTIME / "omarchy-bar-claude-cooldown"
CLAUDE_COOLDOWN_SECONDS = 300
# The GLM subscription is not renewed. The radial shows X and this process
# does not call the quota endpoint.
GLM_PLAN_ACTIVE = False
# The Codex subscription is not renewed. The radial shows X and this process
# does not call the Codex usage endpoint.
CODEX_PLAN_ACTIVE = False
# The Claude subscription is not renewed. The radial shows X and this process
# does not call the Claude usage endpoint or the token refresh endpoint.
CLAUDE_PLAN_ACTIVE = False

EMPTY = {
    "codex": {"ok": False, "remaining": 0, "used": 0, "reset_at": 0, "reset_label": "", "plan": ""},
    "grok": {"ok": False, "remaining": 0, "used": 0, "reset_at": 0, "reset_label": "", "plan": ""},
    "glm": {"ok": False, "remaining": 0, "used": 0, "reset_at": 0, "reset_label": "", "plan": ""},
}


def clamp(value: float) -> int:
    return max(0, min(100, int(round(value))))


def reset_label(ts: int) -> str:
    if ts <= 0:
        return ""
    now = int(time.time())
    delta = ts - now
    if delta <= 0:
        return "now"
    minutes = delta // 60
    hours = minutes // 60
    days = hours // 24
    if days >= 2:
        return f"{days}d"
    if hours >= 24:
        return f"{days}d {hours % 24}h"
    if hours >= 1:
        return f"{hours}h" if minutes % 60 == 0 else f"{hours}h{minutes % 60:02d}m"
    if minutes >= 1:
        return f"{minutes}m"
    return f"{delta}s"


def iso_to_ts(value: str) -> int:
    if not value:
        return 0
    try:
        return int(datetime.fromisoformat(value.replace("Z", "+00:00")).timestamp())
    except ValueError:
        return 0


def http_json(url: str, headers: dict, data: bytes | None = None, timeout: float = 6.0):
    req = urllib.request.Request(url, data=data, headers=headers, method="POST" if data else "GET")
    with urllib.request.urlopen(req, timeout=timeout) as resp:
        return json.loads(resp.read().decode())


def load_json(path: Path):
    try:
        return json.loads(path.read_text())
    except Exception:
        return None


def fetch_codex() -> dict:
    auth = load_json(Path.home() / ".codex" / "auth.json") or {}
    tokens = auth.get("tokens") or {}
    token = tokens.get("access_token") or ""
    account = tokens.get("account_id") or ""
    if not token:
        return dict(EMPTY["codex"])
    payload = http_json(
        "https://chatgpt.com/backend-api/codex/usage",
        {
            "Authorization": f"Bearer {token}",
            "ChatGPT-Account-Id": account,
            "Accept": "application/json",
            "User-Agent": "omarchy-bar",
        },
    )
    windows = []
    rate = payload.get("rate_limit") or {}
    for key in ("primary_window", "secondary_window"):
        window = rate.get(key)
        if isinstance(window, dict) and window.get("used_percent") is not None:
            windows.append(window)
    if not windows:
        return dict(EMPTY["codex"])
    window = max(windows, key=lambda item: float(item.get("used_percent") or 0))
    used = float(window.get("used_percent") or 0)
    reset_at = int(window.get("reset_at") or 0)
    seconds = int(window.get("limit_window_seconds") or 0)
    plan = str(payload.get("plan_type") or "")
    if seconds >= 86400:
        window_name = f"{seconds // 86400}d"
    elif seconds >= 3600:
        window_name = f"{seconds // 3600}h"
    else:
        window_name = plan or "limit"
    return {
        "ok": True,
        "remaining": clamp(100 - used),
        "used": clamp(used),
        "reset_at": reset_at,
        "reset_label": reset_label(reset_at),
        "plan": f"{plan} {window_name}".strip(),
    }


def zai_token() -> str:
    path = Path.home() / ".codex" / "config.toml"
    try:
        text = path.read_text()
    except OSError:
        return ""
    idx = text.find("[model_providers.ZAI]")
    if idx < 0:
        return ""
    section = text[idx:]
    nxt = section.find("\n[", 1)
    if nxt > 0:
        section = section[:nxt]
    for line in section.splitlines():
        stripped = line.strip()
        if stripped.startswith("experimental_bearer_token"):
            _, _, value = stripped.partition("=")
            return value.strip().strip('"').strip("'")
    return ""


def empty_glm_window(mark: str) -> dict:
    return {
        "ok": False,
        "remaining": 0,
        "used": 0,
        "reset_at": 0,
        "reset_label": "",
        "plan": "",
        "mark": mark,
    }


def empty_glm() -> dict:
    return {
        "ok": False,
        "remaining": 0,
        "used": 0,
        "reset_at": 0,
        "reset_label": "",
        "plan": "",
        "windows": {
            "session": empty_glm_window("5H"),
            "weekly": empty_glm_window("WK"),
        },
    }


def glm_window_from_limit(item: dict, level: str) -> dict:
    used = float(item.get("percentage") or 0)
    reset_ms = int(item.get("nextResetTime") or 0)
    reset_at = reset_ms // 1000 if reset_ms > 10**12 else reset_ms
    unit = int(item.get("unit") or 0)
    number = int(item.get("number") or 0)
    if unit == 3 and number > 0:
        mark = f"{number}H"
        plan = f"{level} {number}h".strip()
        window_label = "1 hour" if number == 1 else f"{number} hours"
    elif unit == 6:
        mark = "WK"
        plan = f"{level} weekly".strip()
        window_label = ""
    else:
        mark = ""
        plan = level
        window_label = ""
    return {
        "ok": True,
        "remaining": clamp(100 - used),
        "used": clamp(used),
        "reset_at": reset_at,
        "reset_label": reset_label(reset_at),
        "plan": plan,
        "mark": mark,
        "window_label": window_label,
    }


def classify_glm_limits(limits: list) -> tuple[dict | None, dict | None]:
    credit = []
    for item in limits:
        if not isinstance(item, dict) or item.get("percentage") is None:
            continue
        kind = str(item.get("type") or "")
        if kind and kind not in ("CREDIT_LIMIT", "TOKENS_LIMIT"):
            continue
        credit.append(item)
    session = next((item for item in credit if int(item.get("unit") or 0) == 3), None)
    weekly = next((item for item in credit if int(item.get("unit") or 0) == 6), None)
    ordered = sorted(credit, key=lambda item: int(item.get("nextResetTime") or 0) or 10**18)
    if session is None and ordered:
        session = ordered[0]
    if weekly is None and len(ordered) > 1 and ordered[-1] is not session:
        weekly = ordered[-1]
    if weekly is session:
        weekly = None
    return session, weekly


def glm_payload(limits: list, level: str) -> dict:
    session_raw, weekly_raw = classify_glm_limits(limits)
    session = glm_window_from_limit(session_raw, level) if session_raw else empty_glm_window("5H")
    weekly = glm_window_from_limit(weekly_raw, level) if weekly_raw else empty_glm_window("WK")
    primary = session if session.get("ok") else weekly
    ready = bool(primary.get("ok"))
    return {
        "ok": bool(session.get("ok") or weekly.get("ok")),
        "remaining": primary.get("remaining", 0) if ready else 0,
        "used": primary.get("used", 0) if ready else 0,
        "reset_at": primary.get("reset_at", 0) if ready else 0,
        "reset_label": primary.get("reset_label", "") if ready else "",
        "plan": level,
        "windows": {"session": session, "weekly": weekly},
    }


def fetch_glm() -> dict:
    token = zai_token()
    if not token:
        return empty_glm()
    payload = http_json(
        "https://api.z.ai/api/monitor/usage/quota/limit",
        {
            "Authorization": f"Bearer {token}",
            "Accept": "application/json",
            "User-Agent": "omarchy-bar",
        },
    )
    raw = payload.get("data") or payload
    if not isinstance(raw, dict):
        return empty_glm()
    return glm_payload(raw.get("limits") or [], str(raw.get("level") or ""))


def grok_auth() -> dict:
    """The x.ai login. The same file also holds a Cursor session, and that
    token is refused by the billing API, which leaves the radial fetching."""
    auth = load_json(Path.home() / ".grok" / "auth.json") or {}
    if not isinstance(auth, dict):
        return {}
    chosen: dict = {}
    chosen_exp = -1
    for name, entry in auth.items():
        if not isinstance(entry, dict) or not entry.get("key"):
            continue
        label = str(name)
        issuer = str(entry.get("oidc_issuer") or "")
        if label.startswith("cursor::") or ("auth.x.ai" not in label and "auth.x.ai" not in issuer):
            continue
        expires = iso_to_ts(str(entry.get("expires_at") or "")) or 0
        if expires >= chosen_exp:
            chosen = entry
            chosen_exp = expires
    return chosen


def refresh_grok_auth() -> None:
    grok = Path.home() / ".grok" / "bin" / "grok"
    if not grok.is_file():
        return
    try:
        subprocess.run(
            [str(grok), "models"],
            check=False,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
            timeout=15,
        )
    except (OSError, subprocess.TimeoutExpired):
        pass


def grok_token(force_refresh: bool = False) -> str:
    auth = grok_auth()
    expires_at = iso_to_ts(str(auth.get("expires_at") or ""))
    if auth and (force_refresh or (expires_at and expires_at <= int(time.time()) + 300)):
        refresh_grok_auth()
        auth = grok_auth()
    return str(auth.get("key") or "")


def fetch_grok() -> dict:
    token = grok_token()
    if not token:
        return dict(EMPTY["grok"])
    headers = {
        "Authorization": f"Bearer {token}",
        "Accept": "application/json",
        "User-Agent": "xai-grok-cli",
        "x-grok-client-identifier": "grok-shell",
    }
    try:
        payload = http_json("https://cli-chat-proxy.grok.com/v1/billing?format=credits", headers)
    except urllib.error.HTTPError as error:
        if error.code != 401:
            raise
        token = grok_token(force_refresh=True)
        if not token:
            return dict(EMPTY["grok"])
        headers["Authorization"] = f"Bearer {token}"
        try:
            payload = http_json("https://cli-chat-proxy.grok.com/v1/billing?format=credits", headers)
        except urllib.error.HTTPError as retry_error:
            if retry_error.code != 401:
                raise
            return dict(EMPTY["grok"])
    config = payload.get("config") or payload
    used = float(config.get("creditUsagePercent") or 0)
    period = config.get("currentPeriod") or {}
    reset_at = iso_to_ts(str(period.get("end") or config.get("billingPeriodEnd") or ""))
    period_type = str(period.get("type") or "")
    plan = "weekly" if "WEEKLY" in period_type else (period_type.replace("USAGE_PERIOD_TYPE_", "").lower() or "plan")
    return {
        "ok": True,
        "remaining": clamp(100 - used),
        "used": clamp(used),
        "reset_at": reset_at,
        "reset_label": reset_label(reset_at),
        "plan": plan,
    }


def empty_claude_window(mark: str, window_label: str = "") -> dict:
    return {
        "ok": False,
        "remaining": 0,
        "used": 0,
        "reset_at": 0,
        "reset_label": "",
        "plan": "",
        "mark": mark,
        "window_label": window_label,
    }


def empty_claude() -> dict:
    return {
        "ok": False,
        "remaining": 0,
        "used": 0,
        "reset_at": 0,
        "reset_label": "",
        "plan": "",
        "windows": {
            "session": empty_claude_window("5H", "5 hours"),
            "weekly": empty_claude_window("WK"),
        },
    }


CLAUDE_CLIENT_ID = "9d1c250a-e61b-44d9-88ed-5944d1962f5e"
# The token endpoint answers 429 unless the client looks like Claude Code's
# bundled axios. The claude-code user agent belongs on the usage request.
CLAUDE_TOKEN_USER_AGENT = "axios/1.15.2"
CLAUDE_TOKEN_URL = "https://platform.claude.com/v1/oauth/token"
CLAUDE_USAGE_URL = "https://api.anthropic.com/api/oauth/usage"
CLAUDE_CREDENTIALS = Path.home() / ".claude" / ".credentials.json"


def claude_used_percent(utilization: float) -> float:
    # /api/oauth/usage reports utilization as a percent from 0 to 100.
    return float(utilization)


def claude_user_agent() -> str:
    link = Path.home() / ".local/share/mise/installs/claude/latest"
    try:
        version = link.resolve().name
    except OSError:
        version = ""
    if not version or not version[0].isdigit():
        version = "2.1.281"
    return f"claude-code/{version}"


def claude_oauth() -> dict | None:
    creds = load_json(CLAUDE_CREDENTIALS) or {}
    oauth = creds.get("claudeAiOauth") if isinstance(creds, dict) else None
    return oauth if isinstance(oauth, dict) else None


def write_claude_credentials(oauth: dict) -> None:
    creds = load_json(CLAUDE_CREDENTIALS) or {}
    if not isinstance(creds, dict):
        creds = {}
    creds["claudeAiOauth"] = oauth
    tmp = CLAUDE_CREDENTIALS.with_name(CLAUDE_CREDENTIALS.name + ".tmp")
    fd = os.open(tmp, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    try:
        os.write(fd, json.dumps(creds, separators=(",", ":")).encode())
    finally:
        os.close(fd)
    os.chmod(tmp, 0o600)
    os.replace(tmp, CLAUDE_CREDENTIALS)


def claude_access_token(force: bool = False) -> tuple[str, str]:
    oauth = claude_oauth()
    if oauth is None:
        return "", ""
    level = str(oauth.get("subscriptionType") or "")
    token = str(oauth.get("accessToken") or "")
    try:
        expires_ms = float(oauth.get("expiresAt") or 0)
    except (TypeError, ValueError):
        expires_ms = 0
    if token and not force and expires_ms > (time.time() + 60) * 1000:
        return token, level
    refresh = str(oauth.get("refreshToken") or "")
    if not refresh:
        return "", level
    scopes = oauth.get("scopes")
    if not isinstance(scopes, list) or not scopes or not all(isinstance(item, str) for item in scopes):
        scopes = [
            "user:file_upload",
            "user:inference",
            "user:mcp_servers",
            "user:plugins",
            "user:profile",
            "user:sessions:claude_code",
        ]
    body = json.dumps(
        {
            "grant_type": "refresh_token",
            "refresh_token": refresh,
            "client_id": CLAUDE_CLIENT_ID,
            "scope": " ".join(scopes),
        }
    ).encode()
    try:
        payload = http_json(
            CLAUDE_TOKEN_URL,
            {
                "Content-Type": "application/json",
                "Accept": "application/json, text/plain, */*",
                "User-Agent": CLAUDE_TOKEN_USER_AGENT,
            },
            data=body,
            timeout=15,
        )
    except urllib.error.HTTPError as error:
        if error.code == 429:
            mark_claude_cooldown(retry_after_seconds(error, CLAUDE_COOLDOWN_SECONDS))
        return "", level
    except Exception:
        return "", level
    if not isinstance(payload, dict):
        return "", level
    access = str(payload.get("access_token") or "")
    if not access:
        return "", level
    new_refresh = str(payload.get("refresh_token") or refresh)
    try:
        expires_at = int(time.time() * 1000 + float(payload.get("expires_in")) * 1000)
    except (TypeError, ValueError):
        expires_at = int((time.time() + 3600) * 1000)
    try:
        refresh_expires = int(time.time() * 1000 + float(payload.get("refresh_token_expires_in")) * 1000)
    except (TypeError, ValueError):
        refresh_expires = oauth.get("refreshTokenExpiresAt")
    scope_raw = payload.get("scope")
    new_scopes = scope_raw.split() if isinstance(scope_raw, str) and scope_raw.strip() else list(scopes)
    latest = claude_oauth() or oauth
    latest_refresh = str(latest.get("refreshToken") or "")
    if latest_refresh and latest_refresh != refresh:
        try:
            other_exp = float(latest.get("expiresAt") or 0)
        except (TypeError, ValueError):
            other_exp = 0
        other = str(latest.get("accessToken") or "")
        if other and other_exp > time.time() * 1000:
            return other, str(latest.get("subscriptionType") or level)
    stored = dict(latest)
    stored["accessToken"] = access
    stored["refreshToken"] = new_refresh
    stored["expiresAt"] = expires_at
    if refresh_expires:
        stored["refreshTokenExpiresAt"] = refresh_expires
    stored["scopes"] = new_scopes
    try:
        write_claude_credentials(stored)
    except OSError:
        return "", level
    return access, str(stored.get("subscriptionType") or level)


def absent_claude_window(mark: str, window_label: str = "") -> dict:
    window = empty_claude_window(mark, window_label)
    # The usage document named this window and set it to null. The plan has
    # no such limit, so the radial must not wait on it.
    window["absent"] = True
    return window


def claude_window_from_usage(raw, mark: str, window_label: str, level: str) -> dict:
    if not isinstance(raw, dict) or raw.get("utilization") is None:
        return empty_claude_window(mark, window_label)
    used = claude_used_percent(raw.get("utilization") or 0)
    reset_at = iso_to_ts(str(raw.get("resets_at") or ""))
    return {
        "ok": True,
        "remaining": clamp(100 - used),
        "used": clamp(used),
        "reset_at": reset_at,
        "reset_label": reset_label(reset_at),
        "plan": level,
        "mark": mark,
        "window_label": window_label,
    }


def claude_payload(payload: dict, level: str = "") -> dict:
    # An empty object is not a usage document. A document that sets a window
    # to null is a plan that does not include that limit.
    documented = any(key in payload for key in ("five_hour", "seven_day", "limits"))

    def window(key: str, mark: str, label: str) -> dict:
        raw = payload.get(key)
        if documented and raw is None:
            return absent_claude_window(mark, label)
        return claude_window_from_usage(raw, mark, label, level)

    session = window("five_hour", "5H", "5 hours")
    weekly = window("seven_day", "WK", "")
    primary = session if session.get("ok") else weekly
    ready = bool(primary.get("ok"))
    return {
        "ok": bool(session.get("ok") or weekly.get("ok")),
        "remaining": primary.get("remaining", 0) if ready else 0,
        "used": primary.get("used", 0) if ready else 0,
        "reset_at": primary.get("reset_at", 0) if ready else 0,
        "reset_label": primary.get("reset_label", "") if ready else "",
        "plan": level,
        "windows": {"session": session, "weekly": weekly},
    }


def claude_credentials_newer_than(path: Path) -> bool:
    try:
        return CLAUDE_CREDENTIALS.stat().st_mtime > path.stat().st_mtime
    except OSError:
        return False


def claude_on_cooldown() -> bool:
    # A new Claude login replaces the account. The previous cooldown belongs
    # to the old credentials and must not keep the rings fetching.
    if claude_credentials_newer_than(CLAUDE_COOLDOWN):
        return False
    try:
        return time.time() < float(CLAUDE_COOLDOWN.read_text().strip())
    except (OSError, ValueError):
        return False


def mark_claude_cooldown(seconds: float) -> None:
    try:
        CLAUDE_COOLDOWN.write_text(str(time.time() + seconds))
    except OSError:
        pass


def retry_after_seconds(error, fallback: float) -> float:
    header = error.headers.get("Retry-After") if getattr(error, "headers", None) else None
    try:
        return max(float(fallback), float(header))
    except (TypeError, ValueError):
        return float(fallback)


def hold_claude_cooldown() -> None:
    if not claude_on_cooldown():
        mark_claude_cooldown(CLAUDE_COOLDOWN_SECONDS)


def prefer_ok(new: dict, old: dict | None) -> dict:
    if isinstance(old, dict) and old.get("ok") and not new.get("ok"):
        return old
    return new


def window_reset_passed(window) -> bool:
    if not isinstance(window, dict) or not window.get("ok"):
        return False
    try:
        reset_at = int(window.get("reset_at") or 0)
    except (TypeError, ValueError):
        return False
    return reset_at > 0 and reset_at <= time.time()


def claude_token_is_live() -> bool:
    oauth = claude_oauth()
    if not isinstance(oauth, dict):
        return False
    token = str(oauth.get("accessToken") or "")
    try:
        expires_ms = float(oauth.get("expiresAt") or 0)
    except (TypeError, ValueError):
        expires_ms = 0
    return bool(token) and expires_ms > (time.time() + 60) * 1000


def settle_claude(entry: dict | None) -> dict:
    """Drop a rate-limit window after its reset. The next window is a new reading."""
    if not isinstance(entry, dict):
        return empty_claude()
    windows = entry.get("windows") if isinstance(entry.get("windows"), dict) else {}
    session = windows.get("session")
    weekly = windows.get("weekly")
    session = dict(session) if isinstance(session, dict) else empty_claude_window("5H", "5 hours")
    weekly = dict(weekly) if isinstance(weekly, dict) else empty_claude_window("WK")
    if window_reset_passed(session):
        session = empty_claude_window(str(session.get("mark") or "5H"), str(session.get("window_label") or "5 hours"))
    if window_reset_passed(weekly):
        weekly = empty_claude_window(str(weekly.get("mark") or "WK"), str(weekly.get("window_label") or ""))
    level = str(entry.get("plan") or session.get("plan") or weekly.get("plan") or "")
    primary = session if session.get("ok") else weekly
    ready = bool(primary.get("ok"))
    return {
        "ok": bool(session.get("ok") or weekly.get("ok")),
        "remaining": primary.get("remaining", 0) if ready else 0,
        "used": primary.get("used", 0) if ready else 0,
        "reset_at": primary.get("reset_at", 0) if ready else 0,
        "reset_label": primary.get("reset_label", "") if ready else "",
        "plan": level,
        "windows": {"session": session, "weekly": weekly},
    }


def claude_reading_expired(entry) -> bool:
    windows = entry.get("windows") if isinstance(entry, dict) else None
    if not isinstance(windows, dict):
        return False
    return window_reset_passed(windows.get("session")) or window_reset_passed(windows.get("weekly"))


def fetch_claude(force: bool = False) -> dict:
    if claude_on_cooldown() and not force:
        return empty_claude()
    token, level = claude_access_token()
    if not token:
        hold_claude_cooldown()
        return empty_claude()
    headers = {
        "Authorization": f"Bearer {token}",
        "anthropic-beta": "oauth-2025-04-20",
        "Accept": "application/json",
        "User-Agent": claude_user_agent(),
    }
    try:
        payload = http_json(CLAUDE_USAGE_URL, headers)
    except urllib.error.HTTPError as error:
        if error.code == 401:
            token, level = claude_access_token(force=True)
            if token:
                headers = dict(headers)
                headers["Authorization"] = f"Bearer {token}"
                try:
                    payload = http_json(CLAUDE_USAGE_URL, headers)
                except urllib.error.HTTPError as retry_error:
                    if retry_error.code == 429:
                        mark_claude_cooldown(retry_after_seconds(retry_error, CLAUDE_COOLDOWN_SECONDS))
                    else:
                        hold_claude_cooldown()
                    raise
            else:
                hold_claude_cooldown()
                raise
        elif error.code == 429:
            mark_claude_cooldown(retry_after_seconds(error, CLAUDE_COOLDOWN_SECONDS))
            raise
        else:
            raise
    if not isinstance(payload, dict):
        return empty_claude()
    mark_claude_cooldown(CLAUDE_COOLDOWN_SECONDS)
    return claude_payload(payload, level)


def usage_windows(entry) -> bool:
    windows = entry.get("windows") if isinstance(entry, dict) else None
    return isinstance(windows, dict) and "session" in windows and "weekly" in windows


def cached() -> dict | None:
    if not CACHE.is_file():
        return None
    if CLAUDE_PLAN_ACTIVE and claude_credentials_newer_than(CACHE):
        return None
    age = time.time() - CACHE.stat().st_mtime
    if age > CACHE_TTL:
        return None
    data = load_json(CACHE)
    if not isinstance(data, dict):
        return None
    if not all(key in data for key in ("codex", "grok", "glm", "claude")):
        return None
    if not usage_windows(data.get("glm")) or not usage_windows(data.get("claude")):
        return None
    expired = claude_reading_expired(data.get("claude"))
    data["claude"] = settle_claude(data.get("claude"))
    # A window that already reset is not the latest 5-hour state. A live
    # token can read the new window without waiting out a stale cooldown.
    if CLAUDE_PLAN_ACTIVE and expired and claude_token_is_live():
        return None
    claude = data.get("claude")
    # A failed reading is not a result to keep showing. The cooldown still
    # stops the HTTP call; the next poll after it elapses fetches again.
    # An inactive Claude plan stores that empty reading on purpose. Treating
    # it as a miss rewrites the cache on every poll, so a failed Grok
    # reading never ages out and the Grok radial stays fetching.
    if CLAUDE_PLAN_ACTIVE and isinstance(claude, dict) and not claude.get("ok"):
        return None
    return data


def last_reading() -> dict | None:
    """The last reading at any age, to show while a refresh runs."""
    data = load_json(CACHE) if CACHE.is_file() else None
    if not isinstance(data, dict) or not all(key in data for key in ("codex", "grok", "glm", "claude")):
        return None
    # Another login's Claude reading is not this account's.
    if claude_credentials_newer_than(CACHE):
        data["claude"] = empty_claude()
    else:
        data["claude"] = settle_claude(data.get("claude"))
    return data


def start_refresh(lock_path: Path) -> None:
    """Refresh in a detached process that holds the lock on its stdin. A
    caller's timeout cannot kill it before the cache is written, and no
    reader waits on the network. A refresh already running is left alone."""
    handle = lock_path.open("a+")
    with handle:
        try:
            fcntl.flock(handle, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except OSError:
            return
        try:
            subprocess.Popen(
                [sys.executable, str(Path(__file__).resolve()), "--refresh"],
                stdin=handle,
                stdout=subprocess.DEVNULL,
                stderr=subprocess.DEVNULL,
                start_new_session=True,
            )
        except OSError:
            pass


def refresh_usage() -> dict:
    previous = load_json(CACHE) if CACHE.is_file() else None
    if not isinstance(previous, dict):
        previous = {}
    data = {
        "codex": dict(EMPTY["codex"]) if not CODEX_PLAN_ACTIVE else prefer_ok(dict(EMPTY["codex"]), previous.get("codex")),
        "grok": prefer_ok(dict(EMPTY["grok"]), previous.get("grok")),
        "glm": empty_glm() if not GLM_PLAN_ACTIVE else prefer_ok(empty_glm(), previous.get("glm")),
        "claude": empty_claude() if not CLAUDE_PLAN_ACTIVE else prefer_ok(empty_claude(), previous.get("claude")),
    }
    age = time.time() - CACHE.stat().st_mtime if CACHE.is_file() else CACHE_TTL + 1
    if age > CACHE_TTL:
        fetches = [("grok", fetch_grok)]
        if CODEX_PLAN_ACTIVE:
            fetches.insert(0, ("codex", fetch_codex))
        if GLM_PLAN_ACTIVE:
            fetches.append(("glm", fetch_glm))
        for name, fetch in fetches:
            try:
                data[name] = prefer_ok(fetch(), previous.get(name))
            except Exception:
                pass
    if CLAUDE_PLAN_ACTIVE:
        previous_claude = previous.get("claude")
        settled = settle_claude(previous_claude if isinstance(previous_claude, dict) else None)
        force_claude = claude_reading_expired(previous_claude) and claude_token_is_live()
        if force_claude or not claude_on_cooldown():
            try:
                data["claude"] = settle_claude(prefer_ok(fetch_claude(force=force_claude), previous_claude))
            except Exception:
                data["claude"] = settled
        else:
            data["claude"] = settled
    else:
        data["claude"] = empty_claude()
    try:
        # Readers do not take the lock, so the cache is replaced whole.
        partial = CACHE.with_name(CACHE.name + ".tmp")
        partial.write_text(json.dumps(data, separators=(",", ":")))
        os.replace(partial, CACHE)
    except Exception:
        pass
    return data


def main() -> None:
    CACHE.parent.mkdir(parents=True, exist_ok=True)
    lock_path = CACHE.with_name(CACHE.name + ".lock")
    if sys.argv[1:] == ["--refresh"]:
        # start_refresh passed the held lock as stdin. Keep it off fd 0 so a
        # grok or claude child does not hold it past this process.
        lock = os.dup(0)
        os.dup2(os.open(os.devnull, os.O_RDONLY), 0)
        try:
            if cached() is None:
                refresh_usage()
        finally:
            os.close(lock)
        return
    data = cached()
    if data is None:
        start_refresh(lock_path)
        # The last good reading shows now; the next poll reads the refresh.
        data = last_reading()
    if data is None:
        # Nothing was read yet, so wait for the refresh to write one.
        with lock_path.open("a+") as handle:
            fcntl.flock(handle, fcntl.LOCK_EX)
            data = cached() or last_reading() or refresh_usage()
    if not GLM_PLAN_ACTIVE:
        data["glm"] = empty_glm()
    if not CODEX_PLAN_ACTIVE:
        data["codex"] = dict(EMPTY["codex"])
    if not CLAUDE_PLAN_ACTIVE:
        data["claude"] = empty_claude()
    print(json.dumps(data, separators=(",", ":")))


if __name__ == "__main__":
    main()
