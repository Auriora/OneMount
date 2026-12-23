---
title: Resource pressure and production qualification tasks
doc_type: spec
artifact_type: tasks
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Tasks

Read [requirements](requirements.md) and [design](design.md) together. Tasks are pending. Capture a failing baseline before changing behavior and repeat on the candidate build.

Profiling may start independently. T005 requires Specs 000 and 001 and reviewed R004 findings.

## Task Dependency Graph

T001 → T002 → T003 → T004 → T005 → T006

## Implementation and verification

Freeze the resource budget and workload before measuring. Constrain the test containers only. Collect the Docker exit state and pressure events alongside application logs.

- [ ] T001 Limit aggregate transfer memory across queued and running work, including large files
  - Depends on: none
  - Requirement: Requirement 1, AC1
  - Property: CP-001
  - Files: `internal/config/`, `internal/fs/upload_manager.go`, `internal/fs/download_manager.go`, `internal/fs/upload_session.go`
  - Approach: Apply weighted admission before reading bytes, stream oversized items and apply bounded backpressure to prefetch.
  - Acceptance: Queue mixed files below, at and above 100 MiB plus a multi-GiB stream. Accounted buffers stay within the configured aggregate budget. Cancellation returns all credits and queued data does not grow in proportion to file sizes.
  - Evidence: Pending. Peak buffer and RSS series with queue saturation and small foreground edits.

- [ ] T002 Reserve disk space and protect outstanding edits during cache cleanup
  - Depends on: T001
  - Requirement: Requirement 2, AC1
  - Property: CP-002
  - Files: `internal/fs/cache.go`, `internal/fs/content_cache.go`, `internal/fs/file_operations.go`
  - Approach: Serialize reservations and report capacity warnings. Inject real short writes and sync failures on a constrained test volume.
  - Acceptance: Cross the reserved free-space threshold with concurrent saves. New work that would breach the reserve fails visibly with ENOSPC. Previous and pending contents survive eviction, restart and a later retry.
  - Evidence: Pending. Reserved and available byte measurements plus export comparisons.

- [ ] T003 Distinguish editor termination from mount failure under memory and swap pressure
  - Depends on: T002
  - Requirement: Requirement 3, AC1
  - Property: CP-003
  - Files: `internal/fs/fs_integration_test.go`
  - Approach: Use separate container limits and capture sanitized OOM events, exit reason, restart count and edit markers.
  - Acceptance: Constrain memory with swap enabled and disabled, then terminate editor and daemon independently. Evidence identifies the affected process or records an unknown cause. Every acknowledged revision survives. An interrupted unacknowledged edit leaves the previous commit readable.
  - Evidence: Pending. Four victim and swap combinations plus a no-pressure control.

- [ ] T004 Bound worker lifetime, cancellation and lock waits under load
  - Depends on: T003
  - Requirement: Requirement 4, AC1
  - Property: CP-004
  - Files: `internal/fs/mutation_queue.go`, `internal/fs/download_manager.go`, `internal/fs/upload_manager.go`
  - Approach: Replace detached retries with bounded admission and ensure cancellation releases locks, credits and worker ownership.
  - Acceptance: Saturate workers while cancelling operations and shutting down. Workers remain within configured bounds and drain by the configured timeout or report a visible stall. No dirty record is abandoned.
  - Evidence: Pending. Race-enabled stress report with worker counts, lock waits and timeout results.

- [ ] T005 Qualify production editing with fault injection, real cloud readback and a seven-day soak
  - Depends on: T004
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `internal/fs/fs_integration_test.go`
  - Approach: Repeat editor saves, auth expiry, concurrent edits, throttling, abrupt exits and restarts. Stop qualification on first mismatch and preserve evidence.
  - Acceptance: Exercise the release candidate for seven consecutive days with local save and recovery features enabled. Zero lost acknowledged revisions, false confirmations, unexplained hangs or unbounded memory growth. Every injected fault ends in verified remote bytes or an explicit recoverable state. For each supported account type, exercise live conditional replacement, concurrent edits, ambiguous responses and multi-chunk uploads through a mounted editor. Download independently and verify both versions on conflict. Block replacement where version checks are unsupported.
  - Evidence: Pending. Build ID, fault timeline, daily resource trends, independent downloads, rollback exercise and signed disposition.

## Review and promotion

- [ ] T006 Review evidence and promote verified behavior
  - Depends on: T005
  - Requirement: Requirement 1, Requirement 2, Requirement 3, Requirement 4, Requirement 5
  - Files: `docs/1-requirements/srs/3-specific-requirements.md`, `docs/2-architecture/software-design-specification.md`, `docs/3-implementation/offline-functionality.md`, `docs/4-testing/manual-crash-recovery-testing.md`
  - Acceptance: Reviewers check fault evidence, privacy and rollback. Update the backlog and roadmap with verified outcomes and explicitly route residuals.
  - Evidence: Pending. Reviewed coverage matrix, documentation diff and recovery exercise.
