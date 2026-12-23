# Save integrity T001 — report flush errors

**Date** 2026-12-23

## Summary

The [consolidation](2026-12-23-branch-consolidation.md) advanced GitHub main through af8057d to 3255b43. The integrated branches were removed after checking the published revisions. The GTK/WebKit 4.1 builds of both revisions and the configuration tests on consolidated main passed in Docker.

Started [T001](../specs/000-save-integrity/tasks.md#implementation-and-verification) on fix/save-integrity. [Flush](../../internal/fs/file_operations.go) now returns the first sync or close error and still attempts cleanup. [Status publication](../../internal/fs/file_status.go) computes status before taking the inode write lock and hashes through its own descriptor. Looking up the path while logging a close error also happens outside the write lock.

## Verification

Docker used the OneMount builder, an isolated Compose service, a mock Graph backend and no network. The mounted test used Linux FUSE and a private temporary directory. No live cloud account was used.

| Fault or control | Baseline | Candidate |
|---|---|---|
| Clean close with uncached status | Timed out at 45 seconds in status lookup under the inode lock | Success, no leaked cached descriptor |
| Upload session creation cannot stat the cache path after a rename | Logged the failure and returned success | EREMOTEIO, dirty state and renamed bytes retained |
| Descriptor already closed before cache close | Code logged the error while holding the inode lock | EIO, descriptor removed from cache |
| Descriptor closed after writing through a real mount | Baseline exercised through callbacks only | Both application sync and close returned EIO. Cached bytes matched the edit and the inode remained dirty. |

[Regression tests](../../internal/fs/flush_errors_test.go) cover callback failures and the mounted case. The focused unit selection passed three times. The callback regression also passed with the Go race detector enabled. The combined integration selection passed 33 tests and skipped the existing incomplete large-file serialization case. To repeat the mounted case in an isolated Docker environment with FUSE available, use the [testing protocol](../4-testing/README.md#test-execution).

```bash
./scripts/timeout-test-wrapper.sh "^TestIT_FS_FlushReturnsCacheFailure$" 60
```

T001 remains in progress. Still needed are write and short-write faults, multi-handle behavior, zero-length files and broader error precedence checks. Durable replay, crash recovery, independent cloud verification and a real OnlyOffice session remain separate work. Preserving bytes in a running process does not establish crash durability.

## Rules applied

Used the repository Git, documentation and Docker testing conventions. Integration tests used the timeout wrapper and a fixture-only authentication override. Followed the preceding update format because the referenced template is absent.
