#!/usr/bin/env python3
"""Run on a different machine. Cron can deliver stdout to MAILTO."""
import argparse
import fcntl
from http.client import HTTPException
import ipaddress
import json
import os
from pathlib import Path
import socket
import tempfile
from urllib.parse import urlsplit
from urllib.request import HTTPRedirectHandler, Request, build_opener


def is_public(host):
    try:
        addresses = [ipaddress.ip_address(host)]
    except ValueError:
        try:
            addresses = [ipaddress.ip_address(info[4][0])
                         for info in socket.getaddrinfo(host, None, proto=socket.IPPROTO_TCP)]
        except (OSError, ValueError):
            return False
    return all(address.is_global for address in addresses)


def checked_url(url, allow_private):
    """只监测公网的 http/https 地址；回环、内网与保留地址要显式放行。"""
    parts = urlsplit(url)
    if parts.scheme not in ("http", "https") or not parts.hostname:
        raise ValueError("监测地址只支持 http/https")
    if not allow_private and not is_public(parts.hostname):
        raise ValueError("监测地址是回环、内网或保留地址，确需监测时加 --allow-private")
    return url


def opener(allow_private):
    # 重定向的每一跳同样要过校验，否则一次跳转就能绕过对内网地址的限制。
    class CheckedRedirects(HTTPRedirectHandler):
        def redirect_request(self, req, fp, code, msg, headers, newurl):
            checked_url(newurl, allow_private)
            return super().redirect_request(req, fp, code, msg, headers, newurl)

    return build_opener(CheckedRedirects)


def probe(url, open_url):
    try:
        with open_url.open(Request(url, headers={"Cache-Control": "no-cache"}), timeout=8) as r:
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
    parser.add_argument("--allow-private", action="store_true",
                        help="allow loopback or private addresses, for internal monitoring and local tests")
    args = parser.parse_args()
    if args.threshold < 1:
        parser.error("threshold must be positive")
    try:
        target = checked_url(args.url, args.allow_private)
    except ValueError as err:
        parser.error(str(err))
    state = args.state
    state.parent.mkdir(parents=True, exist_ok=True)
    with open(str(state) + ".lock", "a") as lock:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            return
        prior = json.loads(state.read_text()) if state.exists() else {}
        if prior.get("url") != target:
            prior = {}
        current, message = transition(prior, probe(target, opener(args.allow_private)), args.threshold)
        if message:
            print(f"CraneStarter {message}  {target}", flush=True)
        with tempfile.NamedTemporaryFile(mode="w", dir=state.parent, delete=False) as tmp:
            json.dump(dict(current, url=target), tmp)
        os.replace(tmp.name, state)


if __name__ == "__main__":
    main()
