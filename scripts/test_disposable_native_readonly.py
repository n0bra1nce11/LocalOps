#!/usr/bin/env python3
"""Exercise real local read-only APIs in a disposable Linux VM."""

import http.cookiejar
import json
import os
import signal
import socket
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request
from pathlib import Path


PASSWORD = "localops native disposable passphrase"
ROUTES = (
    "system",
    "ports",
    "processes",
    "docker",
    "services",
    "storage",
    "storage/partitions",
    "network",
    "history",
    "activity",
    "settings",
)


def check_fixture() -> Path:
    if os.environ.get("LOCALOPS_DISPOSABLE_VM") != "1" or os.geteuid() == 0:
        raise RuntimeError("requires an unprivileged disposable VM opt-in")
    if subprocess.run(["systemd-detect-virt", "--vm"], capture_output=True).returncode != 0:
        raise RuntimeError("requires a virtual machine")
    if len(sys.argv) != 2:
        raise RuntimeError("usage: LOCALOPS_DISPOSABLE_VM=1 test_disposable_native_readonly.py <localops>")
    binary = Path(sys.argv[1]).resolve()
    if not binary.is_file() or not os.access(binary, os.X_OK):
        raise RuntimeError("LocalOps executable unavailable")
    return binary


def main() -> None:
    binary = check_fixture()
    with tempfile.TemporaryDirectory(prefix="localops-native-") as name:
        home = Path(name)
        with socket.socket() as probe:
            probe.bind(("127.0.0.1", 0))
            port = probe.getsockname()[1]
        base = f"http://127.0.0.1:{port}"
        env = os.environ.copy()
        env.update(
            HOME=name,
            XDG_STATE_HOME=str(home / "state"),
            XDG_CONFIG_HOME=str(home / "config"),
        )
        args = [str(binary), "-listen", f"127.0.0.1:{port}", "-state-dir", str(home / "state/localops")]
        subprocess.run(
            [str(binary), "init", *args[1:]],
            input=PASSWORD + "\n",
            text=True,
            check=True,
            env=env,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
        )
        server = subprocess.Popen(args, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        try:
            for _ in range(100):
                if server.poll() is not None:
                    raise RuntimeError(f"server exited early: {server.returncode}")
                try:
                    with urllib.request.urlopen(base + "/api/v1/health", timeout=1) as response:
                        if response.status == 200:
                            break
                except (urllib.error.URLError, TimeoutError):
                    time.sleep(0.1)
            else:
                raise RuntimeError("server did not become ready")

            try:
                urllib.request.urlopen(base + "/api/v1/system", timeout=5)
                raise RuntimeError("system API exposed without authentication")
            except urllib.error.HTTPError as error:
                if error.code != 401:
                    raise

            cookies = http.cookiejar.CookieJar()
            browser = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(cookies))
            login = urllib.request.Request(
                base + "/api/v1/login",
                data=json.dumps({"password": PASSWORD}).encode(),
                headers={"Origin": base, "Content-Type": "application/json"},
            )
            with browser.open(login, timeout=8) as response:
                if response.status != 200 or not json.load(response).get("csrf"):
                    raise RuntimeError("login failed")

            results = {}
            for route in ROUTES:
                with browser.open(base + "/api/v1/" + route, timeout=10) as response:
                    if response.status != 200 or response.headers.get("Cache-Control") != "no-store":
                        raise RuntimeError(f"{route} response invalid")
                    results[route] = json.load(response)
            if "Debian" not in results["system"].get("os", "") or not results["system"].get("kernel"):
                raise RuntimeError("Debian system identity unavailable")
            for route in ("processes", "storage", "network"):
                if not isinstance(results[route], list) or not results[route]:
                    raise RuntimeError(f"{route} inventory empty or malformed")
            services = results["services"]
            if services["system"]["status"] != "available" or services["user"]["status"] != "available":
                raise RuntimeError("Debian systemd scopes unavailable")
            if results["docker"]["status"] not in ("available", "unavailable", "permission_denied"):
                raise RuntimeError("Docker availability not classified")
            print(
                "Debian read-only APIs passed:",
                len(ROUTES),
                "routes; system/user systemd available; Docker",
                results["docker"]["status"],
            )
        finally:
            if server.poll() is None:
                server.send_signal(signal.SIGTERM)
            try:
                server.wait(timeout=10)
            except subprocess.TimeoutExpired:
                server.kill()
                server.wait(timeout=5)
            if server.returncode != 0:
                raise RuntimeError(f"server shutdown status {server.returncode}")


if __name__ == "__main__":
    main()
