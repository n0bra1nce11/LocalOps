#!/bin/sh
# Run only inside an explicitly disposable VM with a compiled management test binary.
set -eu

if [ "${LOCALOPS_DISPOSABLE_VM:-}" != 1 ] || [ "$(id -u)" = 0 ] || ! systemd-detect-virt --vm >/dev/null 2>&1; then
  echo "requires an unprivileged disposable VM" >&2
  exit 2
fi
if [ "$#" -ne 1 ] || [ ! -x "$1" ] || [ -z "${XDG_RUNTIME_DIR:-}" ]; then
  echo "usage: LOCALOPS_DISPOSABLE_VM=1 test_disposable_systemd_vm.sh <management.test>" >&2
  exit 2
fi

unit_dir="$XDG_RUNTIME_DIR/systemd/user"
umask 077
mkdir -p "$unit_dir"
unit_path=$(mktemp "$unit_dir/lo-v1-fixture-XXXXXXXX.service")
unit=${unit_path##*/}
if systemctl --user list-units "$unit" --all --no-legend | grep -q .; then
  rm -f "$unit_path"
  echo "temporary unit name is already loaded" >&2
  exit 2
fi
cleanup() {
  systemctl --user stop "$unit" >/dev/null 2>&1 || :
  rm -f "$unit_path"
  systemctl --user daemon-reload >/dev/null 2>&1 || :
  systemctl --user reset-failed "$unit" >/dev/null 2>&1 || :
}
trap cleanup EXIT HUP INT TERM
cat > "$unit_path" <<'UNIT'
[Unit]
Description=LocalOps disposable manager fixture

[Service]
Type=simple
ExecStart=/usr/bin/sleep 600
Restart=no
UNIT
systemctl --user daemon-reload
systemctl --user start "$unit"
systemctl --user stop "$unit"
LOCALOPS_DISPOSABLE_SYSTEMD_UNIT="$unit" \
LOCALOPS_DISPOSABLE_SYSTEMD_PATH="$unit_path" \
  "$1" -test.run='^TestServicePolicyWithDisposableUserManager$' -test.v
