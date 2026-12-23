---
title: Release readiness verification
doc_type: spec
artifact_type: verification
status: current
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Verification

## Scope

Initial working tree based on 9220509. The [browsing and save checks](../../updates/2026-12-23-browsing-and-save-checks.md) used fdf5a77 plus the recorded changes. The [runbook](../../4-testing/release-readiness.md) distinguishes local fixtures, disposable live probes and continuous qualification. All results below are local. No live account was used.

## Quality Gates

The [task register](tasks.md#task-dependency-graph) separates completed evidence from open checks. A gate stays open until all mapped checks pass and T008 records the disposition.

| Gate | Required? | Status | Evidence |
|---|---|---|---|
| CP-001 B018 | yes | open | T001.1 verified. T001.2 pending. 28 auth and four registry checks including one exchange for ten callers, cancelled replacement, encoded input, two registered identities and current login preferred over an unregistered fallback. Live launcher and renewal remain open. |
| CP-002 B019 | yes | passed locally | 198 selected files, 429 TestUT_, 318 TestIT_, 6 TestSystemST_, 94 TestProperty and 13 other signatures. Six helpers or hooks excluded. Three Graph checksum and five QuickXOR checks passed. Six live probes skipped without opt-in. |
| CP-003 B020 | yes | open | T003.1 and T003.2 passed locally. With a pending draft, both swap settings met the 20% heap and 50 ms cached p99 limits. T003.3 requires live desktop verification. |
| CP-004 B021 | yes | passed locally | T004.1–T004.3 passed. Directory deletion, restart of a large upload, observed completion, editor warnings, recovery exports and selected properties are mapped in the [case ledger](../../updates/2026-12-23-browsing-and-save-checks.md#integration-and-desktop-evidence). T008 retains release review. |
| CP-005 B022 | yes | open | T005.1, T005.2 and T005.4 verified. [Nemo restart and synthetic concurrency](../../updates/2026-12-23-desktop-and-package-checks.md#desktop) passed. T005.3 requires two approved live accounts. |
| CP-006 B023 | yes | open | T006.1 and T006.2 verified. Docker bind checks and [rebuild, user activation and removal](../../updates/2026-12-23-desktop-and-package-checks.md#packaging) passed. T006.3 covers hosted artifacts, debug information and full-host removal hooks. |
| CP-007 B024 | yes | open | T007.1 verified. T007.2 pending. Synthetic file mode, rotation and failure checks, Go vet and module verification passed. Maintainer dependency and audit decisions remain. |
| CP-008 R004 | yes | blocked | OneMount maintainers must review open findings before Spec 002 T005.3. |

## Validation Commands

Follow the [Docker selections](../../4-testing/release-readiness.md#test-selection) and [editor setup](../../updates/2026-12-23-onlyoffice-save.md). Run each integration selection separately through `./scripts/timeout-test-wrapper.sh "pattern" 60`. Selections include `^TestIT_FS_08_0[1-5]_DownloadManager_`, `^TestIT_FS_OnlyOffice$` and `^TestIT_FS_OnlyOfficeFullDisk$`. In the builder run `go vet ./internal/graph ./internal/config ./internal/fs ./cmd/onemount ./tests/system ./scripts/test-inventory`. Verify modules with `go mod verify` in a clean Docker environment. Build sources using `bash scripts/build-deb-package.sh --source-only` in independent scratch checkouts.

## Residual Risks

A successful fixture read cannot prove service publication. One login object coordinates concurrent requests within one process. It cannot synchronize separate containers. The memory sample measures retained heap in a fixture and includes cached inodes. A full traversal by either method retains a similar heap. A representative service-backed desktop workload remains outstanding. These observations cannot establish a leak or identify the cause of the reported crashes.

## Evidence Log

2026-12-23 — The network-isolated race build used FUSE, a private bus and a simulated service. OnlyOffice Desktop Editors 10.0.0 on Xvfb saved, closed, reopened and copied DOCX and XLSX, with independent fixture comparison in 35.78 s. Injected disk refusal preserved both previous revisions in 20.82 s. Editor replay passed. A later selection in the Nemo-only image failed for missing editor templates. Restoring those inputs in the editor image gave a clean rerun. Additional selections passed 43 save and recovery tests and 20 Graph regressions.

## Directory measurements

### Initial failure

At normal info logging, each synthetic tree used one root and ten subdirectories. Eleven metadata requests populated the tree. The next 100 listings added no requests. Each expected name was present and no file payload was cached.

| Files | Heap before → after GC in bytes | Prefetch | Warm p99 |
|---|---|---|---|
| 100 | 638088 → 689944 | 0.346 s | 0.126 ms |
| 1000 | 727072 → 1379056 | 2.398 s | 0.579 ms |
| 10000 | 1542176 → 8005192 | 22.929 s | 5.336 ms |

The 10000-file debug run timed out at 50 s. Debug tracing includes per-inode stack walks. Shutdown fell from 10.42 s to 0.11 s after propagating cancellation. The simulated Nemo client over a private bus averaged 523 ms per warm lookup before the change and 626 µs after it on 50 files.

The on-demand control used the same tree and visited every directory once before measuring warm reads. A timed-out 10000-file run showed a second synced database update per ordinary child while holding the directory lock. The listing now clears the flag only for tracked pending mutations. Nine metadata and queue checks passed. The first large rerun also timed out in per-child persistence under build load. An isolated retry completed. Preserve both timeouts in the assessment of cold latency.

| On-demand files | Heap before → after GC in bytes | First full traversal | Warm p99 |
|---|---|---|---|
| 100 | 627200 → 681976 | 0.553 s | 0.184 ms |
| 1000 | 709480 → 1384240 | 4.659 s | 0.973 ms |
| 10000 | 1688224 → 8014064 | 23.514 s | 8.153 ms |

Each control also made 11 requests and none on warm access. Prefetch visits folders a user might never open. Both modes initially retained full file nodes and exceeded the heap target at 1000 and 10000 files.

### Rerun after deferring file nodes

The initial race-instrumented rerun used the same fixture sizes, logging level and limits. HeapAlloc was sampled after GC before traversal, immediately after traversal and after 100 warm reads. Each row made 11 metadata requests, zero extra warm requests and cached no payloads. All expected names were present. Neither traversal retained live file nodes.

| Mode | Files | Heap before → after → warm (bytes) | Traversal | Warm p99 |
|---|---:|---|---:|---:|
| Prefetch | 100 | 634632 → 630920 → 609240 | 0.275 s | 0.612 ms |
| Prefetch | 1000 | 746024 → 762288 → 722264 | 0.416 s | 7.979 ms |
| Prefetch | 10000 | 1688960 → 1796400 → 1791160 | 2.018 s | 26.510 ms |
| On demand | 100 | 649864 → 674336 → 645792 | 0.171 s | 0.902 ms |
| On demand | 1000 | 778192 → 787608 → 748432 | 0.357 s | 8.273 ms |
| On demand | 10000 | 1637232 → 1873096 → 1840336 | 2.007 s | 27.402 ms |

Cached listing latency increased because snapshots are decoded again. All six p99 values remained below 50 ms. The heap samples include the mock service and use short synthetic IDs. They exclude peak allocations, process RSS and swap. A Linux FUSE enumeration initially bound all 128 nodes through READDIRPLUS. With the production mount options it bound zero. The first implementation still retained one full node per stat.

An additional mounted test used 1000 clean synthetic files, 42 bytes each, with the simulated service offline. After listing and checking the first file, it measured post-GC heap, requested every size and measured again. The initial result was 1597064 → 1994312 bytes (+24.9%, 1000 resident file nodes, 2.284 s). Reserving kernel numbers without retaining full nodes gave 1418368 → 1507504 bytes (+6.3%, zero resident file nodes, 2.477 s). Reservations still scale with distinct lookups. The fast path applies to fresh packed directories without pending save overlays. Open files and modified directories can retain more memory.

A separate scratch variant used 32-character synthetic names and IDs at 10000 files. Prefetch grew from 2231960 to 2654976 bytes (+19.0%) with p99 28.350 ms. On demand grew from 2337344 to 2641096 (+13.0%) with p99 30.942 ms. The smaller margin warrants testing representative trees.

Concurrent first lookup, offline revision data and dirty edit protection passed. The cache and directory selection passed 25 tests and skipped the mock server's final empty-directory deletion check. The mounted system fixture and 43 save and recovery tests passed. The earlier package digests predate these changes.

### Four-worker comparison

After the attribute change, all six measurements with the race detector disabled passed the same assertions. Each traversal used 11 requests with no additional warm requests or cached payloads.

| Mode | Files | Heap before → after → warm (bytes) | Traversal | Warm p99 |
|---|---:|---|---:|---:|
| Prefetch | 100 | 677576 → 638216 → 596208 | 0.262 s | 0.142 ms |
| Prefetch | 1000 | 798768 → 807624 → 717824 | 0.340 s | 1.094 ms |
| Prefetch | 10000 | 1672176 → 1789208 → 1788320 | 1.288 s | 3.895 ms |
| On demand | 100 | 715504 → 670440 → 632344 | 0.166 s | 0.121 ms |
| On demand | 1000 | 823520 → 803648 → 734552 | 0.258 s | 0.965 ms |
| On demand | 10000 | 1762520 → 1888904 → 1841336 | 1.478 s | 3.992 ms |

Concurrent compilation coincided with race-build p99 failures at 10000 files. Prefetch and on-demand readings were 53.209 and 92.989 ms, then 218.661 and 227.492 ms during heavier compilation. All four passed the heap limit. Once our compilation and desktop jobs stopped, prefetch still missed at 65.417 ms and on-demand passed at 46.058 ms. Heap growth was 18.4% and 15.0% respectively. These runs differ in instrumentation and contention. They do not establish production latency under load. Keep the 50 ms gate and repeat under controlled pressure. An expanded FUSE metadata selection exposed nil contexts in legacy saves. Restoring that calling convention yielded seven passes including the mounted attribute and content checks. Metadata unit tests, Go vet and a CLI build passed.

### Final build comparison

Four workers sometimes missed the cached latency gate. Eight reduced race p99 below 18 ms but prefetch warm heap rose from 1544984 to 1889160 bytes (+22.3%). The final cap of six workers per listing passed a 10000-file trial and the repeated matrix below. Both smaller cases passed in both builds, with p99 at most 5.351 ms. Each row used 11 metadata requests, zero extra warm calls and no payloads.

| Build and mode at 10000 files | Heap before → after → warm (bytes) | Traversal | Warm p99 |
|---|---|---:|---:|
| Normal prefetch | 1670816 → 1824232 → 1837008 | 1.244 s | 3.043 ms |
| Normal on demand | 1808856 → 1932984 → 1889784 | 1.180 s | 3.341 ms |
| Race prefetch | 1672936 → 1786640 → 1838344 | 1.394 s | 17.632 ms |
| Race on demand | 1679080 → 1908152 → 1889408 | 1.747 s | 18.908 ms |

These are fixture results on one host. The [subsequent mounted pressure test](../../updates/2026-12-23-browsing-and-save-checks.md#mounted-pressure) passed under both swap ceilings. Representative service-backed desktop activity remains open.

The final private desktop pass used the same mount options as the CLI. OnlyOffice save and readback passed in 35.83 s, disk refusal in 20.99 s, replay in 0.76 s and the Nemo pending edit emblem in 1.16 s. All used simulated Graph.

## Desktop and packaging measurements

A real Nemo window initially returned Unknown. The client passed a host path to the mount-relative D-Bus lookup and supplied a single FileInfo to the extension. The [desktop driver](../../../scripts/nemo-status-probe.sh) now observes the real callback accepting the pending-edit emblem for Readiness.txt. Xvfb exercised the callback without a human check of theme rendering.

Two clean checkouts of a packaging snapshot initially differed in modes and timestamps. After normalization with different checkout permissions the upstream and Debian archives matched across builds. SHA-256 digests were `056d8e7adfb40215de926dd694c4921aa89edea489f70ea8cdbea6f4b6babefc` and `988e1de7a2b78e8f1310a404055e3cb44517dc07a95bb37aeb4fbb9237aaf239`. These identify scratch inputs only.

Two initial cold package attempts exceeded a five-minute local limit during GTK compilation. With the workflow timeout, two independent cold builds of the same snapshot produced a byte-identical amd64 package. An installation rehearsal exposed warnings when systemd was absent and the icon directory had already been removed. The corrected scripts check those conditions first.

The earlier two scratch checkouts used a warmed Go build cache for unchanged dependencies. Both built identical source archives and identical amd64 packages with SHA-256 `ccc3cde5d91b3bde4b9f8b155f07577880dbbc2a6edadfeb51756849fa6f8673`. Installation, binary presence, extension listing and removal passed in an offline container. That builder warned that the non-native version 0.1.0rc1 lacks a Debian revision. The follow-up below covers versioning and user activation. Docker actionlint passed. No tag was created or package published.

The [follow-up](../../updates/2026-12-23-desktop-and-package-checks.md) records service restart, ordered signals and mounted metadata under Nemo, per-mount timings, the 0.1.0rc1-1 build input, matching digests, offline activation and purge. Hosted artifacts and live account testing still need review.

## Ship Or Closure Risk

The real service, release packages and a long-lived mount remain unqualified. Never use live production work to fill these gaps.

## Readiness Decision

Hold. [Spec 002](../002-resource-pressure/tasks.md) retains live qualification and signed review. No observation window has started.
