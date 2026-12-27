#!/usr/bin/env python3
"""Exercise LocalOps Docker actions against a daemon confined to a user namespace.

The daemon has a private network, mount, PID and cgroup namespace, socket and
data root. This script never connects to the host Docker socket or downloads an
image. It requires unprivileged user namespaces and subordinate ID mappings.
"""

import io
import os
import pwd
import signal
import subprocess
import sys
import tarfile
import tempfile
from pathlib import Path


REPO = Path(__file__).resolve().parent.parent
GO = os.environ.get("LOCALOPS_GO") or (
    "/usr/lib/go-1.26/bin/go" if Path("/usr/lib/go-1.26/bin/go").exists() else "go"
)


def subordinate_start(path: str, username: str, uid: int) -> int:
    for line in Path(path).read_text().splitlines():
        name, start, count = line.split(":")
        if name in (username, str(uid)) and int(count) >= 65536:
            return int(start)
    raise RuntimeError(f"no 65536-ID subordinate mapping in {path}")


def run(args: list[str], **kwargs: object) -> subprocess.CompletedProcess[str]:
    return subprocess.run(args, check=True, text=True, cwd=REPO, **kwargs)


def main() -> int:
    if os.geteuid() == 0:
        raise RuntimeError("run as an unprivileged user")
    username = pwd.getpwuid(os.getuid()).pw_name
    subuid = subordinate_start("/etc/subuid", username, os.getuid())
    subgid = subordinate_start("/etc/subgid", username, os.getuid())
    env = os.environ.copy()
    env.update(GOTOOLCHAIN="local", GOCACHE="/tmp/localops-go-cache", CGO_ENABLED="0")
    with tempfile.TemporaryDirectory(prefix="localops-docker-action-") as name:
        root = Path(name)
        (root / ".localops-fixture").write_text("private-userns\n")
        for directory in ("empty-run", "data", "exec", "docker-config"):
            (root / directory).mkdir()
        (root / "hold.go").write_text(
            'package main\nimport "time"\nfunc main() { time.Sleep(60*time.Second) }\n'
        )
        run([GO, "build", "-o", str(root / "hold"), str(root / "hold.go")], env=env)
        run([GO, "test", "-c", "-o", str(root / "management.test"), "./internal/management"], env=env)
        with tarfile.open(root / "rootfs.tar", "w") as archive:
            data = (root / "hold").read_bytes()
            item = tarfile.TarInfo("hold")
            item.mode = 0o755
            item.size = len(data)
            item.uid = item.gid = 0
            item.uname = item.gname = "root"
            archive.addfile(item, io.BytesIO(data))

        script = r'''
set -eu
mount --make-rprivate /
mount -t proc proc /proc
mount -t cgroup2 cgroup2 /sys/fs/cgroup
mount --bind "$1/empty-run" /var/run
export DOCKER_CONFIG="$1/docker-config"
/usr/sbin/dockerd --group=root --host "unix://$1/docker.sock" \
  --data-root "$1/data" --exec-root "$1/exec" --pidfile "$1/docker.pid" \
  --iptables=false --ip6tables=false --bridge=none --storage-driver=vfs \
  --userland-proxy=false > "$1/daemon.log" 2>&1 &
daemon_pid=$!
trap 'kill "$daemon_pid" 2>/dev/null || :; wait "$daemon_pid" 2>/dev/null || :' EXIT
tries=0
until docker --host "unix://$1/docker.sock" version >/dev/null 2>&1; do
  tries=$((tries+1))
  if [ "$tries" -ge 100 ]; then cat "$1/daemon.log"; exit 14; fi
  sleep 0.1
done
docker --host "unix://$1/docker.sock" import --change 'CMD ["/hold"]' \
  "$1/rootfs.tar" localops-probe:temp >/dev/null
container_id=$(docker --host "unix://$1/docker.sock" create --name localops-probe \
  --network none --security-opt apparmor=unconfined localops-probe:temp)
export LOCALOPS_DISPOSABLE_DOCKER_ROOT="$1"
export LOCALOPS_DISPOSABLE_DOCKER_ID="$container_id"
export LOCALOPS_DISPOSABLE_DOCKER_FIXTURE=1
"$1/management.test" -test.run='^TestDockerPolicyWithPrivateDaemon$' -test.v
'''
        command = [
            "unshare", "--kill-child", "--user", "--map-root-user",
            "--map-users", f"1:{subuid}:65536", "--map-groups", f"1:{subgid}:65536",
            "--mount", "--pid", "--net", "--cgroup", "--fork",
            "sh", "-c", script, "sh", str(root),
        ]
        process = subprocess.Popen(command, cwd=REPO, text=True, start_new_session=True)
        try:
            result = process.wait(timeout=90)
        except subprocess.TimeoutExpired:
            os.killpg(process.pid, signal.SIGTERM)
            process.wait(timeout=10)
            raise RuntimeError("disposable Docker integration timed out")
        if result:
            print(f"Disposable Docker integration failed with exit code {result}", file=sys.stderr)
        return result


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (OSError, RuntimeError, subprocess.CalledProcessError) as error:
        print(error, file=sys.stderr)
        sys.exit(1)
