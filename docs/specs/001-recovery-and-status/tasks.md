---
title: Recovery and user-visible status tasks
doc_type: spec
artifact_type: tasks
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Tasks

Read [requirements](requirements.md) and [design](design.md) together. See the [verification record](verification.md) for the failing baseline and candidate results.

Spec 000 must provide stable generations, durable intent and replacement records before T001 can complete. Exercise recovery against its fixtures.

## Task Dependency Graph

T001 → T002 → T003 → T004 → T005 → T006 → T007

## Implementation and verification

Use the same account and revision fixtures as Spec 000. Test a read-only legacy store, duplicate callbacks, missing credentials and a second account with the same filename.

- [x] T001 Retain failed uploads after retry exhaustion and resume interrupted transfers
  - Depends on: none
  - Requirement: Requirement 1, AC1
  - Property: CP-001
  - Files: `internal/fs/recovery.go`, `internal/fs/save_worker.go`, `internal/fs/upload_session.go`, `internal/fs/upload_manager.go`, `internal/graph/save_error.go`
  - Approach: Replace terminal cleanup with a durable failed state. Resume only against a matching session and generation.
  - Acceptance: Exhaust retries on small and resumable uploads. A failed record and its bytes survive restart. Export matches the fixture and retry produces one verified cloud version.
  - Evidence: TestIT_FS_RecoveryRetry verified three HTTP 503 failures, two restarts, export, same-generation retry and one independent download for 5 and 10485763 bytes. Duplicate callbacks left the receipt intact.

- [x] T002 Replay after crash, forced unmount or reboot without losing pending revisions
  - Depends on: T001
  - Requirement: Requirement 2, AC1
  - Property: CP-002
  - Files: `internal/fs/cache.go`, `internal/fs/recovery_legacy.go`, `internal/fs/recovery_worker.go`, `internal/fs/save_journal.go`
  - Approach: Reconcile remote identity before replay and quarantine unverifiable or orphaned records without discarding data.
  - Acceptance: Kill the daemon during replay or force an unmount and remount. Each acknowledged save is confirmed or listed for recovery. A second restart introduces no duplicate rename, upload or deletion.
  - Evidence: TestIT_FS_RecoveryInterrupted exited after remote acceptance, then reconciled without a duplicate PUT on two starts. TestIT_FS_RecoveryLegacy preserved malformed and unbound legacy data, including a read-only migration failure. Verified in Docker with race detection. See docs/updates/2026-12-23-recovery-status.md#verification.

- [x] T003 Recover from connectivity changes, false offline detection and expired authentication
  - Depends on: T002
  - Requirement: Requirement 3, AC1
  - Property: CP-003
  - Files: `internal/fs/sync_manager.go`, `internal/fs/recovery.go`, `internal/graph/graph.go`
  - Approach: Separate transport, auth, throttling and permanent errors. Use bounded backoff and check the remote base version on resume.
  - Acceptance: Disconnect, return 401, 429 and 5xx, then restore credentials and connectivity. Auth expiry pauses only its account. Throttling honors server delay. A service error alone cannot mark all accounts offline. Reconnect preserves concurrent edits.
  - Evidence: TestIT_FS_RecoveryResponses and TestIT_FS_RecoveryAccountIsolation verified 401, missing credentials, 403, 429 with 20s retry floor, 503 and two distinct owners with the same filename. Independent service reads preserved the competing edit. Verified in Docker with race detection. See docs/updates/2026-12-23-recovery-status.md#verification.

- [x] T004 Expose persistent save status and support conflict resolution
  - Depends on: T003
  - Requirement: Requirement 4, AC1
  - Property: CP-004
  - Files: `internal/fs/recovery_command.go`, `internal/fs/recovery_worker.go`, `internal/fs/save_protection.go`, `internal/fs/dbus.go`, `cmd/onemount/main.go`
  - Approach: Persist status before signaling, deduplicate alerts and expose recovery actions to the owning user only.
  - Acceptance: Fail an upload with and without a desktop bus. Failed, offline, pending, conflict and confirmed states are distinguishable after restart. Desktop users see an actionable warning and headless users can list, export and retry. For UC-FS-003, keep the local name and create a durable timestamped remote conflict copy. Verify both versions after restart, notify the user and allow selection or manual merge before synchronization. On failure keep the conflict unresolved and visible.
  - Evidence: TestIT_FS_RecoveryDesktop received a single redacted actionable notification on a private D-Bus service and verified xattrs. TestIT_FS_RecoveryConflict covered missing bus, durable remote copies, local, remote and merge choices. RecoveryRetry rejected a foreign account and overwrite. Verified in Docker with race detection. See docs/updates/2026-12-23-recovery-status.md#verification.

- [x] T005 Detect a stalled mount, preserve diagnostics and allow safe recovery
  - Depends on: T004
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `internal/fs/recovery_worker.go`, `internal/fs/mutation_queue.go`, `internal/graph/drive_item.go`
  - Approach: Use monotonic progress timestamps, bounded probes, cancellation and a guarded restart with a diagnostic snapshot.
  - Acceptance: Stall a worker beyond a configured progress deadline. Health reports the stall within one additional check interval. An idle mount stays healthy. Recovery preserves pending bytes.
  - Evidence: TestIT_FS_RecoveryStall passed a 150ms progress deadline, idle control, sanitized last-stall.txt and restart readback. TestIT_FS_RecoveryMutationDeadline cancelled a blocked mutation and reported StatusError.

- [x] T006 Offer bounded local revision history and restore as a new save
  - Depends on: T005
  - Requirement: Requirement 6, AC1
  - Property: CP-006
  - Files: `internal/fs/recovery_store.go`, `internal/fs/recovery_command.go`, `internal/fs/save_worker.go`
  - Approach: Keep separate retention metadata and quota, default history off and require explicit selection of account and revision.
  - Acceptance: Enable history, exceed its quota and restore an older version. Only eligible confirmed history expires. Restore creates a new revision and disabling history leaves all outstanding saves intact.
  - Evidence: TestIT_FS_RecoveryHistory confirmed three generations under a six-byte quota, retained two, rejected evicted and pending restores, and recovered the selected bytes as a higher generation with history disabled. Verified in Docker with race detection. See docs/updates/2026-12-23-recovery-status.md#verification.

## Review and promotion

- [x] T007 Review evidence and promote verified behavior
  - Depends on: T006
  - Requirement: Requirement 1, Requirement 2, Requirement 3, Requirement 4, Requirement 5, Requirement 6
  - Files: `docs/1-requirements/srs/3-specific-requirements.md`, `docs/2-architecture/software-design-specification.md`, `docs/3-implementation/offline-functionality.md`, `docs/4-testing/manual-crash-recovery-testing.md`
  - Acceptance: Reviewers check fault evidence, privacy and rollback. Update the backlog and roadmap with verified outcomes and explicitly route residuals.
  - Evidence: Reviewed the fault matrix, owner-only access, same-build rollback, compatibility and all four durable targets. Docker passed 43 filesystem and 20 Graph tests with race detection. Follow-up B013–B018 and B021 documented in docs/updates/2026-12-23-recovery-status.md.
