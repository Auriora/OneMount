---
title: Release readiness traceability
doc_type: spec
artifact_type: traceability
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Traceability Matrix

## Task To Context Matrix

| Task ID | Requirements | Acceptance Criteria | Design Sections | Change Impact | Verification | Durable Targets | Open Decisions |
|---|---|---|---|---|---|---|---|
| T001.1 | Requirement 1 | AC1 | design.md#requirement-coverage | B018, CP-001 | Reject failed replacement, preserve the prior login and select only the intended registered identity. Verify migration, encoding and concurrent renewal with synthetic logins. | docs/4-testing/release-readiness.md | none |
| T001.2 | Requirement 1 | AC1 | design.md#requirement-coverage | B018, CP-001 | After D001 approval, migrate a representative older cache and verify launcher discovery, failed replacement, renewal and restart for two isolated disposable accounts. | docs/4-testing/release-readiness.md | D001 |
| T002 | Requirement 2 | AC1 | design.md#requirement-coverage | B019, CP-002 | Compare literal expected vectors, failure cases and the Docker runner selection against the historical inventories | docs/4-testing/release-readiness.md | none |
| T003.1 | Requirement 3 | AC1 | design.md#requirement-coverage | B020, CP-003 | Check every name, zero payloads and no additional warm requests in both traversal modes. Require retained heap growth below 20% and cached p99 below 50 ms. Verify mounted stat and open identity. | docs/4-testing/release-readiness.md | none |
| T003.2 | Requirement 3 | AC1 | design.md#requirement-coverage | B020, CP-003 | Exercise representative IDs, deeper trees, repeated details views and edits with constrained memory and swap. Measure peak and post-drain RSS, queue drain, heap and cached latency against the agreed limits. | docs/4-testing/release-readiness.md | none |
| T003.3 | Requirement 3 | AC1 | design.md#requirement-coverage | B020, CP-003 | After D001 approval, compare prefetch and foreground browsing on supported desktops. Verify complete first listings, zero unsolicited payloads, request counts, cold duration, growth below 20% and cached p99 below 50 ms. | docs/4-testing/release-readiness.md | D001 |
| T004.1 | Requirement 4 | AC1 | design.md#requirement-coverage | B021, CP-004 | Observe retry after a transient 503 and compare mounted DOCX and XLSX saves, reopen, copy and disk refusal against independent fixtures. | docs/4-testing/release-readiness.md | none |
| T004.2 | Requirement 4 | AC1 | design.md#requirement-coverage | B021, CP-004 | Replace remaining timing assumptions with observed completion, reconcile shared mocks with service responses and cover the skipped empty-directory deletion and large-file serialization cases. | docs/4-testing/release-readiness.md | none |
| T004.3 | Requirement 4 | AC1 | design.md#requirement-coverage | B021, CP-004 | Map outstanding UI and property cases to executable checks, including visible failed saves, conflict and recovery states. | docs/4-testing/release-readiness.md | none |
| T005.1 | Requirement 5 | AC1 | design.md#requirement-coverage | B022, CP-005 | Exercise delayed discovery, virtual metadata, xattrs and status fallback on a private bus. Verify a pending edit emblem in real Nemo. | docs/4-testing/release-readiness.md | none |
| T005.2 | Requirement 5 | AC1 | design.md#requirement-coverage | B022, CP-005 | Interrupt and restart the service under a real desktop client. Verify discovery, signal order, status convergence, virtual metadata and xattrs across the outage. | docs/4-testing/release-readiness.md | none |
| T005.3 | Requirement 5 | AC1 | design.md#requirement-coverage | B022, CP-005 | With D001 approval exercise two isolated mounts and concurrent desktop clients. Verify no cross-account status and compare single, concurrent and batch timings. | docs/4-testing/release-readiness.md | D001 |
| T005.4 | Requirement 5 | AC1 | design.md#requirement-coverage | B022, CP-005 | Compare two synthetic FUSE mounts with matching paths, distinct statuses and concurrent desktop clients. Measure sequential, concurrent and batch latency per mount. | docs/4-testing/release-readiness.md | none |
| T006.1 | Requirement 6 | AC1 | design.md#requirement-coverage | B023, CP-006 | Characterize stale file binds and fresh probes. Compare independently built archives and packages from the same source and verify offline installation and removal. | docs/4-testing/release-readiness.md | none |
| T006.2 | Requirement 6 | AC1 | design.md#requirement-coverage | B023, CP-006 | Resolve the Debian revision warning, compare two clean builds of the current revision, then verify install, user service activation and removal in isolation. | docs/4-testing/release-readiness.md | none |
| T006.3 | Requirement 6 | AC1 | design.md#requirement-coverage | B023, CP-006 | Verify hosted timeouts, failure propagation, credential isolation and artifact selection for the reviewed revision. Review debugedit DWARF diagnostics and user service cleanup during upgrade or removal on a full systemd host. | docs/4-testing/release-readiness.md | none |
| T007.1 | Requirement 7 | AC1 | design.md#requirement-coverage | B024, CP-007 | Check owner-only mode, synthetic replacement and failed rotation. Verify static checks and module integrity. | docs/4-testing/release-readiness.md | none |
| T007.2 | Requirement 7 | AC1 | design.md#requirement-coverage | B024, CP-007 | Review dependency maintenance, diagnostic redaction and audit logging on success and failure with synthetic inputs. | docs/4-testing/release-readiness.md | none |
| T008 | Requirement 8 | AC1 | design.md#requirement-coverage | R004, CP-008 | Review B018–B024 evidence, privacy and outstanding conditions with maintainers before Spec 002 T005.3 | docs/4-testing/release-readiness.md | D001 |

