#!/bin/bash
# Called only by the isolated Docker desktop test with its private session bus.
set -euo pipefail
mount=${1:?missing fixture mount}
src=$(dirname "$(realpath "$0")")/../internal/nemo/src/nemo-onemount.py
home=$(mktemp -d)
export HOME="$home" XDG_RUNTIME_DIR="$home/runtime" PYTHONUNBUFFERED=1 GSETTINGS_BACKEND=memory
ext="$home/.local/share/nemo-python/extensions"
mkdir -p "$ext" "$XDG_RUNTIME_DIR"
cp "$src" "$ext/nemo-onemount.py"
# Observe the real callback and record only the emblem accepted by Nemo.
cat >>"$ext/nemo-onemount.py" <<'PY'

_update = OneMountExtension.update_file_info

def _observe(self, file, *args):
    if file.get_name() != "Readiness.txt":
        return _update(self, file, *args)

    class ObservedFile:
        def __getattr__(self, name):
            return getattr(file, name)

        def add_emblem(self, name):
            file.add_emblem(name)
            print("accepted", name, flush=True)

    return _update(self, ObservedFile(), *args)

OneMountExtension.update_file_info = _observe
PY

trap 'rm -rf -- "$home"' EXIT
xvfb-run -a bash -s -- "$mount" <<'PROBE'
set -eu
nemo --no-desktop "$1" >"$HOME/nemo.log" 2>&1 &
client=$!
trap 'kill "$client" 2>/dev/null || true; wait "$client" || true' EXIT
for attempt in {1..100}; do
    if grep -qx 'accepted emblem-synchronizing-locally-modified' "$HOME/nemo.log"; then
        echo "Nemo accepted the pending edit emblem"
        exit 0
    fi
    kill -0 "$client" 2>/dev/null || break
    sleep 0.1
done
echo "Nemo did not acknowledge the pending edit emblem" >&2
exit 1
PROBE
