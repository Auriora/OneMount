#!/bin/bash

# Simple timeout wrapper for hanging tests
# Usage: ./scripts/timeout-test-wrapper.sh <test-pattern> <timeout-seconds>

set -eo pipefail

TEST_PATTERN="${1:-TestIT_FS_ETag_01_CacheValidationWithIfNoneMatch_Fixed}"
TIMEOUT_SECONDS="${2:-60}"
DEBUG_DIR="test-artifacts/debug"
LOG_FILE="$DEBUG_DIR/timeout-test.log"

echo "⏰ Timeout Test Wrapper"
echo "======================"
echo "Test pattern: $TEST_PATTERN"
echo "Timeout: ${TIMEOUT_SECONDS}s"
echo "Log file: $LOG_FILE"
echo ""

# Setup debug directory
mkdir -p "$DEBUG_DIR"
rm -f "$LOG_FILE"

# Restrict cleanup to the container started by this invocation.
container="onemount-wrapper-$$"
cleanup() {
    if [[ -n ${ONEMOUNT_PRESSURE_CASE:-} ]]; then
        docker inspect --format 'pressure exit={{.State.ExitCode}} oom={{.State.OOMKilled}} restarts={{.RestartCount}} memory={{.HostConfig.Memory}} memorySwap={{.HostConfig.MemorySwap}}' "$container" 2>/dev/null | tee -a "$LOG_FILE" || true
    fi
    docker rm -f "$container" >/dev/null 2>&1 || true
}
trap cleanup EXIT
trap 'exit 130' INT TERM

package=${TEST_PACKAGE:-./internal/fs}
case "$package" in
    ./internal/fs|./internal/graph|./internal/quickxorhash|./tests/system) ;;
    *) echo "Unsupported test package: $package" >&2; exit 2 ;;
esac
compose=(-f docker/compose/docker-compose.test.yml)
if [[ -f docker/compose/docker-compose.auth.yml ]]; then
    compose+=(-f docker/compose/docker-compose.auth.yml)
fi

system_env=()
if [[ $package == ./tests/system && ( ${ONEMOUNT_INTERACTIVE_AUTH:-} == 1 || ${ONEMOUNT_LIVE_AUTH:-} == 1 || ${ONEMOUNT_LIVE_MOUNT:-} == 1 ) ]]; then
    if [[ ! -f docker/compose/docker-compose.auth.yml || -z ${ONEMOUNT_TEST_ACCOUNT:-} ]]; then
        echo "Live system tests require the auth override and a dedicated ONEMOUNT_TEST_ACCOUNT" >&2
        exit 2
    fi
    system_env=(-e ONEMOUNT_TEST_ACCOUNT -e ONEMOUNT_INTERACTIVE_AUTH -e ONEMOUNT_LIVE_AUTH -e ONEMOUNT_LIVE_MOUNT -e ONEMOUNT_ALLOW_ROTATION)
fi
remove=(--rm)
if [[ -n ${ONEMOUNT_PRESSURE_CASE:-} ]]; then
    export ONEMOUNT_TEST_MEMORY=768m
    case "$ONEMOUNT_PRESSURE_CASE" in
        host-swap|host-noswap)
            # Includes the private desktop and editor processes.
            export ONEMOUNT_TEST_MEMORY=1536m
            export ONEMOUNT_TEST_MEMORY_SWAP=1536m
            if [[ $ONEMOUNT_PRESSURE_CASE == host-swap ]]; then
                export ONEMOUNT_TEST_MEMORY_SWAP=1792m
            fi
            ;;
        editor-swap|daemon-swap) export ONEMOUNT_TEST_MEMORY_SWAP=1g ;;
        control|editor-noswap|daemon-noswap|disk|workers|mixed) export ONEMOUNT_TEST_MEMORY_SWAP=768m ;;
        *) echo "Unsupported pressure case" >&2; exit 2 ;;
    esac
    compose+=(-f docker/compose/docker-compose.pressure.yml)
    remove=()
