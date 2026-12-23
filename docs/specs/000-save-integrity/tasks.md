---
title: Durable document saves tasks
doc_type: spec
artifact_type: tasks
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Tasks

Read [requirements](requirements.md) and [design](design.md) together. See the [implementation evidence](../../updates/2026-12-23-save-integrity.md#verification) for T001–T005. See the [T006 editor and OneDrive results](../../updates/2026-12-23-onlyoffice-save.md#verification). The [T007 review](../../updates/2026-12-23-save-review.md) covers local saves. Release review remains open.

Keep test inputs independent of the production mount. Repeat the mounted and callback tests after changes to status lookup or descriptor ownership.

## Task Dependency Graph

T001 → T002 → T003 → T004 → T005 → T006 → T007

## Implementation and verification

Validate write failures through a mounted filesystem as well as direct method tests. Use an isolated temporary journal and deterministic fault hooks. Include zero-length files and two open handles.

- [x] T001 Report write, sync, queue and close errors to the editor
  - Depends on: none
  - Requirement: Requirement 1, AC1
  - Property: CP-001
  - Files: `internal/fs/file_operations.go`, `internal/fs/content_cache.go`, `internal/fs/file_status.go`, `internal/fs/flush_errors_test.go`
  - Approach: Propagate the first errno through Flush and Fsync, keep dirty state until commit and retain failed content for export.
  - Acceptance: Inject write, short write, fd sync, queue and close failures. Each failing operation returns the corresponding FUSE error and close cannot erase an earlier failure. Successful close cannot mask failed queue admission.
  - Evidence: Docker callback and mounted FUSE fault matrix passed. TestUT_SaveWriteErrors, TestUT_FS_FlushPreservesErrors, TestIT_FS_SaveFailedWrites and TestIT_FS_FlushReturnsCacheFailure cover short writes, ENOSPC, sync, queue, close and first error across two handles. See docs/updates/2026-12-23-save-integrity.md#verification for the observed results at 18798d3.

- [x] T002 Commit local bytes and replay intent durably before acknowledging saves, including offline
  - Depends on: T001
  - Requirement: Requirement 2, AC1
  - Property: CP-002
  - Files: `internal/fs/file_operations.go`, `internal/fs/upload_manager.go`, `internal/fs/save_journal.go`, `internal/fs/save_journal_test.go`
  - Approach: Stage immutable bytes before the database transaction and recover abandoned staging separately from committed records.
  - Acceptance: Cut power-equivalent execution at each local commit boundary online and offline. Any acknowledged revision reopens byte-for-byte after restart. Serialization, database or directory sync failure prevents acknowledgement.
  - Evidence: TestIT_FS_SaveCrashMatrix passed 16 online/offline process exits at copy, file sync, publish, directory sync, serialization, transaction, commit and acknowledgement. TestUT_SaveRollback passed injected failures and duplicate empty-file sync. See docs/updates/2026-12-23-save-integrity.md#verification for the observed results at 18798d3.

- [x] T003 Serialize repeated saves by revision and keep newer work pending
  - Depends on: T002
  - Requirement: Requirement 3, AC1
  - Property: CP-003
  - Files: `internal/fs/upload_manager.go`, `internal/fs/upload_session.go`, `internal/fs/save_worker.go`, `internal/fs/save_worker_test.go`
  - Approach: Compare generation on completion, enqueue the latest pending revision and retain superseded content until its successor is safe.
  - Acceptance: Delay completion of A while saving B and C. After reconnect the independent download equals C. A late completion cannot clear B or C or mark them synced.
  - Evidence: TestIT_FS_SaveGenerations passed delayed A, offline B and C, reconnect and duplicate late A completion with 1 byte and a multi-chunk 10 MiB + 3 stream. Independent server reads returned A then C. See docs/updates/2026-12-23-save-integrity.md#verification for the observed results at 18798d3.

- [x] T004 Replace documents safely through temporary files without early deletion
  - Depends on: T003
  - Requirement: Requirement 4, AC1
  - Property: CP-004
  - Files: `internal/fs/metadata_operations.go`, `internal/fs/mutation_queue.go`, `internal/fs/save_rename.go`, `internal/fs/save_rename_test.go`
  - Approach: Journal name replacement before changing mappings, defer destructive cleanup and propagate tracking failures.
  - Acceptance: Interrupt temporary file replacement before and after each transition. Before success the original remains recoverable. After success the replacement reopens locally. A failed remote rename leaves recoverable bytes and a visible pending action.
  - Evidence: TestIT_FS_SaveRenameCrash passed six offline replacement cut points with byte checks of the prior or new name and retained original. TestIT_FS_SaveAmbiguousRename verified rejected tracking, retryable remote failure and independent readback after an ambiguous response.

- [x] T005 Protect dirty content on reopen, remote change, conflict and eviction
  - Depends on: T004
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `internal/fs/file_operations.go`, `internal/fs/delta.go`, `internal/fs/cache.go`, `internal/fs/save_protection.go`, `internal/fs/save_protection_test.go`
  - Approach: Check pending generations before checksum fallback, hydration, invalidation and deletion. Use conditional upload and keep both on conflict.
  - Acceptance: Deliver stale metadata, remote edit or delete during local modification. Reopen and copy return the latest local bytes. Conflicting remote content is preserved separately and cache eviction skips dirty data.
  - Evidence: TestIT_FS_SaveProtection and TestIT_FS_SaveConditionalConflict passed mounted reopen and copy, stale metadata, edit, deletion, pre-sync delta, hydration refusal, eviction, conflict replay and independent server readback. TestUT_SaveCacheMiss and TestUT_SaveMissingRevision passed with the race detector. See docs/updates/2026-12-23-save-integrity.md#verification for the observed results at 18798d3.

- [x] T006 Reproduce OnlyOffice save, close, copy and reopen with real files
  - Depends on: T005
  - Requirement: Requirement 6, AC1
  - Property: CP-006
  - Files: `internal/fs/onlyoffice_test.go`, `scripts/onlyoffice-save-probe.sh`, `internal/fs/metadata_operations.go`, `internal/fs/save_protection.go`, `internal/fs/save_journal.go`
  - Approach: Record sanitized filesystem call order for real DOCX and XLSX fixtures, replay direct writes and temporary replacement in integration tests.
  - Acceptance: Save a document in OnlyOffice, close, copy, reopen and download independently. A unique edit survives each read path. On failure capture the actual editor response and preserve a recoverable version. A simulated flag change cannot pass.
  - Evidence: OnlyOffice Desktop Editors 10.0.0 saved, closed and reopened DOCX and XLSX on Linux FUSE. Editor clipboard, OOXML inspection, external copy, fixture replay and live OneDrive downloads matched. TestIT_FS_OfficeCloud verified 25,638 and 8,528 bytes on the dedicated account. ENOSPC triggered a visible warning and both originals survived. See docs/updates/2026-12-23-onlyoffice-save.md.

## Review and promotion

- [x] T007 Review evidence and promote verified behavior
  - Depends on: T006
  - Requirement: Requirement 1, Requirement 2, Requirement 3, Requirement 4, Requirement 5, Requirement 6
  - Files: `internal/fs/save_recovery_test.go`, `docs/1-requirements/srs/3-specific-requirements.md`, `docs/2-architecture/software-design-specification.md`, `docs/3-implementation/offline-functionality.md`, `docs/4-testing/manual-crash-recovery-testing.md`
  - Acceptance: Reviewers check fault evidence, privacy and rollback. Update the backlog and roadmap with verified outcomes and explicitly route residuals.
  - Evidence: Reviewed T001–T006 through d9a766c, privacy and rollback. All 12 focused Docker race tests passed including TestIT_FS_SaveRecoveryExercise. Updated all four durable targets and routed remaining release checks to R002–R004, including live verification of the agreed UC-FS-003 policy under B017. See docs/updates/2026-12-23-save-review.md.
