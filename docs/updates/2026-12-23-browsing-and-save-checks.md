# Mounted browsing and save verification

**Date** 2026-12-23

## Summary

[Spec 003](../specs/003-release-readiness/tasks.md) covers controlled browsing (T003.2), deterministic fixtures (T004.2) and visible save and recovery outcomes (T004.3). The working tree was based on fdf5a77. An ordinary pending edit used to disable fast attribute lookup for the whole mount. [Directory lookup](../../internal/fs/listing.go) now falls back for edits in the requested folder and for pending moves. A move can hide a source or replacement in another folder.

## Verification

Docker ran with networking disabled, fixture credentials, a private bus, Linux FUSE and WebKit 4.1. The passing selections below covered 90 distinct top-level tests, counting reruns once. No selected test skipped. Go vet passed for internal/fs and internal/graph. The pressure profiles used the normal build. Other selections used the race detector.

### Mounted pressure

The [test](../../internal/fs/release_listing_test.go) uses the [desktop calibration setup](2026-12-23-host-calibration.md) with info logging, two Go execution threads and a 384 MiB Go memory target inside a 1536 MiB container. Both runs used a separate 320 MiB pressure process. The swap-enabled container recorded 64 MiB in swap. No OOM kills or restarts occurred.

A pending draft in the root remained open for editing while the test listed a four-level tree of 32-character IDs. Each pass checked all 1000 names and sizes, absence of cached payloads and resident file nodes, then timed 100 cached directory reads and wrote and reopened the draft. The control had no competing transfers. Each contended cycle queued five 100 MiB streams, held four at their first PUT with 48 MiB reserved, then released them and checked all byte counts and zero remaining credits. RSS peaks are sampled during saturation through drain. The control reports a point sample. Post-phase RSS is the maximum of 20 readings at 100 ms. Heap measurements use two collections to release pooled request buffers, after warming a separate mounted directory and before fetching the measured tree.

| Swap cap | Phase | Details ms | Cached p99 ms | Drain ms | Active RSS KiB | Post-phase RSS KiB | Retained heap bytes |
|---|---|---:|---:|---:|---:|---:|---:|
| 0 | Control | 352 | 4.43 | — | 56640 | 56640 | 1775696 |
| 0 | Contended | 384 | 4.33 | 57.25 | 57884 | 56700 | 1806080 |
| 0 | Repeat | 382 | 4.65 | 51.31 | 57340 | 56944 | 1812032 |
| 256 MiB | Control | 374 | 6.47 | — | 56808 | 56808 | 1776768 |
| 256 MiB | Contended | 375 | 6.62 | 49.69 | 57240 | 57052 | 1812472 |
| 256 MiB | Repeat | 447 | 6.96 | 54.22 | 57080 | 56988 | 1814008 |

Baseline heaps were 1604752 and 1603408 bytes respectively. Growth stayed below 13.2% against a 20% limit. The 50 ms target applies to cached reads, not a thousand individual stat calls. Idle RSS was 52960 and 53020 KiB. No post-drain series grew by more than 244 KiB. These observations fit the [provisional bounds](../4-testing/resource-pressure-qualification.md#host-calibration). Candidate evidence and approval remain with Spec 002 T005.9 and T005.10.

Earlier attempts included server startup in the baseline or lost a synthetic path on fixture refresh. After warming FUSE and registering the nested tree consistently, the original lookup still took 4.285 seconds on its first scan and retained 2904648 bytes from 2174512 after the repeat, exceeding 20%. The first corrected pair completed each scan in 414–505 ms. The table records the subsequent pair after the shared mock changes.

### Integration and desktop evidence

| Check | Observed outcome |
|---|---|
| Directory lifecycle | A missing parent reference and asynchronous ID promotion made removal unreliable. The mock returns the parent, creates a child listing and handles deletion. Tests wait for promotion, require ENOTEMPTY, unlink both children and verify local removal and a remote fixture 404. The touch test now exercises Create and SetAttr after a prefetch race overwrote its simulated timestamp. |
| Upload lifecycle | A 100 MiB plus one byte snapshot survived reopening, matched the simulated service hash and left neither a queued head nor staged bytes. SIGTERM preserved the last confirmed chunk. Cancellation freed credits and kept acknowledged bytes. An offline save reached confirmed status on reconnect through the worker. |
| Completion and retries | The first queue selection timed out at 50 seconds waiting for already removed sessions. Tests now wait for confirmed status and journal removal. Gates hold active transfers for observation. Two injected 503 failures exercised increasing backoff for single and multi-chunk writes. Three failures produced visible error status and preserved bytes. Download checks covered active, completed, denied and retried requests. |
| OnlyOffice Desktop Editors 10.0.0 | DOCX and XLSX saved, reopened and copied successfully in 35.90 s. Replay passed. Injected ENOSPC took 20.77 s. Both captured windows visibly warned that the file could not be saved or created. Both previous revisions survived. See [earlier screenshots and driver](2026-12-23-onlyoffice-save.md). |
| Failed saves and recovery | Mounted short writes and disk refusal failed write, sync and close. A private notification sink received one recovery alert without the private name or contents. The error xattr, conflict xattr, restart status, local and remote export, retry and local, remote and merged resolutions were checked. |
| Properties and status | Property 26 now checks 30 offline create, modify and unpublished-create deletion cases against journal bytes and status. Properties 41–45 covered the selected dirty, error, retry and conflict transitions, including preserving versions. Eleven desktop status, D-Bus and xattr checks passed. |

### Reproduction

Use the [isolated runner setup](../4-testing/release-readiness.md#test-selection). Run each expression separately through the 60-second timeout wrapper with TEST_PACKAGE set to ./internal/fs. Use the editor checkout for the three Office selections, running replay after a successful save. For the last line select ./internal/graph instead. An intermediate build failed on an unused import. All affected selections were rerun after it was removed.

~~~text
^TestIT_FS_(DirOps_0[1-4]|17_01_|14_01_|09_02_03_|Signal_01_|RecoveryConflict|ListingIdentity|ListingMount)
^TestIT_FS_(DirOps_0[34]|17_01_|14_01_|06_UploadDisk|06_08_01_|08_0[1-5]_DownloadManager_)
^(TestIT_FS_09_06_|TestUT_FS_Signal_Integration_|TestIT_FS_0[789]_UploadManager_)
^TestIT_FS_09_0[2-5]_
^(TestIT_FS_(RecoveryDesktop|RecoveryConflict|RecoveryRetry|RecoveryExhaustion|SaveFailedWrites|SaveConditionalConflict)|TestProperty(43|44)_.*Conflict.*)$
^TestProperty(4[125]_.*(Error|DirtyLocal)|26_OfflineWriteQueuing)
^TestIT_FS_(ListingMount|ListingIdentity|SaveRenameCrash|SaveAmbiguousRename|SaveGenerations|RecoveryOfflineListing)$
^TestIT_FS_(DBus_GetFileStatus_|DBusFallback_StatusViaXattr|33_01_FileStatus_|STATUS_0[1-4]_)
^TestIT_FS_OnlyOfficeFullDisk$
^TestIT_FS_OnlyOffice$
^TestIT_FS_OfficeReplay$
^TestUT_GR_.*_MockGraphClient_
~~~

## Remaining work

This is local evidence only. The live ETag and comprehensive service probes compiled with observed publication waits but were not run. Three legacy ETag tests explicitly marked DISABLED remain outside the selection. T003.3 and B017 own live desktop and service comparisons, including remote deletion and stale reads. T005.2 and T005.3 cover desktop restart, signals and multiple accounts. T008 reviews the release evidence. Production writing remains on hold.
