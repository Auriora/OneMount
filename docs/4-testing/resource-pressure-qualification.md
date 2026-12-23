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

## Host calibration

Run `./scripts/profile-qualification-host.sh` from the private [editor checkout](qualification-runner.md#offline-rehearsal) with the warmed normal build, `GOFLAGS=-tags=webkit41`, cgroup v2, FUSE, network isolation and fixture-only Docker configuration. This invokes the 60-second wrapper separately for each format and swap setting. A missing editor, skipped check, absent swap coverage or incomplete drain series invalidates the profile. Retain private logs under test-artifacts. The original eight offline profiles retain their 768 MiB ceiling.

**Spec 002 D001 proposal for the calibrated desktop class.** The [measurements](../updates/2026-12-23-host-calibration.md) cover Linux Mint 22.3 x86-64 on this host. Use a 1536 MiB desktop test cgroup with either zero swap or a 256 MiB swap ceiling. Docker's combined limits are 1536 and 1792 MiB respectively. Keep the 64 MiB per-mount and 128 MiB per-process transfer budgets. The ceilings below apply to one candidate process. Do not compare the whole desktop cgroup to a daemon RSS limit.

| Observation | Qualification limit | Manifest setting |
|---|---|---|
| Before the first daily edit and final readback | Above zero and at most 80 MiB RSS | idle_rss_kib = 81920 |
| After a verified daily drain | Above zero and at most 96 MiB RSS | drain_rss_kib = 98304 |
| Increase over the first daily drain | At most 16 MiB, also subject to the 96 MiB ceiling | growth_kib = 16384 |
| Process sampling including idle periods | Every second, with a separate minute heartbeat | sample_seconds = 1 |

The measured idle maximum was 51.6 MiB and the post-drain maximum including the repeat was 54.1 MiB rounded upward. An 80 MiB idle ceiling leaves roughly 50% headroom. The drain ceiling allows an additional 16 MiB, while the independent growth check stops accumulating drift from a lower starting point. These engineering margins need confirmation on the candidate. During calibration use 100 ms samples for short bursts. During the week use one-second samples plus event timing and cgroup counters. Review swap usage alongside RSS because eviction can lower RSS while delaying saves.

Keep the measurements provisional until candidate testing. Before T005.3 freeze, repeat the workload locally with the proposed candidate CLI and a representative synthetic cache. Record the binary digest, idle and post-drain series, swap usage and latency. Obtain approval for D001 against that evidence. Record the exact host and limits in the candidate manifest. Recheck them against the frozen CLI, actual cache and approved service setup before starting the week. A breach blocks qualification. Investigate it and review new evidence before changing any ceiling. Recalibrate other host classes separately.

## What is ready

The [runner and operating procedures](qualification-runner.md) passed [offline rehearsal](../updates/2026-12-23-qualification-rehearsal.md). A live trial still requires reviewed site bindings, approved fixtures, host limits and a supervised smoke test. Repeating the following standalone checks would reset the state we need to observe.

| Existing check | Limit |
|---|---|
| [System mount tests](../../tests/system/mount_system_test.go) | Each probe creates a temporary cache, mounts in the test process and unmounts on cleanup. |
| [OnlyOffice tests](../../internal/fs/onlyoffice_test.go) | The desktop tests use a simulated service. OfficeCloud directly uploads exported fixtures, bypassing the mounted save path. |
| [Timeout wrapper](../../scripts/timeout-test-wrapper.sh) | Starts a disposable test container, allows 50 seconds of test time within a 60-second run and replaces the previous debug log. |
| [Pressure matrix](../../scripts/test-resource-pressure.sh) | Isolated short faults with networking disabled. No continuous desktop or live service evidence. |

Seven days came from the original B017 plan in commit `0cd8852`. No incident evidence establishes a seven-day failure threshold. The week samples repeated active and idle periods, post-drain memory, cache retention, renewal and delayed publication. Exercise failures deliberately. A clean week provides evidence for this workload and build only. Changing the duration requires an explicit B017 decision before starting.

## Proposed execution and ownership

The following cadence is a proposal to validate during rehearsal and freeze in the run manifest. It grants no account access.

1. **Operator** prepares a dedicated always-on Linux test host matching the intended desktop, filesystem, editor and memory configuration. Prevent unattended suspension and updates there. Keep the candidate binary, FUSE mount, isolated user session, cache and login alive across probes. Use a disposable account per supported class. Never point a probe at a production mount. Verify the mount identity and backing filesystem before every write so an unmount cannot redirect a save into the underlying directory.
2. **Runner** schedules bounded Docker probes locally, independent of chat and CI job lifetimes. Configure the site adapter to the persistent desktop session with a verified mount and a private control channel. The editor must run where the candidate mount is visible. Prove a round trip through FUSE during rehearsal. Keep the 60-second wrapper for each integration probe. Separate initiation from bounded status and readback probes for slow operations. No probe owns the daemon lifetime. Archive each result before the next wrapper invocation.
3. **Independent reader** uses a separate approved client with no access to the mount or its cache. Verify the account, drive, parent, item identity and version. For replacement, resolve the new item at the expected parent and name. Download fresh bytes after publication. The reader must never repair a missing upload. Keep one credential writer per login and use the authenticated Compose override for authenticated tests.
4. **Observer** runs outside the mount and editor failure domains. Record UTC and elapsed time, sample resources at the D001 interval and emit a heartbeat every minute including idle time. Alert the named operator on a failed check or two missed heartbeats. Treat a missing required observation as a gap even if the alarm arrives later. Retain private, append-only per-run evidence outside the tested cache and volume. The operator checks coverage daily. A named reviewer signs the final disposition.

## Prove the runner before starting

- **T005.6 and T005.7** passed offline. Repeat the rehearsal after runner changes. Compress a full schedule into a short rehearsal. Deliberately submit stale bytes, drop a heartbeat, unmount the test filesystem, interrupt the scheduler and simulate a skipped probe. Each must block a pass and preserve evidence. Verify isolation between the test lanes. Rehearsal time earns no live credit.
- **T005.2** established the isolated baseline. **T005.9** repeats it on the proposed CLI. **T005.10** requires explicit approval of the measured limits.
- **T005.3** requires Spec 003 T008 clearance and approved limits before freezing the candidate and authorization below. Provision and review all [site bindings](qualification-runner.md#site-bindings). Define numeric publication, queue-drain, recovery and hang deadlines, RSS range, growth tolerance, sample interval, expected active and idle periods, alert recipient and coverage counts before the run. Unset limits block entry.
- **T005.8** run a supervised live smoke test for every approved class. Perform one DOCX and one XLSX edit, reopen, copy, download independently and compare. Verify delayed publication and drain after reconnect on the fault fixture. Confirm alert delivery and review the evidence before starting the clock. This smoke test needs its own authorized scope. Do not count it toward the week.

## Before the live run

1. Obtain reviewed dispositions for R004, B018–B024 in the [backlog](../backlog/README.md). Hold for unresolved release blockers. Record the supported account types and obtain explicit authorization for each disposable account, second editor, synthetic workspace and allowed operations. Earlier readback permission for two documents does not cover this exercise.
2. Freeze the release commit, binary digest, image version, editor versions, cache format, account classes, test fixtures and recovery build. Record the [mount settings](../3-implementation/offline-functionality.md#recovery-after-an-error), host class, swap ceiling, idle RSS, post-drain RSS range and sampling interval agreed for D001 before collecting evidence. Keep mandatory recovery enabled. Record the optional history setting and include a default history-off recovery check in the fault lane alongside the history-enabled trial. Back up the entire stopped test cache.
3. Use persistent isolated fixtures per account and lane. Authenticated Compose runs require `-f docker/compose/docker-compose.auth.yml`. Keep logins outside the checkout. Do not use the offline overlay for live tests. Keep each integration probe within the 60-second wrapper while the fixture persists. Compare against an independently held expected copy, never against a second path through the mount.

## Seven consecutive days

Run two isolated lanes on the same frozen build. Keep the **continuity mount** and its cache alive for 168 consecutive hours. Use a separate **fault mount** with its own disposable workspace, process, cache and resource limits to exercise destructive cases during the same window. Verify each supported account class in both lanes. Keep fault injection away from the continuity mount and observer. Use separate hosts or VMs when testing reboots. Obtain approval for all participating identities, workloads and operations. A single authorized login for two files is insufficient.

### Proposed daily workload

Use seven consecutive 24-hour periods from the recorded start. For each continuity mount schedule one DOCX and one XLSX edit in each of the first eight hourly slots, followed by 16 hours without scheduled edits. This gives 56 active slots and 112 editor saves per account class, plus fault cases. Keep observing during idle time. Compare the next active period with the previous drain and idle baseline. At the end check the last published versions independently again. Record actual authentication renewal events. A calendar day alone proves no renewal.

For each save, allocate a unique synthetic generation and expected marker outside the mount. Edit through OnlyOffice, observe save acknowledgement, close, reopen and copy out. Verify the marker and preserved prior edits in both copies. Keep the original acknowledged byte stream independently before another write can replace it. Use a validated capture point at the editor write boundary or a byte-exact external fixture for deterministic writes. Office archives may differ between independent editor saves. A second rendering cannot supply an expected byte hash. During rehearsal demonstrate that a silent reversion fails even when reopen and cloud agree on the same stale bytes. Compare the captured generation, copy and fresh remote download byte for byte. Never overwrite the next generation until the current outcome is recorded.

| Period | Fault lane focus, repeated for each supported class |
|---|---|
| 1 | Baseline, temporary-file replacement, cold and warm directory details, multi-chunk upload |
| 2 | Offline saves, reconnect, renewal and mount isolation |
| 3 | Constrained memory with and without swap, transfer saturation and drain |
| 4 | Competing client changes before replacement and before final chunk |
| 5 | Interrupted responses, expired checkpoint, chunk retry and throttling |
| 6 | Disk refusal, editor exit and daemon exit with recovery |
| 7 | Repeat the highest-pressure cases, reconcile every generation and review trends |

Use controlled faults only within the isolated test environment. Never deliberately overload a service. Label simulated responses and live service evidence separately. If a required live case cannot be observed, record it as unverified. After the window, rehearse rollback on a duplicate stopped cache under T005.5.

### Evidence and stop rules

For each scheduled operation retain run ID, build digest, lane, account class, case, generation, expected marker, acknowledgement, comparison results, observed status, timestamps and recovery disposition. Store hashes and raw evidence privately. Match the schedule against the event log. Reject missing, duplicate or skipped cases. Require daily drain samples within the frozen range and compare like-for-like idle and post-drain measurements against the agreed growth tolerance. Report actual swap and process exits separately. An enabled swap setting does not prove pageout.

Stop new writes on a mismatch, false confirmation, missed deadline, unsafe fallback, unexplained exit, lost observation, continuity restart or changed build. Preserve the affected cache and evidence, alert the operator and start a fresh window after remediation. Do not join fragments. An intentional fault-lane outage is expected only if observed throughout, recovered within the agreed deadline and reconciled. A visible pending save during an injected outage must remain exportable. Verify its final publication after recovery or retain a documented conflict with both versions. Routine online saves require independent remote confirmation.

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