## Requirement To Delivery Matrix

| Requirement | Priority | Acceptance Criteria | Design Sections | Tasks | Verification | Durable Targets | Coverage State | Residual Destination |
|---|---|---|---|---|---|---|---|---|
| Requirement 1 | must-have | AC1 | design.md#requirement-coverage | T001.1, T001.2 | Test cancelled sign-in, encoded redirects, account migration and expiry against fixtures before disposable live verification | docs/4-testing/release-readiness.md | complete | B018 |
| Requirement 2 | must-have | AC1 | design.md#requirement-coverage | T002 | Compare literal expected vectors, failure cases and the Docker runner selection against the historical inventories | docs/4-testing/release-readiness.md | complete | B019 |
| Requirement 3 | must-have | AC1 | design.md#requirement-coverage | T003.1, T003.2, T003.3 | Compare both traversal modes, verify mounted enumeration, stat and open identity, check file managers and document configuration and ADR-003 | docs/4-testing/release-readiness.md | complete | B020 |
| Requirement 4 | must-have | AC1 | design.md#requirement-coverage | T004.1, T004.2, T004.3 | Reproduce timing failures and compare mounted editor output with an independent fixture, tracking remaining UI and property cases | docs/4-testing/release-readiness.md | complete | B021 |
| Requirement 5 | must-have | AC1 | design.md#requirement-coverage | T005.1, T005.2, T005.3, T005.4 | Use a private session bus, real client checks, virtual files, status transitions and xattr boundary tests | docs/4-testing/release-readiness.md | complete | B022 |
| Requirement 6 | must-have | AC1 | design.md#requirement-coverage | T006.1, T006.2, T006.3 | Check synthetic renewal, wrapper exit behavior, build inputs, repeated artifact digests and CI evidence | docs/4-testing/release-readiness.md | complete | B023 |
| Requirement 7 | must-have | AC1 | design.md#requirement-coverage | T007.1, T007.2 | Exercise synthetic replacement and log checks, run static checks and reconcile maintainer-supplied dependency status | docs/4-testing/release-readiness.md | complete | B024 |
| Requirement 8 | must-have | AC1 | design.md#requirement-coverage | T008 | Review B018–B024 evidence, privacy and outstanding conditions with maintainers before Spec 002 T005.3 | docs/4-testing/release-readiness.md | complete | R004 |

## Correctness Property Coverage

| Property | Requirements | Design Sections | Tasks | Tests Or Verification | Residual Risk |
|---|---|---|---|---|---|
| CP-001 | Requirement 1 | design.md#requirement-coverage | T001.1, T001.2 | Test cancelled sign-in, encoded redirects, account migration and expiry against fixtures before disposable live verification | B018 pending review |
| CP-002 | Requirement 2 | design.md#requirement-coverage | T002 | Compare literal expected vectors, failure cases and the Docker runner selection against the historical inventories | Local inventory verified, review under T008 |
| CP-003 | Requirement 3 | design.md#requirement-coverage | T003.1, T003.2, T003.3 | Compare both traversal modes, verify mounted enumeration, stat and open identity, check file managers and document configuration and ADR-003 | B020 normal and race builds passed locally, controlled pressure passed, live desktop review pending |
| CP-004 | Requirement 4 | design.md#requirement-coverage | T004.1, T004.2, T004.3 | Reproduce timing failures and compare mounted editor output with an independent fixture, tracking remaining UI and property cases | B021 passed locally, live service checks under B017 and release review under T008 |
| CP-005 | Requirement 5 | design.md#requirement-coverage | T005.1, T005.2, T005.3, T005.4 | Use a private session bus, real client checks, virtual files, status transitions and xattr boundary tests | B022 pending review |
| CP-006 | Requirement 6 | design.md#requirement-coverage | T006.1, T006.2, T006.3 | Check synthetic renewal, wrapper exit behavior, build inputs, repeated artifact digests and CI evidence | B023 pending review |
| CP-007 | Requirement 7 | design.md#requirement-coverage | T007.1, T007.2 | Exercise synthetic replacement and log checks, run static checks and reconcile maintainer-supplied dependency status | B024 pending review |
| CP-008 | Requirement 8 | design.md#requirement-coverage | T008 | Review B018–B024 evidence, privacy and outstanding conditions with maintainers before Spec 002 T005.3 | R004 pending review |

