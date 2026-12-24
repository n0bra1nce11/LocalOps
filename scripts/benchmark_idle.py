#!/usr/bin/env python3
"""Measure one LocalOps process's CPU and RSS without changing host state."""

import argparse
import os
import time


def read_cpu_ticks(pid: int) -> int:
    with open(f"/proc/{pid}/stat", encoding="ascii") as handle:
        fields = handle.read().rsplit(") ", 1)[1].split()
    return int(fields[11]) + int(fields[12])


def read_rss_kib(pid: int) -> int:
    with open(f"/proc/{pid}/status", encoding="ascii") as handle:
        for line in handle:
            if line.startswith("VmRSS:"):
                return int(line.split()[1])
    raise RuntimeError("VmRSS unavailable")


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("pid", type=int, help="PID of a disposable LocalOps instance")
    parser.add_argument("--seconds", type=float, default=15.0)
    args = parser.parse_args()
    if args.seconds <= 0 or args.seconds > 600:
        parser.error("seconds must be 0..600")
    ticks_per_second = os.sysconf("SC_CLK_TCK")
    started = time.monotonic()
    initial_ticks = read_cpu_ticks(args.pid)
    peak_rss = read_rss_kib(args.pid)
    while time.monotonic() - started < args.seconds:
        time.sleep(max(0.0, min(1.0, args.seconds - (time.monotonic() - started))))
        peak_rss = max(peak_rss, read_rss_kib(args.pid))
    elapsed = time.monotonic() - started
    cpu_percent = 100 * (read_cpu_ticks(args.pid) - initial_ticks) / ticks_per_second / elapsed
    print(f"duration_seconds={elapsed:.2f}")
    print(f"cpu_percent_of_one_core={cpu_percent:.3f}")
    print(f"peak_rss_mib={peak_rss / 1024:.2f}")


if __name__ == "__main__":
    main()
