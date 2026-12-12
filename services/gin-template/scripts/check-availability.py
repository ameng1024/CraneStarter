#!/usr/bin/env python3
"""Run on a different machine. Cron can deliver stdout to MAILTO."""
import argparse
import fcntl
from http.client import HTTPException
import json
import os
from pathlib import Path
import tempfile
from urllib.request import Request, urlopen


def probe(url):
    try:
        with urlopen(Request(url, headers={"Cache-Control": "no-cache"}), timeout=8) as r:
            payload = json.loads(r.read(4096))
            return (r.status == 200 and isinstance(payload, dict)
                    and payload.get("code") == 0 and isinstance(payload.get("data"), dict)
                    and payload["data"].get("status") in ("ok", "ready"))
    except (HTTPException, OSError, ValueError):
        return False


def transition(state, healthy, threshold):
    failures = 0 if healthy else state.get("failures", 0) + 1
    was_down = state.get("down", False)
    down = not healthy and (was_down or failures >= threshold)
    message = None
    if down and not was_down:
        message = f"连续 {failures} 次检查失败"
    elif was_down and not down:
        message = "已恢复"
    return {"failures": failures, "down": down}, message


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("url", help="Crane /ready or /health URL")
    parser.add_argument("state", type=Path, help="One state file per monitored service")
    parser.add_argument("--threshold", default=3, type=int)
    args = parser.parse_args()
    if args.threshold < 1:
        parser.error("threshold must be positive")
    state = args.state
    state.parent.mkdir(parents=True, exist_ok=True)
    with open(str(state) + ".lock", "a") as lock:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            return
        prior = json.loads(state.read_text()) if state.exists() else {}
        if prior.get("url") != args.url:
            prior = {}
        current, message = transition(prior, probe(args.url), args.threshold)
        if message:
            print(f"CraneStarter {message}  {args.url}", flush=True)
        with tempfile.NamedTemporaryFile(mode="w", dir=state.parent, delete=False) as tmp:
            json.dump(dict(current, url=args.url), tmp)
        os.replace(tmp.name, state)


if __name__ == "__main__":
    main()