## Design To Implementation Matrix

| Design Section | Requirements | Tasks | Interfaces Or Files | Verification | Coverage State | Residual Destination |
|---|---|---|---|---|---|---|
| design.md#requirement-coverage | Requirement 1 | T001.1, T001.2 | internal/graph/oauth2.go, internal/config/mounts.go, cmd/onemount/main.go | Test cancelled sign-in, encoded redirects, account migration and expiry against fixtures before disposable live verification | complete | B018 |
| design.md#requirement-coverage | Requirement 2 | T002 | internal/graph/hash_functions_test.go, scripts/test-inventory/main.go, tests/system/auth_system_test.go | Compare literal expected vectors, failure cases and the Docker runner selection against the historical inventories | complete | B019 |
| design.md#requirement-coverage | Requirement 3 | T003.1, T003.2, T003.3 | internal/fs/prefetch.go, internal/fs/metadata_priority.go, internal/fs/listing.go, internal/fs/dir_operations.go, internal/fs/metadata_operations.go, internal/metadata/store.go, internal/fs/release_listing_test.go, internal/fs/pressure_host_test.go | Compare both traversal modes, verify mounted enumeration, stat and open identity, check file managers and document configuration and ADR-003 | complete | B020 |
| design.md#requirement-coverage | Requirement 4 | T004.1, T004.2, T004.3 | internal/fs/download_manager_integration_test.go, internal/fs/download_manager.go, tests/system/mount_system_test.go, internal/fs/comprehensive_integration_test.go, internal/fs/dir_operations_test.go, internal/fs/download_status_test.go, internal/fs/etag_diagnostic_with_progress_test.go, internal/fs/etag_validation_fixed_test.go, internal/fs/etag_validation_safe_test.go, internal/fs/etag_validation_timeout_fixed_test.go, internal/fs/fs_integration_test.go, internal/fs/upload_conflict_integration_test.go, internal/fs/upload_large_file_integration_test.go, internal/fs/upload_manager_integration_test.go, internal/fs/upload_manager_test.go, internal/fs/upload_retry_integration_test.go, internal/fs/upload_signal_integration_test.go, internal/fs/upload_signal_test.go, internal/fs/upload_small_file_integration_test.go, internal/graph/mock_graph.go, internal/fs/offline_property_test.go, internal/fs/recovery_test.go, internal/fs/recovery_desktop_test.go, internal/fs/onlyoffice_test.go, internal/fs/flush_errors_test.go, internal/fs/state_property_test.go, scripts/onlyoffice-save-probe.sh | Reproduce timing failures and compare mounted editor output with an independent fixture, tracking remaining UI and property cases | complete | B021 |
| design.md#requirement-coverage | Requirement 5 | T005.1, T005.2, T005.3, T005.4 | internal/fs/dbus.go, internal/nemo, internal/fs/cache.go | Use a private session bus, real client checks, virtual files, status transitions and xattr boundary tests | complete | B022 |
| design.md#requirement-coverage | Requirement 6 | T006.1, T006.2, T006.3 | scripts/build-deb-package.sh, .github/workflows/build-packages.yml, scripts/timeout-test-wrapper.sh | Check synthetic renewal, wrapper exit behavior, build inputs, repeated artifact digests and CI evidence | complete | B023 |
| design.md#requirement-coverage | Requirement 7 | T007.1, T007.2 | internal/graph/oauth2.go, go.mod | Exercise synthetic replacement and log checks, run static checks and reconcile maintainer-supplied dependency status | complete | B024 |
| design.md#requirement-coverage | Requirement 8 | T008 | docs/roadmap/README.md, docs/backlog/README.md | Review B018–B024 evidence, privacy and outstanding conditions with maintainers before Spec 002 T005.3 | complete | R004 |

## Open Decision Impact

| Decision ID | Blocks | Affected Requirements | Affected Tasks | Resolution Needed |
|---|---|---|---|---|
| D001 | Live qualification | Requirement 1, Requirement 3, Requirement 5, Requirement 8 | T001.2, T003.3, T005.3, T008 | Confirm disposable account coverage, authorized operations and reviewer |

## Maintenance Notes

Complete coverage denotes a mapped check. See [task status](tasks.md) and [verification](verification.md) for execution.
