# Operating the qualification runner

[Spec 002](../specs/002-resource-pressure/tasks.md) uses one [Linux supervisor](../../scripts/qualification/runner.py) per approved account class. Run it in the isolated operator environment with Python 3.11 or later. The supervisor owns the schedule and private event ledger. The candidate, desktop, fault service and independent reader must outlive individual probes. The runner never mounts a drive or signs in.

## Offline rehearsal

Inside a private, network-disabled Docker builder at the repository root, use a fresh destination outside the checkout. The first command uses temporary files, a simulated service and accelerated time. The unit checks exercise stop, alert and failure handling.

```bash
python3 scripts/qualification/runner.py rehearse /tmp/om-rehearsal
python3 scripts/qualification/runner.py export /tmp/om-rehearsal
python3 -m unittest discover -s scripts/qualification -v
```

For real mounted checks use the [Docker fixture setup](release-readiness.md#test-selection) with Python available, a private bus and FUSE. Run each selection separately from the checkout root. The [desktop setup](../updates/2026-12-23-onlyoffice-save.md) needs the editor installation, Xvfb, xdotool, xclip, metacity and the driver paths in the test container. Verify an explicit PASS for each requested case. A skipped editor test supplies no evidence.

```bash
TEST_PACKAGE=./internal/fs ./scripts/timeout-test-wrapper.sh '^TestIT_FS_QualificationLanes$' 60
TEST_PACKAGE=./internal/fs ./scripts/timeout-test-wrapper.sh '^TestIT_FS_QualificationEditor$/^docx$' 60
TEST_PACKAGE=./internal/fs ./scripts/timeout-test-wrapper.sh '^TestIT_FS_QualificationEditor$/^xlsx$' 60
```

The [mounted fixture](../../internal/fs/qualification_test.go) uses two separate daemon processes for the continuity and restart check. It schedules 112 small deterministic writes through FUSE. Its service mirror and fault receipts are synthetic. Each editor selection separately drives one real save, captures the committed snapshot before allowing publication and downloads through another client from the simulated service. The [case ledger](../updates/2026-12-23-qualification-rehearsal.md#verification) records the distinction.

## Attached runs

**Live entry is blocked.** Follow the [authorization and freeze procedure](resource-pressure-qualification.md#before-the-live-run). The attached mode needs reviewed site bindings. The offline helpers cannot supply them. Use a private, dedicated operator session, one approved mount namespace per run and a different private workspace and cache for disruptive faults. Keep the supervisor outside the candidate's resource limits. A persistent authenticated Docker deployment must include `-f docker/compose/docker-compose.auth.yml`. Keep all credentials outside the manifest, environment of the editor, checkout and evidence.

Create a private JSON manifest. The fields below are required. Freeze the exact file and the versions of its executables with the review record. Only synthetic labels belong in the exported fields.

| Field | Meaning |
|---|---|
| run, account_class, fault_id | Unique synthetic run label, approved class label and distinct fault lane label. Each uses 1–32 ASCII letters, numbers or hyphens. |
| mode | `smoke` for two edits, offline and reconnect fault receipts and drain. Use `window` in a fresh directory only after smoke review. No compressed clock is available in either attached mode. |
| mount, workspace | Canonical absolute FUSE mount root and one child name beginning with `om-test-`. Pre-provision synthetic `probe.docx`, `probe.xlsx` and `identity.txt`. Never use an existing document directory. |
| pid, build | Positive integer candidate PID visible in the supervisor namespace and the frozen lowercase SHA-256 of its executable. |
| identity_sha256 | SHA-256 of the unique synthetic account/drive/workspace challenge after trimming surrounding whitespace. Verify it independently during setup. |
| editor, editor_dir | Absolute path to the [driver](../../scripts/onlyoffice-save-probe.sh) and the OnlyOffice installation directory. The supplied driver runs inside Docker with a private X display. |
| adapter, alert | Absolute paths to trusted site executables described below. Neither is a shell command string. |
| sample_seconds, probe_seconds | Positive integer intervals up to 60 seconds. Allow enough time for a real desktop open, edit and reopen. |
| publication_seconds, operation_seconds | Positive integer publication and full operation deadlines. The latter must exceed publication and stay below one hour. Budget for editor and capture time as well. |
| idle_rss_kib, drain_rss_kib, growth_kib | Positive integers in KiB for the idle ceiling, post-drain ceiling and allowed increase over the first daily drain. Use the reviewed [host calibration](resource-pressure-qualification.md#host-calibration). |

### Site bindings

The runner invokes the adapter with positional arguments, no shell and closed standard input. Return zero only for an observed result. Standard output carries the specified bytes or JSON. Any unhandled error must exit nonzero. Use a private channel to independent services. The reader needs no mount or cache access. Keep the account binding and workspace fixed for the entire run.

| Adapter arguments | Required result |
|---|---|
| `identity` | Verify the actual authorized mount identity, drive and workspace. Return the independently held challenge. The runner also compares the mounted challenge, mount ID, process start time and binary digest at setup or before editing. |
| `capture EXT MARKER` | Return the acknowledged OOXML bytes for that exact marker from a separate write-boundary capture or immutable journal export. Preserve the capture before upload retirement. Never derive it by reopening the mounted file. The runner checks all expected markers, reopens and copies via a second process. |
| `read EXT` | Independently resolve the approved parent, name, item identity and version and download fresh bytes. Return empty bytes only while publication is pending. Never write to the service. |
| `fault CASE` | Dispatch the named case from the runner's CASES schedule to the separate fault workspace. Verify recovery and return JSON with `case`, `lane` matching fault_id, `result` equal to `verified` and `evidence` containing the 64-character lowercase SHA-256 of the retained case report. A skip or failed recovery must fail the probe. |
| `drain` | Return JSON integer counts `pending` and `workers_busy` after the agreed drain period. Both must be zero. Retain the full queue, transfer, disk, lock and cgroup measurements separately for review. |

The alert executable receives the synthetic run label and a fixed reason code. Test delivery at the approved destination during smoke review. Local failures always produce an alert event when the evidence volume remains writable. Monitor the observer's own liveness externally. A dead host cannot report its own outage.

### Operator controls

Use the approved service manager for the foreground supervisor so closing the operator terminal cannot end the run. Replace the illustrative paths and label below with the approved manifest and its exact run label. The label is a safeguard against selecting the wrong configuration. It grants no authorization.

```bash
python3 scripts/qualification/runner.py start /private/evidence/trial01 --manifest /private/trial01.json --approved-run trial01
python3 scripts/qualification/runner.py export /private/evidence/trial01
```

To interrupt a running trial from another terminal use `python3 scripts/qualification/runner.py stop /private/evidence/trial01`. This creates a STOP request. The observer stops the scheduler process group and records failure. It leaves the mount, cache and evidence available. Preserve the failed directory and use a new one after remediation.

The scheduler checks idle RSS before each daily first edit and at final readback. A drain must report zero pending work and zero busy workers before the RSS and growth checks. The observer writes UTC and elapsed time, sample counts, RSS, swap, heartbeat, slot, marker, acknowledgement and comparison hashes to private `events.jsonl`. Read the compact export before sharing it. A nonzero export means incomplete or rejected evidence. A complete export verifies schedule coverage only. Review the external reports, deadline history, account isolation, recovery, rollback and signatures separately. A rehearsal contributes zero hours to the live window.
