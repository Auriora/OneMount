#!/usr/bin/env bash
# Called by TestIT_FS_OnlyOffice in an isolated Linux test container.
set -euo pipefail
[[ -f /.dockerenv && $# == 2 && $1 == /*/probe.* ]] || exit 2
export HOME=$(mktemp -d)
export LANG=C.UTF-8 XDG_RUNTIME_DIR="$HOME" DISPLAY=:87
export GSETTINGS_BACKEND=memory
Xvfb "$DISPLAY" -screen 0 1280x900x24 -nolisten tcp >"$HOME/display.log" 2>&1 &
display_pid=$!
trap 'kill "$display_pid" 2>/dev/null || true' EXIT
sleep .4
metacity --compositor=none >"$HOME/wm.log" 2>&1 &
wm_pid=$!
trap 'kill "$wm_pid" "$display_pid" 2>/dev/null || true' EXIT
sleep .4
export LD_LIBRARY_PATH="$PWD:$PWD/converter:${LD_LIBRARY_PATH:-}"
open_document() {
    ./DesktopEditors "$1" >"$HOME/editor.log" 2>&1 &
    editor_pid=$!
    sleep 5
    local window
    window=$(xdotool search --onlyvisible --name "probe[.]${1##*.}" | head -1)
    xdotool windowfocus "$window"
    xdotool mousemove 550 415 click 1
    sleep .4
    xdotool key ctrl+Home
    # The qualification schedule assigns a fresh row to each spreadsheet
    # generation. Select that same cell when reopening to check the marker.
    if [[ $1 == *.xlsx && $2 =~ ^OM.*D([1-7])S([1-8])xlsxZ$ ]]; then
        local row=$(( (BASH_REMATCH[1] - 1) * 8 + BASH_REMATCH[2] - 1 ))
        if (( row > 0 )); then xdotool key --repeat "$row" Down; fi
    fi
}
close_document() {
    xdotool key ctrl+w
    sleep 1
    if xdotool search --onlyvisible --name "probe[.]${1##*.}" >/dev/null; then
        echo "OnlyOffice did not close the document" >&2
        exit 1
    fi
}
open_document "$1" "$2"
xdotool type --delay 50 "$2"
xdotool key Return
sleep .5
xdotool key ctrl+s
sleep 2
if [[ ${ONEMOUNT_INJECT_FULL:-} == 1 ]]; then
    # Retain the actual editor response for manual assessment.
    xwd -root -silent -out "${ONEMOUNT_OFFICE_OUTPUT:?}/full-${1##*.}.xwd"
    kill "$editor_pid"
    wait "$editor_pid" || true
    exit 0
fi
close_document "$1"
open_document "$1" "$2"
if [[ $1 == *.docx ]]; then xdotool key ctrl+a; fi
xdotool key ctrl+c
sleep .4
text=$(timeout 2 xclip -selection clipboard -o)
[[ "$text" == *"$2"* ]] || { echo "Edit missing in reopened editor" >&2; exit 1; }
close_document "$1"
xdotool key ctrl+q