fi
docker compose "${compose[@]}" run "${remove[@]}" "${system_env[@]}" --name "$container" test-runner \
    bash -c 'exec go test -count=1 -v -run "$1" "$2" -timeout "$3"' \
    wrapper "$TEST_PATTERN" "$package" "$((TIMEOUT_SECONDS - 10))s" 2>&1 | tee "$LOG_FILE" &

# Get the background job PID
TEST_JOB_PID=$!

echo "🎯 Test job started (PID: $TEST_JOB_PID)"
echo "⏰ Will timeout after ${TIMEOUT_SECONDS}s"
echo ""

# Monitor the test with heartbeat
start_time=$(date +%s)
last_heartbeat=0
last_lines=0

while kill -0 $TEST_JOB_PID 2>/dev/null; do
    current_time=$(date +%s)
    elapsed=$((current_time - start_time))
    
    # Check if we've exceeded our timeout
    if [[ $elapsed -ge $TIMEOUT_SECONDS ]]; then
        echo "⏰ TIMEOUT: Killing test after ${TIMEOUT_SECONDS}s"
        kill $TEST_JOB_PID 2>/dev/null || true
        sleep 2
        kill -9 $TEST_JOB_PID 2>/dev/null || true
        break
    fi
    
    # Show heartbeat every 10 seconds
    if [[ $((elapsed - last_heartbeat)) -ge 10 ]]; then
        remaining=$((TIMEOUT_SECONDS - elapsed))
        echo "⏱️  HEARTBEAT: Test running for ${elapsed}s (timeout in ${remaining}s)"
        last_heartbeat=$elapsed
        
        # Show recent output
        if [[ -f "$LOG_FILE" ]]; then
            lines=$(wc -l < "$LOG_FILE" 2>/dev/null || echo "0")
            echo "   Log file has $lines lines"
            
            # Show last few lines if there's new content
            if [[ $lines -gt $last_lines ]]; then
                echo "   Recent output:"
                tail -2 "$LOG_FILE" 2>/dev/null | sed 's/^/   | /' || echo "   (no recent output)"
                last_lines=$lines
            else
                # Check if test has actually failed/panicked
                if grep -q "panic:\|FAIL\|exit status" "$LOG_FILE" 2>/dev/null; then
                    echo "   ⚠️  Test appears to have failed - checking if process is still alive..."
                    # Give it a moment to clean up
                    sleep 3
                    if ! kill -0 $TEST_JOB_PID 2>/dev/null; then
                        echo "   ✅ Process has terminated"
                        break
                    fi
                fi
            fi
        fi
        echo ""
    fi
    
    sleep 2
done

# Wait for the job to complete and get exit code
exit_code=0
wait "$TEST_JOB_PID" 2>/dev/null || exit_code=$?
if [[ "$exit_code" == 0 ]] && ! grep -q '^=== RUN ' "$LOG_FILE"; then
    echo "No matching tests ran" >&2
    exit_code=1
fi

current_time=$(date +%s)
total_elapsed=$((current_time - start_time))

echo ""
echo "📋 FINAL RESULTS:"
echo "Total time: ${total_elapsed}s"
echo "Exit code: $exit_code"

if [[ $exit_code -eq 0 ]]; then
    echo "✅ Test completed successfully"
elif [[ $total_elapsed -ge $TIMEOUT_SECONDS ]]; then
    echo "❌ Test timed out after ${TIMEOUT_SECONDS}s"
    echo ""
    echo "🔍 This confirms the test is hanging - it exceeded the timeout"
    echo "📄 Last 10 lines of output:"
    tail -10 "$LOG_FILE" 2>/dev/null || echo "(no log file)"
elif [[ $exit_code -eq 130 ]]; then
    echo "⚠️  Test was interrupted (Ctrl+C)"
else
    echo "❌ Test failed with exit code: $exit_code"
    echo ""
    echo "📄 Last 10 lines of output:"
    tail -10 "$LOG_FILE" 2>/dev/null || echo "(no log file)"
fi

echo ""
echo "📁 Full log available at: $LOG_FILE"

exit $exit_code
