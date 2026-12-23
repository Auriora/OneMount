#!/bin/bash
# Run only against a locally built package and a TestIT_FS_DebSeed database.
# No host bus, home, account, network or host cgroup directory is mounted.
set -euo pipefail
deb=$(realpath "${1:?expected a local .deb}")
db=$(realpath "${2:?expected the synthetic onemount.db}")
test -f "$deb" && test -f "$db" || exit 2
timeout 180 docker run -i --rm --network none --tmpfs /run -u 0 \
    --cgroupns private --cap-add SYS_ADMIN --security-opt apparmor=unconfined \
    --device /dev/fuse -v "$deb:/test.deb:ro" -v "$db:/seed.db:ro" \
    --entrypoint bash "${ONEMOUNT_DEB_CHECK_IMAGE:-onemount-deb-builder:latest}" -s <<'CHECK'
set -euo pipefail
# Delegate a subtree of this container's private cgroup v2 namespace.
test "$(cat /proc/self/cgroup)" = "0::/"
mount -o remount,rw /sys/fs/cgroup
mkdir /sys/fs/cgroup/omtest
echo $$ >/sys/fs/cgroup/omtest/cgroup.procs
chown builder /sys/fs/cgroup/omtest{,/cgroup.procs,/cgroup.subtree_control,/cgroup.threads}

dpkg -i /test.deb
dir=/home/builder/.cache/onemount/tmp-probe
mkdir -p "$dir" /tmp/probe
cp /seed.db "$dir/onemount.db"
echo '{"account":"test@example.invalid","access_token":"synthetic","expires_at":4102444800}' >"$dir/auth_tokens.json"
chown -R builder /home/builder/.cache /tmp/probe
runtime=/run/user/$(id -u builder)
mkdir -p /run/systemd/system
install -d -m 700 -o builder "$runtime"
as_builder() { runuser -u builder -- env XDG_RUNTIME_DIR="$runtime" "$@"; }
ctl() { as_builder systemctl --user "$@"; }
as_builder /lib/systemd/systemd --user &
for attempt in {1..100}; do
    test -S "$runtime/systemd/private" && break
    sleep .1
done
ctl is-system-running --wait
unit=$(systemd-escape --path --template=onemount@.service /tmp/probe)
ctl enable --now "$unit"
for attempt in {1..1200}; do
    grep -q ' /tmp/probe ' /proc/mounts && break
    sleep .1
done
ctl is-active "$unit"
as_builder mountpoint /tmp/probe
as_builder grep -Fx 'Name=test@example.invalid' /tmp/probe/.xdg-volume-info
ctl disable --now "$unit"
if grep -q ' /tmp/probe ' /proc/mounts; then exit 1; fi
dpkg --purge onemount
ctl daemon-reload
test "$(ctl show -p LoadState --value "$unit")" = not-found
test ! -e /usr/bin/onemount
echo 'Offline activation, metadata, unmount and purge passed'
CHECK
