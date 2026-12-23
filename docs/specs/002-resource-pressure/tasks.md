---
title: Resource pressure and production qualification tasks
doc_type: spec
artifact_type: tasks
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Tasks

Read [requirements](requirements.md) and [design](design.md) together. T001–T004 have [local evidence](verification.md). T005 and T006 remain open under the production hold.

Profiling may start independently. T005 requires Specs 000 and 001 and reviewed R004 findings.

## Task Dependency Graph

T001 → T002 → T003 → T004 → T005 → T006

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

- [~] T005 Qualify production editing with fault injection, real cloud readback and a seven-day soak
  - Depends on: T004
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `docs/4-testing/resource-pressure-qualification.md`
  - Approach: Repeat editor saves, auth expiry, concurrent edits, throttling, abrupt exits and restarts. Stop qualification on first mismatch and preserve evidence.
  - Acceptance: Exercise the release candidate for seven consecutive days with local save and recovery features enabled. Zero lost acknowledged revisions, false confirmations, unexplained hangs or unbounded memory growth. Every injected fault ends in verified remote bytes or an explicit recoverable state. For each supported account type, exercise live conditional replacement, concurrent edits, ambiguous responses and multi-chunk uploads through a mounted editor. Download independently and verify both versions on conflict. Block replacement where version checks are unsupported.
  - Evidence: [Qualification protocol](../../4-testing/resource-pressure-qualification.md) prepared. D001 host limits remain provisional. Live execution blocked on reviewed R004 findings, approved disposable account coverage and fixtures, a frozen release build and RSS range. No seven-day run, rollback exercise or signed disposition yet.

## Review and promotion

- [ ] T006 Review evidence and promote verified behavior
  - Depends on: T005
  - Requirement: Requirement 1, Requirement 2, Requirement 3, Requirement 4, Requirement 5
  - Files: `docs/1-requirements/srs/3-specific-requirements.md`, `docs/2-architecture/software-design-specification.md`, `docs/3-implementation/offline-functionality.md`, `docs/4-testing/manual-crash-recovery-testing.md`
  - Acceptance: Reviewers check fault evidence, privacy and rollback. Update the backlog and roadmap with verified outcomes and explicitly route residuals.
  - Evidence: Pending. Reviewed coverage matrix, documentation diff and recovery exercise.
