#!/bin/sh
# Run with sudo only inside an expendable VM. The daemon and image are private.
set -eu

if [ "${LOCALOPS_DISPOSABLE_VM:-}" != 1 ] || [ "$(id -u)" != 0 ] || ! systemd-detect-virt --vm >/dev/null 2>&1; then
  echo "requires root inside an explicitly disposable VM" >&2
  exit 2
fi
if [ "$#" -ne 2 ] || [ ! -x "$1" ] || [ ! -f "$2" ]; then
  echo "usage: LOCALOPS_DISPOSABLE_VM=1 sudo test_disposable_docker_vm.sh <management.test> <rootfs.tar>" >&2
  exit 2
fi
test_user=${SUDO_USER:-}
if [ -z "$test_user" ] || [ "$test_user" = root ]; then
  echo "run with sudo from the unprivileged test account" >&2
  exit 2
fi
test_group=$(id -gn "$test_user")

root=$(mktemp -d /tmp/localops-docker-action-XXXXXXXX)
chown "root:$test_group" "$root"
chmod 0750 "$root"
socket="$root/docker.sock"
namespace="localops-v1-${root##*/}"
plugins_namespace="localops-v1-plugins-${root##*/}"
daemon_pid=""
container_id=""
ready=0
namespace_owned=0
cleanup() {
  status=$?
  trap - EXIT HUP INT TERM
  if [ -n "$container_id" ]; then
    docker --host "unix://$socket" rm -f "$container_id" >/dev/null 2>&1 || :
    docker --host "unix://$socket" image rm localops-v1-probe:temp >/dev/null 2>&1 || :
  fi
  if [ -n "$daemon_pid" ]; then
    kill "$daemon_pid" >/dev/null 2>&1 || :
    wait "$daemon_pid" >/dev/null 2>&1 || :
  fi
  if [ "$namespace_owned" = 1 ]; then
    if ctr namespaces ls -q | grep -Fxq "$namespace"; then
      if ! ctr namespaces rm "$namespace" >/dev/null 2>&1; then
        echo "private containerd namespace was not removed: $namespace" >&2
        status=1
      fi
    fi
    if ctr namespaces ls -q | grep -Fxq "$plugins_namespace"; then
      if ! ctr namespaces rm "$plugins_namespace" >/dev/null 2>&1; then
        echo "private containerd plugins namespace was not removed: $plugins_namespace" >&2
        status=1
      fi
    fi
  fi
  rm -rf "$root"
  exit "$status"
}
trap cleanup EXIT
trap 'exit 143' HUP INT TERM
existing_namespaces=$(ctr namespaces ls -q)
if printf '%s\n' "$existing_namespaces" | grep -Fxq "$namespace" ||
   printf '%s\n' "$existing_namespaces" | grep -Fxq "$plugins_namespace"; then
  echo "refusing to reuse an existing containerd namespace" >&2
  exit 2
fi
namespace_owned=1
printf 'private-vm\n' > "$root/.localops-fixture"
chgrp "$test_group" "$root/.localops-fixture"
chmod 0640 "$root/.localops-fixture"
printf '{}\n' > "$root/daemon.json"
dockerd --config-file "$root/daemon.json" --group="$test_group" \
  --host "unix://$socket" --data-root "$root/data" --exec-root "$root/exec" \
  --pidfile "$root/docker.pid" --containerd=/run/containerd/containerd.sock \
  --containerd-namespace="$namespace" --containerd-plugins-namespace="$plugins_namespace" \
  --iptables=false --ip6tables=false --bridge=none --storage-driver=vfs \
  --userland-proxy=false > "$root/daemon.log" 2>&1 &
daemon_pid=$!
for _ in $(seq 1 100); do
  if docker --host "unix://$socket" version >/dev/null 2>&1; then
    ready=1
    break
  fi
  sleep 0.2
done
if [ "$ready" != 1 ]; then
  cat "$root/daemon.log" >&2
  exit 1
fi
docker --host "unix://$socket" import --change 'CMD ["/hold"]' "$2" localops-v1-probe:temp >/dev/null
container_id=$(docker --host "unix://$socket" create --name localops-v1-probe \
  --network none --security-opt apparmor=unconfined localops-v1-probe:temp)
runuser -u "$test_user" -- env \
  LOCALOPS_DISPOSABLE_VM=1 \
  LOCALOPS_DISPOSABLE_DOCKER_FIXTURE=1 \
  LOCALOPS_DISPOSABLE_DOCKER_ROOT="$root" \
  LOCALOPS_DISPOSABLE_DOCKER_ID="$container_id" \
  LOCALOPS_DISPOSABLE_DOCKER_RESTART=1 \
  "$1" -test.run='^TestDockerPolicyWithPrivateDaemon$' -test.v
