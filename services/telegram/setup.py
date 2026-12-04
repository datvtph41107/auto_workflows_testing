#!/usr/bin/env python3
"""Local operator setup/check/probe; never prints token or Authorization."""
import argparse
import getpass
import json
import os
from pathlib import Path
import re
import secrets
import urllib.error
import urllib.request

ENV = Path(__file__).resolve().with_name(".env")
BASE = "http://127.0.0.1:18082"
PROBE = "Telegram Service — controlled lab probe v1."

class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None

OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())

def request(url, payload=None, key=None):
    headers = {}
    if key:
        headers["Authorization"] = "Bearer " + key
    if payload is not None:
        headers["Content-Type"] = "application/json"
    req = urllib.request.Request(url, data=None if payload is None else json.dumps(payload).encode(), headers=headers)
    try:
        with OPENER.open(req, timeout=45) as response:
            raw = response.read(1048577)
            if len(raw) > 1048576:
                raise SystemExit("Response too large; stop.")
            return json.loads(raw)
    except urllib.error.HTTPError as exc:
        # Do not print request URL or raw upstream payload; may contain token/data.
        raise SystemExit(f"HTTP {exc.code}; stop and inspect local service/status.") from None
    except (OSError, ValueError):
        raise SystemExit("Request failed or outcome unknown. Inspect status; do not retry send blindly.") from None

def configure():
    if ENV.exists():
        raise SystemExit(".env already exists; not overwritten.")
    token = getpass.getpass("BotFather token (hidden): ").strip()
    if not re.fullmatch(r"[0-9]+:[A-Za-z0-9_-]+", token):
        raise SystemExit("Invalid token format.")
    api = "https://api.telegram.org/bot" + token + "/"
    me = request(api + "getMe", {})
    if not me.get("ok") or not me.get("result", {}).get("is_bot"):
        raise SystemExit("Bot identity verification failed.")
    print("Bot verified:", me["result"]["username"])
    print("Use a newly created dedicated bot; no webhook or other update consumer.")
    result = request(api + "getUpdates", {"timeout": 0, "limit": 100})
    if not result.get("ok"):
        raise SystemExit("Cannot read updates. Do not delete a webhook or reset offset.")
    ids = set()
    for update in result.get("result", []):
        for field in ("channel_post", "my_chat_member"):
            chat = update.get(field, {}).get("chat", {})
            if chat.get("type") == "channel" and isinstance(chat.get("id"), int) and chat["id"] < 0:
                ids.add(chat["id"])
    print("Candidate channel IDs:", ", ".join(map(str, sorted(ids))) or "(none)")
    print("If empty, check bot admin permission and post a manual message in your private test channel, then rerun configure.")
    target = input("Enter exact private test channel ID (blank cancels): ").strip()
    if not re.fullmatch(r"-[1-9][0-9]{0,18}", target) or int(target) not in ids:
        raise SystemExit("No matching discovered channel ID. No config written.")
    check = request(api + "getChat", {"chat_id": int(target)})
    ch = check.get("result", {})
    if not check.get("ok") or ch.get("id") != int(target) or ch.get("type") != "channel" or ch.get("username"):
        raise SystemExit("Expected the private test channel, not a public channel.")
    rights = request(api + "getChatMember", {"chat_id": int(target), "user_id": me["result"]["id"]})
    member = rights.get("result", {})
    if not rights.get("ok") or not (member.get("status") == "creator" or (member.get("status") == "administrator" and member.get("can_post_messages") is True)):
        raise SystemExit("Bot must have channel posting rights.")
    key = secrets.token_hex(32)
    fd = os.open(ENV, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
    with os.fdopen(fd, "w") as f:
        f.write(f"TELEGRAM_BOT_TOKEN={token}\nTELEGRAM_CHAT_ID={target}\nINTERNAL_API_KEY={key}\n")
    print("Configured local .env (mode 0600). No message sent.")

def config():
    try:
        values = dict(line.split("=", 1) for line in ENV.read_text().splitlines() if line)
        key = values["INTERNAL_API_KEY"]
        target = values["TELEGRAM_CHAT_ID"]
        if not re.fullmatch(r"[a-f0-9]{64}", key) or not re.fullmatch(r"-[1-9][0-9]*", target):
            raise ValueError()
        return key, target
    except (OSError, KeyError, ValueError):
        raise SystemExit("Invalid/missing .env; use configure first.") from None

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("action", choices=["configure", "check", "status", "send"])
    action = p.parse_args().action
    if action == "configure":
        configure()
        return
    key, target = config()
    if action == "check":
        result = request(BASE + "/bot/check", key=key)
    elif action == "status":
        result = request(BASE + "/posts/probe", key=key)
    else:
        print("Target channel:", target)
        print("Exact message:", PROBE)
        if input("Type SEND to approve this single test message: ") != "SEND":
            raise SystemExit("Cancelled.")
        result = request(BASE + "/posts/probe", {"confirm": "telegram-probe-v1"}, key=key)
    print(json.dumps(result, indent=2, ensure_ascii=False))

if __name__ == "__main__":
    main()
