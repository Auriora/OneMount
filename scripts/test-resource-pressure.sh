#!/usr/bin/env bash
# Run only disposable, offline cases. Keep raw Docker logs private.
set -euo pipefail
umask 077
export TEST_PACKAGE=./internal/fs
mkdir -p test-artifacts
report=$(mktemp -d test-artifacts/pressure-XXXXXXXX)
echo "Local evidence directory $report"
run_case() {
    local profile=$1 selector=$2
    local output="$report/$profile.log"
    if ! ONEMOUNT_PRESSURE_CASE="$profile" ./scripts/timeout-test-wrapper.sh "$selector" 60 >"$output" 2>&1; then
        echo "Failed $profile. Inspect the private log." >&2
        return 1
    fi
    grep -q '^--- PASS: TestIT_FS_Pressure' "$output"
    grep -q '^pressure exit=0 oom=false restarts=0 ' "$output"
    if grep -Eq '^--- SKIP:|WARNING: DATA RACE' "$output"; then
        echo "Incomplete $profile" >&2
        return 1
    fi
    grep -E '^pressure exit=|^[[:space:]]+pressure.*_test.go:[0-9]+: (mixed capMiB|hash allocated|victim=|disk reserve|worker peak)' "$output"
    if [[ $profile == *-swap ]] && ! grep -Eq 'swapUsed=[1-9][0-9]* ' "$output"; then
        echo "Swap allowed but paging unverified for $profile" >&2
        return 1
    fi
}
run_case mixed '^TestIT_FS_PressureMixed$'
run_case disk '^TestIT_FS_PressureDisk$'
for profile in control editor-noswap daemon-noswap editor-swap daemon-swap; do
    run_case "$profile" '^TestIT_FS_PressureProcess$'
done
run_case workers '^TestIT_FS_Pressure(Workers|Admission|Hash)$'
echo "Offline pressure checks passed. Live qualification remains separate."
