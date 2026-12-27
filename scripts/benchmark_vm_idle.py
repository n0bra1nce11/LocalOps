#!/usr/bin/env python3
"""Measure a test-owned unprivileged LocalOps process in a disposable VM."""

import argparse
import os
import pathlib
import platform
import socket
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=pathlib.Path)
    parser.add_argument("--seconds", type=int, default=60)
    args = parser.parse_args()
    if os.geteuid() == 0 or os.environ.get("LOCALOPS_DISPOSABLE_VM") != "1":
        parser.error("run unprivileged in an explicitly disposable VM")
    if args.seconds < 5 or args.seconds > 300:
        parser.error("seconds must be 5..300")
    if subprocess.run(["systemd-detect-virt", "--vm"], stdout=subprocess.DEVNULL).returncode:
        parser.error("a VM is required")
    with tempfile.TemporaryDirectory(prefix="localops-vm-benchmark-") as name:
        state = pathlib.Path(name) / "state"
        with socket.socket() as probe:
            probe.bind(("127.0.0.1", 0))
            address = f"127.0.0.1:{probe.getsockname()[1]}"
        password = "localops disposable VM benchmark passphrase"
        args_base = [str(args.binary.resolve()), "-state-dir", str(state), "-listen", address]
        subprocess.run([args_base[0], "init", *args_base[1:]], input=password + "\n", text=True,
                       stdout=subprocess.DEVNULL, check=True)
        server = subprocess.Popen(args_base, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        try:
            for _ in range(100):
                if server.poll() is not None:
                    raise RuntimeError(f"server exited with {server.returncode}")
                try:
                    with urllib.request.urlopen(f"http://{address}/api/v1/health", timeout=1) as response:
                        if response.status == 200:
                            break
                except (urllib.error.URLError, TimeoutError):
                    time.sleep(0.1)
            else:
                raise RuntimeError("server did not become ready")
            print(f"environment={platform.platform()}")
            print(f"logical_cpus={os.cpu_count()}")
            print(f"load_average_before={os.getloadavg()[0]:.2f}")
            subprocess.run([sys.executable, str(pathlib.Path(__file__).with_name("benchmark_idle.py")),
                            str(server.pid), "--seconds", str(args.seconds)], check=True)
            print(f"load_average_after={os.getloadavg()[0]:.2f}")
        finally:
            server.terminate()
            try:
                server.wait(timeout=5)
            except subprocess.TimeoutExpired:
                server.kill()
                server.wait(timeout=5)


if __name__ == "__main__":
    main()
