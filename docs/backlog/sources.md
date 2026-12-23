# Reconciliation of OneMount planning sources

Reviewed 2026-12-23 against local revision `5d5756c`. Read the [backlog](README.md) for current scope, [roadmap](../roadmap/README.md) for sequence and [GitHub crosswalk](github.md) for individual tickets. Maintainers should refresh these together on intake and before release. Reopen a historical fix only with an affected build and reproducible evidence. A reported fix warrants regression coverage. It does not certify the current build.

## Production editing incidents

A OneDriver user reported apparent crashes under load and edits missing after OnlyOffice save, close, copy or reopen, with no usable temporary backup. A retained system event showed memory exhaustion terminating an editor helper while the mount continued polling. Service stop errors, intermittent offline transitions and empty-auth messages were also observed. None establishes the cause of the missing edits or a OneMount crash. No personal files, paths or account data are needed for reproduction.

| Evidence and remaining uncertainty | Route |
|---|---|
| [Write and flush faults](../updates/2026-12-23-save-integrity.md#verification) passed through FUSE on the candidate branch. [OnlyOffice 10.0.0](../updates/2026-12-23-onlyoffice-save.md) displayed an error after an injected failed write in both formats. | B001, B006 |
| The [save journal](../../internal/fs/save_journal.go) commits snapshots and replay records synchronously. Review older offline queue records separately. | B002, B008 |
| The [generation worker](../../internal/fs/save_worker.go) passed delayed and duplicate completion tests with independent fixture downloads. | B003, B019 |
| [File replacement](../../internal/fs/save_rename.go) retains the original through local commit and conditions remote publication on the observed revision. The observed editor used direct writes. Verify live account support for replacement separately. | B004, B006, B007 |
| [Dirty content protection](../../internal/fs/save_protection.go) passed mounted copy and reopen, conflicting edit, deletion and eviction tests. Measure the effect of extra snapshots under pressure. | B005, B014 |
| [T006 sign-in](../updates/2026-12-23-onlyoffice-save.md#additional-findings) failed after Microsoft accepted authentication. Reproduce redirect handling, encoding and refresh separately before changing production login. | B009, B032 |
| Legacy [retry exhaustion](../../internal/fs/upload_manager.go#L389) marks an error and calls [cleanup](../../internal/fs/upload_manager.go#L774). Removal of tracking is confirmed. Loss of local bytes is unproven. | B007–B010 |
| No demonstrated mount OOM. Separate watchdog, editor, mount and host events. Keep recovery mandatory and version history optional. Legacy [small uploads](../../internal/fs/upload_manager.go#L632) use memory below 100 MiB. Streaming and concurrency limits alone do not prove an aggregate ceiling. | B011–B017 |

The [initial risk review](../updates/2026-12-23-production-risk-review.md) is a snapshot. Until qualification, edit important files outside the mount, retain an independent copy, verify a separate cloud download and preserve caches when investigating. Check cloud version history without assuming an unsent edit reached the service.

## Verification tracker disposition

These identifiers belong to the [verification tracker](../reports/verification-tracking.md), [issue audit](../reports/2025-11-12-verification-tracking-issue-audit.md), [verification report](../reports/verification-report.md) and [test matrix](../4-testing/requirements-traceability-matrix-updated.md). They are independent of GitHub numbering. Phase reviews and summaries are supporting evidence. The following dispositions replace their conflicting open counts for planning.

| Local IDs | Disposition and destination |
|---|---|
| 001, 002 | Docker timeout and ETag location recorded resolved. Retest mount and freshness under B023, B030. |
| 003, 004, 007 | Replace sleep waits with deterministic completion and verify shared fixtures and mock responses under B021. [Fixture migration](../updates/2026-01-23-test-fixture-refactoring-status.md) addresses setup only. |
| 005 | Conflict detection exists per [implementation notes](../0-project-management/CONFLICT_RESOLUTION_IMPLEMENTATION.md). Verify preservation under B005 and defer policy expansion to B042. |
| 006, 009 | Seek position and session cleanup timing documented as expected. Keep cursor assertions under B027. Failure retention B007 is a distinct defect. |
| 008, 010, 011 | [Streaming](../updates/2025-11-13-upload-manager-memory-optimization.md), [retry](../updates/2025-11-13-large-file-upload-retry-fix.md) and [retry state](../updates/2025-11-13-upload-max-retries-fix.md) have fix records after the [failures](../updates/2025-11-13-upload-retry-test-failures.md). Verify boundaries under B007, B013. |
| FS-001 through FS-004 | Later [status](../updates/2025-11-13-dbus-getfilestatus-fix.md), [discovery](../updates/2025-11-13-dbus-service-discovery-fix.md), [xattr](../updates/2025-11-13-xattr-error-handling-fix.md) and [performance](../updates/2025-11-13-file-status-performance-optimization.md) fixes supersede old findings. B022 verifies with and without a bus. |
| FS-005, OBS-001 | Transfer progress B037, persistent failure alerts B010 and missing shutdown logs B034 remain separate concerns. |
| PERF-001 through PERF-004 | The verification report records lock order, callback lifetime, timeouts and mutex changes as resolved. B016 and B029 recheck cancellation and lock behavior. |
| PERF-005 through PERF-008 | Benchmark imports B029, test timeouts B021, worker management B016 and critical section duration B029 require fresh evidence. |
| CACHE-001 through CACHE-004 | Size, ETag invalidation and cleanup interval were marked resolved. [Statistics changes](../updates/2025-11-13-cache-statistics-optimization.md) supersede the earlier performance finding. Retest property 56 and dirty eviction under B014, freshness under B030 and scale under B025. |
| CACHE-005 | Measure hit and miss counts in the loopback cache under B025. |
| OF-001 | The unlabelled read-only discrepancy is superseded by the [read/write decision](../updates/2026-01-29-210017-offline-readwrite-conflicts-cleanup.md). B002 verifies durable offline writes. Retire read-only expectations in B021. |
| OF-002, OF-003, OF-004 | [January verification](../updates/2026-01-21-task-40-offline-detection-verification.md) disputes the property 24 false positive. B009 separately exercises passive detection and reconnect, B005 protects dirty cache and B010 announces transitions. |
| XDG-001 | [Virtual file fix](../updates/2025-11-12-xdg-volume-info-virtual-file-fix.md) and [deadlock follow-up](../updates/2025-11-14-xdg-virtual-file-deadlock-fix.md) move this to B022 regression checks. |
| Properties 58, 59 | Recheck worker cleanup B016 and adaptive throttling B028 after the [throttler fix](../updates/2026-01-23-task-33-11-throttler-goroutine-cleanup-fixed.md). |

## Project and feature plans

| Earlier source | Reconciliation |
|---|---|
| [Deferred features](../0-project-management/deferred_features.md) | Match every still-open ticket in the crosswalk. Old #26 belongs to desktop UI B037. Old #110, #112 and #114 belong to test enhancement review B021. They are absent from the open snapshot. Preserve the earlier deferral as history. |
| [TODO summary](../0-project-management/todo_comments_summary.md), [analysis plan](../0-project-management/code-analysis-findings-and-resolution-plan.md) | Installation B035, service extraction B031, statistics B025, monitoring B034, token protection and defensive review B024. Recheck old static analysis counts before filing repairs. Route style, layout and allocation cleanup to B031 and B029. |
| [February roadmap](../reports/2026-02-27-improvement-roadmap.md), [review](../reports/2026-02-27-comprehensive-project-review.md), [summary](../reports/2026-02-27-review-summary.md) and [issues](../reports/improvements_and_issues_review.md) | Map initiatives 1–8 respectively to B032, B031, B013/B027, B007/B033, B019/B021, B025/B029, B041 and B034. CI builds B023, audit and rotation B024. Conflicting release verdicts are historical. R003 and R004 supersede them for proposed qualification. |
| [Documentation review](../reports/2026-02-27-documentation-review.md), [project docs](../reports/project_documentation_review.md) | B035 covers rendered diagrams, screenshots, tuning, advanced configuration, report index and archiving as well as install and upgrade guides. |
| [Blocking plan](../reports/2026-02-27-blocking-issues-action-plan.md), [audit](../testing/test-audit-report.md), [label summary](../testing/test-labeling-summary.md), [April inventory](../reports/2026-04-12-test-coverage-backlog-analysis.md) | Counts of 226 and 19 use different baselines. Recount runnable tests separately from helpers. [April results](../updates/2026-04-12-191500-test-coverage-backlog-implementation.md) report 46 implemented cases and interactive auth leakage. B019 checks hash vectors, content assertions and runner selection. Do not schedule 46 new stubs. |
| [Account issue](../issues/account-storage-incomplete-migration.md), [refactor plan](../plans/auth-token-storage-refactoring-plan.md), [token audit](../reports/auth-token-path-audit.md) | Local follow-up 956a2d2 changes the baseline relative to main c6d5bf3. B018 checks old paths, launcher and multiple accounts on the chosen build. B023 aligns Docker discovery, test environment variables and CI. B024 owns token protection. Shared drives remain B038. |
| [Directory issue](../issues/lazy-directory-loading-performance.md), [phase five](../updates/2026-01-29-150000-lazy-directory-loading-phase5.md) | Implementation work exists. B020 retains Kiro sections 15–17 covering memory increase below 20%, API volume, prefetch duration, access below 50 ms, first listing, file managers, configuration, fix note and ADR-003. |
| [Runtime layers](../plans/2025-11-18-runtime-layering-and-notifier-plan.md), [recovery](../plans/2025-11-22-runtime-layering-recovery-plan.md), [read locks](../plans/2025-11-17-cat-read-locking-plan.md), [transport](../plans/2025-11-17-engine-io-transport-plan.md) | Treat earlier plans as rationale. Check local queue durability B002, metadata migration and restart B008, virtual overlays B022, locking B029, notifier fallback B028 and pinned hydration B030 against later runtime updates. |
| [Large files](../reports/large_file_handling_recommendations.md), [thumbnail proposals](../reports/thumbnail_crawler_recommendations.md), [README limitations](../../README.md#known-limitations) | B027 evaluates ranges and direct I/O. B026 evaluates xattrs, desktop providers and custom thumbnailers without falsifying document bytes. B041 retains symlink and trash caveats. Independent backup remains necessary. |
| [CLI proposal](../proposals/cli-troubleshooting-enhancements.md), [error review](../reports/verification-phase11-error-handling-review.md) | B033 groups doctor, verify, troubleshoot, check-auth, explain-error and message improvements. B034 covers consistent error wrapping, metrics, localization and alerts. B028 checks retry headers. B008 covers crash validation. |
| [Retest checklist](../4-testing/RETEST_CHECKLIST.md), [old expected tests](../4-testing/tests_that_should_be_passing.md), [results](../4-testing/test-results-summary.md), [missing cases](../4-testing/error-handling-integration-tests.md) | Re-baseline old build failures B023 and test gaps B021. Historical #59/#68 map to B033/B007, #106/#107/#58 to B016/B021 and upload race #108 to B003. Use current Docker conventions. |
| [D-Bus recommendations](../testing/dbus-automation-recommendations.md), [manual automation](../testing/manual-tests-automation-analysis.md), [Docker recommendations](../updates/2025-11-11-docker-refactoring-recommendations.md), [scripts](../updates/scripts-cleanup-analysis.md) | Reconcile existing desktop automation against missing and fallback cases B022, fixture coverage B021 and Docker, packaging and script consolidation B023/B036. Do not repeat completed migrations. |

## Legacy specification boundaries

The [Kiro index](../../.kiro/specs/README.md) describes earlier component work. Preserve its archive and checklist markers. Route remaining [directory tasks](../../.kiro/specs/directory-loading-and-caching/tasks.md) to B020, [status task 13](../../.kiro/specs/notifications-and-status/tasks.md) to B022 and [integration task 22](../../.kiro/specs/integration-testing/tasks.md) to B021/B035. Recheck those last two markers against their substeps before scheduling work.

Use the upload, conflict, offline, download and cache packages as baselines for R001. Authentication, status, mounting and error handling inform R002. FUSE performance and integration inform R003. Delta sync and virtual file work inform B028 and B022. Archived duplicates, historical release notes, implementation logs and reusable testing checklists are evidence only. Future suggestions from these sources follow the same topic routes.

## Additional issue and enhancement lists

| Sources | Disposition |
|---|---|
| [Changelog](../../CHANGELOG.md#known-issues) and [release notes](../../RELEASE_NOTES_v0.1.0.md) | Different target versions for properties 56, 58 and 59 refer to the same B014, B016 and B028 checks. Reconcile conflicting historical token encryption claims under B024 before documenting guarantees. |
| [Token refresh proposals](../3-implementation/token-refresh-system.md), [auth summary](../reports/verification-phase3-summary.md) | Central management and multi-account use B018, rotation B024, monitoring B034 and refresh diagrams B035. Defer external secret stores and CI integration evaluation to B039. |
| [Download review](../reports/verification-phase5-download-manager-review.md) and [upload review](../reports/verification-phase6-upload-manager-review.md) | Route download session persistence and orphan cleanup to B008, backpressure and completed session memory to B013, timeout policy to B029, adaptive chunks to B027 and session expiry to B007. Separate temporary recovery content from disposable files. |
| [Delta review](../reports/2025-11-11-delta-sync-code-review.md), [concurrency review](../reports/2025-11-12-concurrency-review.md), [mount fix](../fixes/mount-timeout-fix.md) | Subscription expiry and retry B028, function decomposition B031, adaptive timeouts B029, liveness B011 and mount progress B037. |
| [Real cloud tests](../4-testing/docker/end-to-end-tests.md), [large files](../4-testing/docker/large-file-system-tests.md), [mount results](../reports/verification-phase4-summary.md) | B017 requires independent remote verification and interruption tests. B018 covers multiple accounts. B013, B014 and B027 retain parallel and over-10-GB fixtures, disk saturation and benchmarking. |
| [Nemo automation](../testing/nemo-extension-automation-complete.md), [Python coverage](../testing/nemo-extension-python-tests-complete.md), [extension review](../reports/2025-11-12-task-13.5-nemo-extension.md) and [test inventory](../../internal/nemo/TEST_COVERAGE_IMPLEMENTATION.md) | B022 must verify real clients, path mapping, delayed discovery, absent services and signal sequences. Screenshot and coverage reporting belong to B021. |
| [Status lookup](../fixes/task-41-dbus-getfilestatus-fix.md), [discovery](../fixes/task-42-summary.md), [xattrs](../fixes/task-43-summary.md) and [performance](../fixes/task-44-summary.md) | B022 covers batch lookup, concurrent attributes, size limits and latency. B037 retains runtime registry, locking, stale discovery cleanup and optional attribute persistence. B035 covers FAQ, diagrams and tutorials. B030 evaluates adaptive TTL and negative lookup caching. |
| [Cache follow-ups](../fixes/cache-invalidation-etag-fix.md), [cache verification](../reports/verification-phase8-summary.md) | Use the CACHE dispositions above. Evaluate partial or proactive invalidation under B030 only after B005 protects pending edits. Out-of-sync notification belongs to B010. |

## Documentation and branch review follow-up

The [reconciliation](../updates/2026-12-23-documentation-reconciliation.md) advances B035. Keep the following checks open under R004.

- B018 — [Local migration fixtures](../updates/2026-12-23-branch-consolidation.md) cover old fallbacks, invalid replacements and different account identities. Verify live refresh and launcher discovery. Test authentication-only mode when sign-in fails after removing legacy credentials.
- B023 — [Test account discovery](../../scripts/setup-auth-reference.sh) now covers nested paths and rejects ambiguous selection in synthetic tests. Confirm the disposable account before any live test and verify token renewal with the file bind mount.
- B024 — GitHub reported two moderate [Dependabot alerts](https://github.com/Auriora/OneMount/security/dependabot) during consolidation. Confirm affected versions and track remediation. Distinguish permissions on token JSON from encryption at rest when reviewing token protection.
