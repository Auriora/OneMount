# Resource pressure and production hold

**Date** 2026-12-23

## Summary

Committed recovery and status in 953a9d4. Closed spec 001 in 0e0f1ac and reconciled archive references through ba5dcd2. The spec 002 working tree adds transfer and disk admission, streaming, bounded mutation workers and isolated pressure tests. [T001–T004](../specs/002-resource-pressure/tasks.md) passed their local checks. Production writing remains on hold.

## Verification

Docker used a private scratch checkout, fixture-only Compose override, onemount-builder, FUSE, network isolation and `GOFLAGS="-tags=webkit41 -race"`. No account or real document was used. The [matrix runner](../../scripts/test-resource-pressure.sh) passed eight profiles. Each container had a 768 MiB memory ceiling, exited successfully, recorded zero restarts and reported no OOM kill.

| Check | Observation |
|---|---|
| T001 hash | The 100 MiB path constructor allocated 615,283,296 cumulative bytes at ba5dcd2, failing the 8 MiB test. Streaming allocated 33,784 bytes in the matrix. |
| T001 mixed | Concurrent 99, 100 and 101 MiB plus 2 GiB + 1 byte sparse fixtures. Each queue entry serialized below 2 KiB. A separate foreground save shared the mount budget. Credits drained to zero. A second test saturated 40 MiB across two mounts and cancelled a waiter. |
| T002 reserve | 16,777,216 bytes initial capacity and 16,748,544 free with a 4 MiB floor. One concurrent 7 MiB claim succeeded. The second and a 6 MiB write plus staging request were refused. ENOSPC reached write and sync. Eviction, stopped-cache export, injected sync EIO, retry and reopen preserved the expected generations. A separate raw 17,825,792-byte write stopped at 16,748,544 with ENOSPC. |
| T004 cancellation | Both workers blocked with 128 queued jobs. Overflow reported Error in 3.454 µs. During blocked transfers the save mutex took 5.373 µs to acquire. Cancellation drained in 23.127 ms under a two-second limit. Credits returned and the pending edit reopened intact. A focused rerun also verified coalescing, queue overflow and cancellation of an unstarted download waiter. It drained in 37.588 ms. |

| Mount budget | Peak accounted bytes | Initial RSS | Highest 100 ms RSS sample | Drained RSS |
|---|---:|---:|---:|---:|
| 32 MiB | 12,648,448 | 75,513,856 | 80,965,632 | 81,215,488 |
| 64 MiB | 50,331,648 | 84,054,016 | 87,564,288 | 87,752,704 |

RSS values are bytes during the transfer phase in one race-enabled test process. The sink validated byte counts and chunk ranges and echoed fixture metadata. D001 retains provisional defaults of 64 MiB per mount and 128 MiB per process. Long-term RSS and service integrity require separate measurements.

### T003 process evidence

The control closed both processes normally. Each fault run touched a private 480 MiB mapping and killed only the named child after the editor acknowledged a save. Swap-enabled runs requested pageout of 64 MiB from that mapping. No host configuration changed.

| Case | Cgroup memory bytes | Swap ceiling bytes | Swap used bytes | Recovery |
|---|---:|---:|---:|---|
| Control | 122970112 | 0 | 0 | Exact acknowledged bytes |
| Editor SIGKILL | 625504256 | 0 | 0 | Exact acknowledged bytes |
| Daemon SIGKILL | 627236864 | 0 | 0 | Exact acknowledged bytes |
| Editor SIGKILL | 563068928 | 268435456 | 67108864 | Exact acknowledged bytes |
| Daemon SIGKILL | 562679808 | 268435456 | 67108864 | Exact acknowledged bytes |

The synthetic FUSE writer held an unsubmitted edit in memory for editor death and issued an unflushed write before daemon death. The surviving child exited normally. This exercise cannot attribute the original OneDriver incident to memory exhaustion.

### Regression selections

The following groups passed 43 filesystem, eight download and pressure, and 20 Graph tests with no skips. Both WebKit and CGO-disabled command builds succeeded in Docker.

```bash
./scripts/test-resource-pressure.sh
./scripts/timeout-test-wrapper.sh "^Test(IT_FS_(Recovery|Save|OfficeReplay|FlushReturnsCacheFailure)|UT_(Save|FS_(Flush|MutationQueue|UploadSession|FileStatus))|IT_FS_(Metadata_RenameRecordsOfflineChange|Cache_Get.*WhenOffline|09_02_03_SmallFileUpload_OfflineQueuing|05_03_RepeatedUploads_OfflineMode))" 60
./scripts/timeout-test-wrapper.sh "^Test(IT_FS_08_0[1-5]_DownloadManager|UT_FS_DownloadManager|IT_FS_Pressure(Hash|Admission))" 60
TEST_PACKAGE=./internal/graph ./scripts/timeout-test-wrapper.sh "^TestUT_.*(NetworkErrorPatterns|OfflineStateTransition|Conditional|Rename|Upload|Retry)" 60
```

## Remaining work

B017 and R003 remain open. The [qualification procedure](../4-testing/resource-pressure-qualification.md) requires reviewed R004 findings, approved disposable fixtures on every supported account type, a named build, agreed D001 limits, seven consecutive days, live conditional and multi-chunk conflict checks, independent downloads, rollback and signed review. T006 depends on this evidence. No live run or production deployment took place.
