#!/usr/bin/env python3
"""Smoke-test manual installation in a temporary home, without enabling a unit."""

import http.cookiejar
import json
import os
import shutil
import signal
import socket
import stat
import subprocess
import tempfile
import time
import urllib.error
import urllib.request
from pathlib import Path


REPO = Path(__file__).resolve().parent.parent
PASSWORD = "localops disposable install passphrase"


def check_mode(path: Path, expected: int) -> None:
    actual = stat.S_IMODE(path.stat().st_mode)
    if actual != expected:
        raise RuntimeError(f"{path.name} has mode {actual:04o}, expected {expected:04o}")


def main() -> None:
    if os.geteuid() == 0:
        raise RuntimeError("run as an unprivileged user")
    binary = REPO / "bin/localops"
    if not binary.is_file():
        raise RuntimeError("build bin/localops first")
    with tempfile.TemporaryDirectory(prefix="localops-install-") as name:
        home = Path(name)
        installed = home / ".local/bin/localops"
        unit = home / ".config/systemd/user/localops.service"
        subprocess.run(["install", "-Dm700", str(binary), str(installed)], check=True)
        subprocess.run(
            ["install", "-Dm600", str(REPO / "packaging/localops.service"), str(unit)],
            check=True,
        )
        check_mode(installed, 0o700)
        check_mode(unit, 0o600)
        if shutil.which("systemd-analyze"):
            source = unit.read_text()
            original = "ExecStart=%h/.local/bin/localops"
            if source.count(original) != 1:
                raise RuntimeError("unit ExecStart changed unexpectedly")
            validation_unit = home / "validated.service"
            validation_unit.write_text(source.replace(original, f"ExecStart={installed}"))
            subprocess.run(["systemd-analyze", "verify", str(validation_unit)], check=True)

        state = home / ".local/state/localops"
        config_dir = home / ".config/localops"
        config_dir.mkdir(mode=0o700)
        config = config_dir / "config.toml"
        config.write_text(
            'disabled_modules = "Docker,Services,Ports,Processes,Storage,Network"\n'
        )
        config.chmod(0o600)
        with socket.socket() as probe:
            probe.bind(("127.0.0.1", 0))
            port = probe.getsockname()[1]
        address = f"127.0.0.1:{port}"
        env = os.environ.copy()
        env.update(HOME=str(home), XDG_STATE_HOME=str(home / ".local/state"), XDG_CONFIG_HOME=str(home / ".config"))
        args = [str(installed), "-config", str(config), "-state-dir", str(state), "-listen", address]
        subprocess.run([args[0], "init", *args[1:]], input=PASSWORD + "\n", text=True, check=True, env=env, stdout=subprocess.DEVNULL)
        check_mode(state, 0o700)
        check_mode(state / "credential.json", 0o600)

        server = subprocess.Popen(args, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        try:
            base = f"http://{address}"
            for _ in range(100):
                if server.poll() is not None:
                    raise RuntimeError(f"server exited with status {server.returncode}")
                try:
                    with urllib.request.urlopen(base + "/api/v1/health", timeout=1) as response:
                        if response.status == 200:
                            break
                except (urllib.error.URLError, TimeoutError):
                    time.sleep(0.1)
            else:
                raise RuntimeError("server did not become ready")
            with urllib.request.urlopen(base + "/", timeout=2) as response:
                if response.status != 200 or b"<html" not in response.read().lower():
                    raise RuntimeError("embedded dashboard not served")
            try:
                urllib.request.urlopen(base + "/api/v1/settings", timeout=2)
                raise RuntimeError("unauthenticated settings were exposed")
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
            with browser.open(login, timeout=5) as response:
                if response.status != 200 or not json.load(response).get("csrf"):
                    raise RuntimeError("login did not establish a session")
            with browser.open(base + "/api/v1/settings", timeout=2) as response:
                if response.status != 200:
                    raise RuntimeError("authenticated settings unavailable")
            check_mode(state / "history.db", 0o600)
            print("disposable install, unit verification, login and embedded serving passed")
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
