# Durable saves and recovery in spec 000

**Date** 2026-12-23

## Summary

Completed [T001–T005](../history/spec-closure-log.md) on `fix/save-integrity` against base `daa51c7`. A successful dirty flush or fsync now commits a local snapshot and replay intent. Cloud confirmation remains separate. The [design](../2-architecture/software-design-specification.md#document-save-journal) describes the journal, replacement and conflict rules.

## Verification

Docker used the OneMount builder, an isolated Compose test service with WebKit 4.1, a private Linux FUSE mount and mock Graph responses with external networking disabled. Both the WebKit command build and the CGO-disabled mount build exited successfully. The race-enabled unit selection passed 45 tests across the filesystem and Graph packages. The integration selection passed 42 tests. The existing incomplete `TestIT_FS_06_UploadDiskSerialization_LargeFile_SuccessfulUpload` was skipped. All ten focused integration tests also passed with the race detector.

| Task | Checks | Result |
|---|---|---|
| T001 | [Fault tests](../../internal/fs/flush_errors_test.go) and [earlier baseline](2026-12-23-flush-errors.md#verification) | Full disk returned ENOSPC, short write returned EIO and two handles preserved the first error. Sync, queue admission and close errors reached the caller. |
| T002 | [SaveCrashMatrix and SaveRollback](../../internal/fs/save_journal_test.go), [SaveEmpty](../../internal/fs/save_protection_test.go) | Sixteen abrupt process exits covered online and offline writers at eight boundaries. A fresh filesystem returned the prior bytes before commit and the new bytes after commit. Injected failures refused acknowledgement. Empty creation, write and truncation produced matching snapshots. |
| T003 | [SaveGenerations](../../internal/fs/save_worker_test.go) | Held A in flight and saved B and C offline. Independent server reads returned A then C after reconnect for one byte and 10 MiB plus three bytes. Repeating A's completion left C intact. |
| T004 | [SaveRenameCrash, SaveAmbiguousRename and SaveAcrossDirectories](../../internal/fs/save_rename_test.go) | Six offline process exits preserved the original or committed replacement. A failed transaction kept the old name. Unconfirmed remote changes stayed pending. Readback verified the moved ID and name. The cross-directory replacement returned the expected local and remote bytes. |
| T005 | [SaveProtection, SaveConditionalConflict, SaveMissingRevision and SaveCacheMiss](../../internal/fs/save_protection_test.go) | Mounted reopen and copy preserved the local edit after stale metadata, edit, deletion and pre-sync changes. Expiry and size pressure skipped the file. The server retained its version after HTTP 412. Replay retained the local conflict. Missing or older bytes could not silently substitute for a later edit. |

Run the focused integration selection from the repository root with the [Docker protocol](../guides/ai-agent/AGENT-RULE-Testing-Conventions.md). The fixture requires FUSE and no live account.

```bash
./scripts/timeout-test-wrapper.sh "^TestIT_FS_(Save|FlushReturnsCacheFailure)" 60
```

## Remaining work

Keep deployment on hold. T006 requires real OnlyOffice DOCX and XLSX saves, copies, reopening and independent cloud downloads. D001 still requires live account checks for conditional updates and upload sessions. T007 covers evidence review, rollback and promotion. Process exits do not simulate device power loss. Memory pressure and host OOM behavior remain separate qualification work.

Preserve the mount database, content cache and sibling `saved-revisions` directory together. A conflicted head stops automatic publication. Keep the local copy and download the remote item separately before resolving. A pending unlink returns EBUSY. Do not downgrade against a cache containing pending heads. Legacy migration, abandoned revision cleanup and the performance cost of synchronous database writes and mount-wide serialization need review before rollout.
