# Resource pressure and live editing qualification

The [qualification rationale](release-readiness.md#what-the-qualification-establishes) explains why the window needs active mounted editing and independent service reads. A network-isolated run is a rehearsal.

Reviewed 2026-12-23 by the implementation author. Production writing remains on hold. The [local results](../updates/2026-12-23-resource-pressure.md) cover controlled faults. B017 needs a separate live run and reviewer disposition.

## Repeat the local tests

Use a private scratch checkout, a warmed Linux Docker test runner with cgroup v2, FUSE, the race detector and fixture-only settings. Keep the checkout and test artifacts free of credentials. The [pressure overlay](../../docker/compose/docker-compose.pressure.yml) disables networking and limits the runner to 768 MiB. Only the two swap cases allow another 256 MiB. Do not change host swap, force host memory exhaustion or fill a real cache volume.

Run `./scripts/test-resource-pressure.sh` from the repository root. It runs each group through the [60-second wrapper](../../scripts/timeout-test-wrapper.sh), stores private logs under test-artifacts and prints selected counters. For a single case use, for example,

```bash
ONEMOUNT_PRESSURE_CASE=disk ./scripts/timeout-test-wrapper.sh "^TestIT_FS_PressureDisk$" 60
ONEMOUNT_PRESSURE_CASE=daemon-swap ./scripts/timeout-test-wrapper.sh "^TestIT_FS_PressureProcess$" 60
```

Check the case names, exit status, cgroup events, actual swap use and child exit signals. The writer is a synthetic FUSE client. A deliberate SIGKILL tests recovery. Attribute a kernel kill only with independent process evidence. If actual pageout is unavailable, record missing coverage. Preserve failed observations. A rerun cannot erase a failed gate.

## Before the live run

1. Obtain reviewed dispositions for R004, B018–B024 in the [backlog](../backlog/README.md). Hold for unresolved release blockers. Record the supported account types and obtain explicit authorization for each disposable account, second editor, synthetic workspace and allowed operations. Earlier readback permission for two documents does not cover this exercise.
2. Freeze the release commit, binary digest, image version, editor versions, cache format, account classes, test fixtures and recovery build. Record the [mount settings](../3-implementation/offline-functionality.md#recovery-after-an-error), host class, swap ceiling, idle RSS, post-drain RSS range and sampling interval agreed for D001 before collecting evidence. Keep history and recovery enabled. Back up the entire stopped test cache.
3. Use a persistent isolated fixture per account. Authenticated Compose runs require `-f docker/compose/docker-compose.auth.yml`. Keep logins outside the checkout. Do not use the offline overlay for live tests. Keep each integration probe within the 60-second wrapper while the fixture persists. Compare against an independently held expected copy, never against a second path through the mount.

## Seven consecutive days

Keep one timeline in UTC covering at least 168 consecutive hours on the same candidate. Record start, end, each probe, expected fault, observed disposition and recovery time. Record intentional restarts. Stop at the first discrepancy, missing observation window or unexplained hang. Preserve the affected cache and start a fresh continuous run after remediation. Do not join partial runs across builds.

| Scenario on each supported account type | Required observation |
|---|---|
| Save, close, reopen and copy in a mounted editor, including replacement via temporary file | Compare the acknowledged generation with the independent local copy and a fresh cloud download after publication. Check small documents and multi-chunk files. |
| Conditional update from a known remote revision, then a competing edit from another client before publication and before final chunk | Refuse stale replacement. Independently download the competing revision and export the pending generation. Verify both byte sequences. Block replacement where the version check cannot be enforced. |
| Interrupt a response after acceptance, interrupt a chunk, expire a checkpoint and restart | Verify the remote identity and content before any retry. Verify one correct publication or an explicit recoverable pending entry. |
| Expire authentication, throttle, go offline, restore access and reconnect | Confirm visible state, isolation of the other mount, delayed retry, persistence after restart and independent readback. |
| Repeat worker saturation, disk refusal, editor death and mount death on isolated fixtures | Preserve the previous acknowledgement, reject unsafe writes visibly and distinguish application exits from kernel evidence. |
| Stop and rehearse rollback on a duplicate cache | Follow the [rollback procedure](manual-crash-recovery-testing.md#rollback-and-reconciliation). Verify export, recovery and independent bytes. Never let an incompatible binary write the only cache. |

Keep a daily series for idle, peak and post-drain RSS, transfer credits, disk availability, queue and worker counts, longest lock wait, restart count, cgroup events and recovery outcomes. Keep private evidence under owner access. Share only synthetic case IDs, account classes, generation numbers, UTC times, counts and comparison results. Omit paths, document bytes, user IDs, raw HTTP data and credentials.

## Disposition

Record the build, reviewer, date, evidence location, decision and residual backlog IDs. Require zero lost acknowledged revisions, false confirmations, unexplained hangs or unbounded growth. Each fault must end with verified remote bytes or an explicit recoverable state. A skipped case, unresolved release concern or missing signature keeps the hold in place. Complete T006 only after the evidence, privacy and rollback review.
