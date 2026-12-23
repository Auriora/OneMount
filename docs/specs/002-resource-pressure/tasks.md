---
title: Resource pressure and production qualification tasks
doc_type: spec
artifact_type: tasks
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Tasks

Read [requirements](requirements.md) and [design](design.md) together. T001–T004 have [local evidence](verification.md). T005.1, T005.2, T005.6 and T005.7 cover the protocol, isolated calibration, runner and offline rehearsal. T005.3–T005.5, T005.8–T005.10 and T006 are open. Use the dependency graph below to identify work that can proceed in parallel. No live window has started.

The isolated host profile passed. T005.9 measures the candidate locally before the D001 approval decision in T005.10. That work can proceed while [Spec 003](../003-release-readiness/tasks.md) is open. T005.3 requires reviewed R004 findings and the verified scope of Specs 000 and 001.

## Task Dependency Graph

T001 → T002 → T003 → T004 → T005.1 → T005.2 → T005.9 → T005.10 → T005.3 → T005.8 → T005.4 → T005.5 → T006

T005.1 → T005.6 → T005.7 → T005.3. Spec 003 T008 also gates T005.3. The earlier authorization for two synthetic files does not cover live qualification.

## Implementation and verification

Freeze the resource budget and workload before measuring. Constrain the test containers only. Collect the Docker exit state and pressure events alongside application logs.

- [x] T001 Limit aggregate transfer memory across queued and running work, including large files
  - Depends on: none
  - Requirement: Requirement 1, AC1
  - Property: CP-001
  - Files: `internal/config/pressure.go`, `internal/fs/pressure.go`, `internal/fs/pressure_test.go`, `internal/graph/stream.go`, `internal/fs/upload_manager.go`, `internal/fs/download_manager.go`, `internal/fs/upload_session.go`
  - Approach: Apply weighted admission before reading bytes, stream oversized items and apply bounded backpressure to prefetch.
  - Acceptance: Queue mixed files below, at and above 100 MiB plus a multi-GiB stream. Accounted buffers stay within the configured aggregate budget. Cancellation returns all credits and queued data does not grow in proportion to file sizes.
  - Evidence: TestIT_FS_PressureHash baseline allocated 615283296 bytes and passed the 8 MiB threshold after streaming. TestIT_FS_PressureMixed transferred 99/100/101 MiB and 2 GiB + 1 byte with peaks of 12 MiB plus 64 KiB and 48 MiB under 32/64 MiB limits. TestIT_FS_PressureAdmission verified cross-mount saturation and cancellation.

