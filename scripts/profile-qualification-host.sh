#!/usr/bin/env bash
# Run only in the isolated editor checkout described in qualification-runner.md.
set -euo pipefail
umask 077
export TEST_PACKAGE=./internal/fs
mkdir -p test-artifacts
report=$(mktemp -d test-artifacts/host-profile-XXXXXXXX)
echo "Private calibration logs in $report"
for profile in host-noswap host-swap; do
    for ext in docx xlsx; do
        output="$report/$profile-$ext.log"
        echo "$profile $ext"
        if ! ONEMOUNT_PRESSURE_CASE="$profile" ./scripts/timeout-test-wrapper.sh \
            "^TestIT_FS_QualificationEditor$/^$ext$" 60 >"$output" 2>&1; then
            echo "Profile failed. Inspect $output" >&2
            exit 1
        fi
        if ! grep -q '^pressure exit=0 oom=false restarts=0 ' "$output" ||
            ! grep -q "^    --- PASS: TestIT_FS_QualificationEditor/$ext " "$output" ||
            grep -Eq '^--- SKIP:|WARNING: DATA RACE' "$output" ||
            [[ $(grep -c 'pressure_host_test.go:.*host phase=drain' "$output") != 3 ]]; then
            echo "Incomplete profile. Inspect $output" >&2
            exit 1
        fi
        grep -E '^pressure exit=|^ +pressure_host_test.go:.*host ' "$output"
    done
done
