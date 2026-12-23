# Document save evidence and rollback review

**Date** 2026-12-23

## Summary

Codex reviewed the implementation through `d9a766c` for [spec 000 T007](../history/spec-closure-log.md). B001–B006 and R001 cover the local save contract and the tested editor workflows. Keep production writing on hold. Independent maintainer release review is outstanding.

## Verification

The [filesystem test record](2026-12-23-save-integrity.md#verification) and [OnlyOffice test record](2026-12-23-onlyoffice-save.md#verification) give the original observations. The latter reports 53 race-enabled unit passes and 43 integration passes with one incomplete large-file serialization case skipped (B021).

| Requirement | Evidence accepted | Limit and follow-up |
|---|---|---|
| 1 · Report failure | Short writes, ENOSPC, EIO, multiple handles, sync, queue and close errors reached the caller. OnlyOffice warned on full disk and the original working file and snapshot survived. | Other editors may ignore errors. Verify persistent status in B010. |
| 2 · Local acknowledgement | Sixteen online and offline process exits at eight boundaries recovered the expected old or new bytes. Injected commit failures refused acknowledgement. | Test migration, reboot and storage failure in B008 and B014. |
| 3 · Repeated edits | With A in flight, B and C saved offline. Independent fixture reads returned A then C for one byte and 10 MiB plus three bytes. Late completion left C intact. | Verify real upload sessions and interruptions in B017. |
| 4 · Replacement | Six offline exits, failed commit, ambiguous rename and cross-directory tests preserved a recoverable version. | B017 owns live conditional operation checks. |
| 5 · Conflicts | Local reopen and copy resisted stale refresh, deletion and eviction. HTTP 412 preserved both versions in the fixture. | Exercise failed conflict persistence on restart in B008 and B010. |
| 6 · Editor | OnlyOffice 10.0.0 reopened the paragraph and A1 edits. External copies matched separate live downloads of new DOCX and XLSX items (25,638 and 8,528 bytes). | The desktop mount used a simulated service. B017 needs one continuous live run, competing writers and existing files. |

T007 reran the following selection with the race detector in isolated Docker with FUSE, mock Graph, synthetic editor fixtures and external networking disabled. All 12 top-level tests passed without skips. No further cloud writes were made.

```bash
./scripts/timeout-test-wrapper.sh "^TestIT_FS_(Save|FlushReturnsCacheFailure|OfficeReplay)" 60
```

## Privacy and rollback

The [recovery exercise](../../internal/fs/save_recovery_test.go) exported the acknowledged revision from a stopped cache copy. A damaged snapshot and a foreign account each stopped startup without overwriting a divergent edit. A fresh copy with missing working bytes recovered the saved name and contents. The source database and snapshot stayed byte-identical. This tested same-build recovery with a mock root. Cold disconnected startup and a binary downgrade still require qualification.

The newly created database, revision directory and snapshot denied group and other access. Existing installations need separate inspection. Restrict backups to the owner. Keep account identifiers, file paths, document contents, redirects and upload URLs out of shared reports. Crop any editor evidence to the warning. Preserve the source and stop on missing or invalid records.

## Promotion and release decision

The [requirements](../1-requirements/srs/3-specific-requirements.md#document-save-acceptance), [journal design](../2-architecture/software-design-specification.md#document-save-journal), [offline guide](../3-implementation/offline-functionality.md#offline-mode-behavior) and [recovery procedure](../4-testing/manual-crash-recovery-testing.md) now describe the reviewed behavior. The [backlog](../backlog/README.md#save-qualification) and [roadmap](../roadmap/README.md#dependencies-and-release-decision) assign the remaining work.

- R002 covers legacy migration, export, incompatible binary rollback, authentication and visible failures. In [blockSave](../../internal/fs/save_protection.go), the in-memory conflict precedes the database update. Inject a failed update and restart before relying on that marker. The successful diagnostic sign-in left production authentication unchanged (B009).
- R003 covers snapshot retention, memory and swap pressure, worker stalls, device failures, live account checks and the seven-day soak. Process termination cannot establish power-loss safety.
- R004 covers account isolation, incomplete tests and sensitive diagnostics. Require maintainer review of qualification and rollback evidence on the proposed build before deployment.

## Closure

Spec 000 is the first completed package. The [archive index](../history/spec-archive-index.md) records the final Git revision. The user authorized closure after T001–T007. Deployment remains on hold.

Spec 000 D001 follows [UC-FS-003](../1-requirements/srs/4-use-cases.md#L57). The local version keeps its name and the remote version requires a timestamped conflict copy. [Spec 001 T004](../specs/001-recovery-and-status/tasks.md) owns durable copies, notification and user resolution. [Spec 002 T005](../specs/002-resource-pressure/tasks.md) owns live conditional replacement and independent readback for each supported account type.