- [x] T002 Reserve disk space and protect outstanding edits during cache cleanup
  - Depends on: T001
  - Requirement: Requirement 2, AC1
  - Property: CP-002
  - Files: `internal/fs/cache.go`, `internal/fs/save_journal.go`, `internal/fs/pressure_disk_test.go`, `internal/fs/file_operations.go`
  - Approach: Serialize reservations and report capacity warnings. Inject real short writes and sync failures on a constrained test volume.
  - Acceptance: Cross the reserved free-space threshold with concurrent saves. New work that would breach the reserve fails visibly with ENOSPC. Previous and pending contents survive eviction, restart and a later retry.
  - Evidence: `./scripts/test-resource-pressure.sh` exit 0. TestIT_FS_PressureDisk observed ENOSPC for the second 7 MiB claim and a 6 MiB write plus staging request. The kernel accepted 16,748,544 of 17,825,792 bytes on a separate short write. Export, sync failure and retry matched the expected generations. [Measurements](../../updates/2026-12-23-resource-pressure.md#verification).

- [x] T003 Distinguish editor termination from mount failure under memory and swap pressure
  - Depends on: T002
  - Requirement: Requirement 3, AC1
  - Property: CP-003
  - Files: `internal/fs/pressure_process_test.go`, `docker/compose/docker-compose.pressure.yml`, `scripts/test-resource-pressure.sh`
  - Approach: Use separate container limits and capture sanitized OOM events, exit reason, restart count and edit markers.
  - Acceptance: Constrain memory with swap enabled and disabled, then terminate editor and daemon independently. Evidence identifies the affected process or records an unknown cause. Every acknowledged revision survives. An interrupted unacknowledged edit leaves the previous commit readable.
  - Evidence: `./scripts/test-resource-pressure.sh` exit 0. TestIT_FS_PressureProcess recovered the exact acknowledged bytes after a control and four isolated SIGKILL cases. Both swap cases recorded 64 MiB paged out under a 768 MiB memory limit. Zero kernel OOM kills. [Measurements](../../updates/2026-12-23-resource-pressure.md#verification).

- [x] T004 Bound worker lifetime, cancellation and lock waits under load
  - Depends on: T003
  - Requirement: Requirement 4, AC1
  - Property: CP-004
  - Files: `internal/fs/pressure_workers_test.go`, `internal/fs/mutation_queue.go`, `internal/fs/download_manager.go`, `internal/fs/upload_manager.go`
  - Approach: Replace detached retries with bounded admission and ensure cancellation releases locks, credits and worker ownership.
  - Acceptance: Saturate workers while cancelling operations and shutting down. Workers remain within configured bounds and drain by the configured timeout or report a visible stall. No dirty record is abandoned.
  - Evidence: `./scripts/test-resource-pressure.sh` exit 0. TestIT_FS_PressureWorkers saturated two workers and 128 jobs, rejected overflow, cancelled blocked transfers and a queued waiter, drained within 38 ms and reopened the pending revision. [Measurements](../../updates/2026-12-23-resource-pressure.md#verification).

### T005 Qualify production editing with fault injection, real cloud readback and a seven-day soak

- [x] T005.1 Document the live qualification protocol
  - Depends on: T004
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `docs/4-testing/resource-pressure-qualification.md`
  - Acceptance: Define account isolation, fault scenarios, independent readback, stop rules, resource sampling and rollback.
  - Evidence: [Qualification protocol](../../4-testing/resource-pressure-qualification.md) inspected. The procedure is documented. Execution remains open.

- [x] T005.2 Profile the isolated desktop with and without swap
  - Depends on: T005.1
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `internal/fs/pressure_host_test.go`, `internal/fs/qualification_test.go`, `scripts/profile-qualification-host.sh`, `scripts/timeout-test-wrapper.sh`, `docker/compose/docker-compose.pressure.yml`, `scripts/qualification/runner.py`, `scripts/qualification/test_runner.py`, `docs/4-testing/resource-pressure-qualification.md`
  - Acceptance: Profile representative editing, directory details, transfer saturation and drain cycles with swap enabled and disabled in isolated workloads.
  - Evidence: ./scripts/profile-qualification-host.sh passed four isolated mounted editor profiles and twelve transfer drains. A separate XLSX repeat passed. See [measurements](../../updates/2026-12-23-host-calibration.md).

- [ ] T005.9 Measure the proposed candidate CLI locally
  - Depends on: T005.2
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `docs/4-testing/resource-pressure-qualification.md`, `docs/specs/002-resource-pressure/design.md`, `docs/specs/002-resource-pressure/verification.md`
  - Acceptance: Repeat the isolated workload with the proposed CLI and a representative synthetic cache under both swap settings. Compare idle and post-drain RSS, growth, swap use and latency with the baseline.
  - Evidence: Pending. Record the binary digest, host class, cache configuration, sample series and comparison.

- [ ] T005.10 Approve host limits and sampling for D001
  - Depends on: T005.9
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `docs/4-testing/resource-pressure-qualification.md`, `docs/specs/002-resource-pressure/design.md`, `docs/specs/002-resource-pressure/verification.md`
  - Acceptance: Review candidate measurements and record explicit approval of the host class, idle and post-drain RSS limits, growth allowance, swap ceilings and sampling interval before freeze.
  - Evidence: Pending. Link the reviewed candidate results and record the approver, decision and limits in the design.

- [x] T005.6 Build a persistent qualification runner and independent observer
  - Depends on: T005.1
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `scripts/qualification/runner.py`, `internal/fs/qualification_test.go`, `scripts/onlyoffice-save-probe.sh`, `docs/4-testing/qualification-runner.md`
  - Acceptance: Keep the candidate mount outside disposable probes. Verify mount and account identity before writes. Schedule real editor actions, capture expected generations independently, verify cloud bytes without the mount and record heartbeat, deadlines, resources and alerts.
  - Evidence: TestIT_FS_QualificationEditor passed both OnlyOffice formats through FUSE with journal capture, reopen, copy and independent simulated service downloads. Docker observer checks verified operator stop, export, alerts and rejection paths. Live site bindings remain under T005.3 and T005.8.

- [x] T005.7 Rehearse the full schedule offline and prove failure detection
  - Depends on: T005.6
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `scripts/qualification`, `internal/fs/qualification_test.go`, `docs/4-testing/resource-pressure-qualification.md`
  - Acceptance: Compress the schedule in isolated fixtures. Detect a stale save even when local and remote agree, missed heartbeat, unmount, scheduler interruption and skipped probe. Prove a fault restart leaves the continuity mount intact.
  - Evidence: TestIT_FS_QualificationLanes passed 112 mounted synthetic saves with a separate fault daemon restart and a real unmount rejection. Docker unittest discovery passed 11 checks including stale bytes on both paths, skipped work, scheduler exit and missed heartbeat. See [case ledger](../../updates/2026-12-23-qualification-rehearsal.md#verification).

- [ ] T005.3 Authorize fixtures and freeze the candidate
  - Depends on: T005.10, T005.7
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `docs/4-testing/resource-pressure-qualification.md`
  - Acceptance: Require Spec 003 T008 clearance, approved disposable account classes, second client, synthetic workspace, allowed operations and duration. Provision and review the [site bindings](../../4-testing/qualification-runner.md#site-bindings). Freeze both lanes, approved cadence, alert contacts, numeric deadlines, growth tolerance, commit, binary digest, image, editor versions, cache format, mount settings, D001 limits, stopped cache backup and recovery build.
  - Evidence: Pending. Record the approved matrix and manifest without credentials.

- [ ] T005.8 Prove the frozen candidate with a supervised live smoke test
  - Depends on: T005.3
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `scripts/qualification`, `internal/fs/qualification_test.go`, `docs/4-testing/resource-pressure-qualification.md`
  - Acceptance: With explicit authorization verify a mounted OnlyOffice edit of each format, independent remote bytes, delayed publication and reconnect per supported class. Confirm alerts and identity isolation.
  - Evidence: Pending. Record reviewed comparisons and alert delivery before starting the clock.

- [ ] T005.4 Run the continuous mounted editor and cloud matrix
  - Depends on: T005.8
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `docs/4-testing/resource-pressure-qualification.md`
  - Acceptance: Keep the continuity mount running with recovery and history enabled for at least 168 consecutive hours. Use a separate fault mount on the same build. Reconcile every scheduled slot and heartbeat. Exercise the mounted editing and fault scenarios in the [runbook](../../4-testing/resource-pressure-qualification.md#seven-consecutive-days) per account type including offline and idle cycles, renewal, throttling, process exits, disk refusal, conditional and multi-chunk publication, competing edits and ambiguous responses. Independently download published bytes and verify both conflict generations. Block unsafe replacement. Require zero lost acknowledgements, false confirmations, unexplained hangs or unbounded growth. Each fault must yield verified bytes or visible recovery. Stop on failure or a gap and restart the full window after remediation.
  - Evidence: Pending. Capture UTC events, daily resource trends and independent comparisons.

- [ ] T005.5 Verify rollback and reconcile recovered revisions
  - Depends on: T005.4
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `docs/4-testing/resource-pressure-qualification.md`
  - Acceptance: Use a duplicate stopped cache to test legacy migration, incompatible rollback and recovery without risking the original. Verify offline startup, forced unmount, reboot, export and independent readback.
  - Evidence: Pending. Attach recovery results for every generation and route failures before sign-off.

## Review and promotion

- [ ] T006 Review evidence and promote verified behavior
  - Depends on: T005.5
  - Requirement: Requirement 1, Requirement 2, Requirement 3, Requirement 4, Requirement 5
  - Files: `docs/1-requirements/srs/3-specific-requirements.md`, `docs/2-architecture/software-design-specification.md`, `docs/3-implementation/offline-functionality.md`, `docs/4-testing/manual-crash-recovery-testing.md`
  - Acceptance: Reviewers sign a dated disposition covering the build, fault evidence, privacy, rollback and residual risks. Missing signatures or failed gates keep the release on hold. Update the backlog and roadmap with verified outcomes and explicitly route residuals.
  - Evidence: Pending. Reviewed coverage matrix, documentation diff and recovery exercise.
