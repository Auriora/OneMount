# OneMount production risk review

**Date** 2026-12-23
**Scope** Read-only assessment of main at c6d5bf3 and local branch at 5d5756c

## Summary

Pilot with disposable copies before relying on OneMount for production writes. The filesystem source reviewed is shared by both revisions.

- [Flush](../../internal/fs/file_operations.go#L797) ignores the result of Fsync. Propagate local sync and queue errors to the application.
- [QueueUploadWithPriority](../../internal/fs/upload_manager.go#L674) can return a previous session after a second save. Verify that the newest bytes reach OneDrive before reporting success.
- [Offline queueing](../../internal/fs/upload_manager.go#L695) ignores persistence errors. [Retry exhaustion](../../internal/fs/upload_manager.go#L389) marks the file in error and removes the upload session. Verify recovery across restart.

## Verification

Source and documentation review only. No live mount or data loss reproduction. Test rapid saves, interrupted uploads, restart and conflicting edits against disposable files. Compare independently downloaded contents with expected versions.

Rules consulted and applied include general preferences and documentation conventions. The referenced update template was absent, so this note follows the previous entry.
