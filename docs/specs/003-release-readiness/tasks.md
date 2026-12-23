---
title: Release readiness tasks
doc_type: spec
artifact_type: tasks
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Tasks

Read [requirements](requirements.md) and [design](design.md) together. The original IDs identify work groups. Each numbered subtask has a single outcome. Completed checks apply only to the [recorded scope](verification.md). Open live checks require D001 authorization. The production hold remains in effect.

## Task Dependency Graph

| Backlog | Complete | Open |
|---|---|---|
| B018 | T001.1 | T001.2 |
| B019 | T002 | — |
| B020 | T003.1, T003.2 | T003.3 |
| B021 | T004.1, T004.2, T004.3 | — |
| B022 | T005.1, T005.2, T005.4 | T005.3 |
| B023 | T006.1, T006.2 | T006.3 |
| B024 | T007.1 | T007.2 |

T008 reviews all seven groups before [Spec 002 candidate freeze](../002-resource-pressure/tasks.md). Independent local work can continue while live access is unresolved.

## Implementation and verification

### T001 Preserve account identity during sign-in and renewal

- [x] T001.1 Verify account selection and renewal with fixtures
  - Depends on: none
  - Requirement: Requirement 1, AC1
  - Property: CP-001
  - Files: `internal/graph/oauth2.go`, `internal/config/mounts.go`, `cmd/onemount/main.go`
  - Acceptance: Reject failed replacement, preserve the prior login and select only the intended registered identity. Verify migration, encoding and concurrent renewal with synthetic logins.
  - Evidence: Docker race selection in internal/graph passed 28 checks including rejected corrupt registries, failed login, retained fallback, account registry lookup, encoded form exchange and concurrent renewal. Live checks are tracked in T001.2.

- [ ] T001.2 Verify launcher discovery and live account isolation
  - Depends on: T001.1
  - Requirement: Requirement 1, AC1
  - Property: CP-001
  - Files: `internal/graph/oauth2.go`, `internal/config/mounts.go`, `cmd/onemount/main.go`
  - Acceptance: After D001 approval, migrate a representative older cache and verify launcher discovery, failed replacement, renewal and restart for two isolated disposable accounts.
  - Evidence: Pending. Record identity selection and persistence outcomes without personal details.

### B019 Test inventory

- [x] T002 Reconcile test classifications and checksum evidence
  - Depends on: none
  - Requirement: Requirement 2, AC1
  - Property: CP-002
  - Files: `internal/graph/hash_functions_test.go`, `scripts/test-inventory/main.go`, `tests/system/auth_system_test.go`
  - Approach: Compare literal expected vectors, failure cases and the Docker runner selection against the historical inventories.
  - Acceptance: When a test suite selects offline cases, exclude interactive authentication, inventory runnable cases separately from helpers and assert independent content and checksum vectors.
  - Evidence: Docker go run ./scripts/test-inventory separated 860 Go test signatures from six Test-prefixed helpers or hooks at the final census. Three Graph checksum checks and five QuickXOR vector checks passed. The six live tests in tests/system skipped without opt-in, with no prompts or account access.

### T003 Measure first listing and directory prefetch

- [x] T003.1 Measure synthetic listings and mounted file identity
  - Depends on: none
  - Requirement: Requirement 3, AC1
  - Property: CP-003
  - Files: `internal/fs/prefetch.go`, `internal/fs/metadata_priority.go`, `internal/fs/listing.go`, `internal/fs/dir_operations.go`, `internal/fs/metadata_operations.go`, `internal/metadata/store.go`, `internal/fs/release_listing_test.go`
  - Acceptance: Check every name, zero payloads and no additional warm requests in both traversal modes. Require retained heap growth below 20% and cached p99 below 50 ms. Verify mounted stat and open identity.
  - Evidence: TestIT_FS_ReleaseListing and TestIT_FS_OnDemandListing passed at 100, 1000 and 10000 files in normal and race builds. At 10000 files normal prefetch heap grew from 1670816 to 1824232 bytes with 3.043 ms p99. TestIT_FS_ListingMount preserved kernel identity and bytes. See [measurements](verification.md#final-build-comparison).

- [x] T003.2 Measure mounted browsing under controlled pressure
  - Depends on: T003.1
  - Requirement: Requirement 3, AC1
  - Property: CP-003
  - Files: `internal/fs/listing.go`, `internal/fs/pressure_host_test.go`, `internal/fs/release_listing_test.go`
  - Acceptance: Exercise representative IDs, deeper trees, repeated details views and edits with constrained memory and swap. Measure peak and post-drain RSS, queue drain, heap and cached latency against the agreed limits.
  - Evidence: TestIT_FS_ListingPressure passed both Docker swap profiles. Four-level mounted scans verified 1000 attributes and edits. Maximum retained growth was 13.2% rounded up and cached p99 was 6.96 ms. See [measurements](../../updates/2026-12-23-browsing-and-save-checks.md#mounted-pressure).

- [ ] T003.3 Verify file managers against the live service
  - Depends on: T003.1
  - Requirement: Requirement 3, AC1
  - Property: CP-003
  - Files: `internal/fs/prefetch.go`, `internal/fs/metadata_priority.go`, `internal/fs/listing.go`, `internal/fs/dir_operations.go`, `internal/fs/metadata_operations.go`, `internal/metadata/store.go`, `internal/fs/release_listing_test.go`
  - Acceptance: After D001 approval, compare prefetch and foreground browsing on supported desktops. Verify complete first listings, zero unsolicited payloads, request counts, cold duration, growth below 20% and cached p99 below 50 ms.
  - Evidence: Pending. Record desktop versions, configuration and ADR-003 review.

### T004 Exercise deterministic integration and desktop workflows

- [x] T004.1 Verify retry, mounted replay and editor failure handling
  - Depends on: none
  - Requirement: Requirement 4, AC1
  - Property: CP-004
  - Files: `internal/fs/download_manager_integration_test.go`, `internal/fs/download_manager.go`, `tests/system/mount_system_test.go`
  - Acceptance: Observe retry after a transient 503 and compare mounted DOCX and XLSX saves, reopen, copy and disk refusal against independent fixtures.
  - Evidence: Five download checks, the mounted system fixture, OnlyOffice and replay passed with simulated Graph. Disk refusal preserved both earlier revisions. See [desktop evidence](verification.md#final-build-comparison).

- [x] T004.2 Finish deterministic integration and shared fixtures
  - Depends on: T004.1
  - Requirement: Requirement 4, AC1
  - Property: CP-004
  - Files: `internal/fs/comprehensive_integration_test.go`, `internal/fs/dir_operations_test.go`, `internal/fs/download_status_test.go`, `internal/fs/etag_diagnostic_with_progress_test.go`, `internal/fs/etag_validation_fixed_test.go`, `internal/fs/etag_validation_safe_test.go`, `internal/fs/etag_validation_timeout_fixed_test.go`, `internal/fs/fs_integration_test.go`, `internal/fs/upload_conflict_integration_test.go`, `internal/fs/upload_large_file_integration_test.go`, `internal/fs/upload_manager_integration_test.go`, `internal/fs/upload_manager_test.go`, `internal/fs/upload_retry_integration_test.go`, `internal/fs/upload_signal_integration_test.go`, `internal/fs/upload_signal_test.go`, `internal/fs/upload_small_file_integration_test.go`, `internal/graph/mock_graph.go`
  - Acceptance: Replace remaining timing assumptions with observed completion, reconcile shared mocks with service responses and cover the skipped empty-directory deletion and large-file serialization cases.
  - Evidence: Docker race selections passed directory deletion, 100 MiB plus one byte journal restart and publication, retry, cancellation, progress, signal and shared Graph checks. See [selections and failures](../../updates/2026-12-23-browsing-and-save-checks.md#reproduction).

- [x] T004.3 Verify remaining UI and property coverage
  - Depends on: T004.1
  - Requirement: Requirement 4, AC1
  - Property: CP-004
  - Files: `internal/fs/offline_property_test.go`, `internal/fs/recovery_test.go`, `internal/fs/recovery_desktop_test.go`, `internal/fs/onlyoffice_test.go`, `internal/fs/flush_errors_test.go`, `internal/fs/state_property_test.go`, `scripts/onlyoffice-save-probe.sh`
  - Acceptance: Map outstanding UI and property cases to executable checks, including visible failed saves, conflict and recovery states.
  - Evidence: TestIT_FS_OnlyOfficeFullDisk passed for DOCX and XLSX with both warnings inspected. RecoveryDesktop, RecoveryConflict and 30 offline scenarios passed alongside the selected state properties. See [workflow evidence](../../updates/2026-12-23-browsing-and-save-checks.md#integration-and-desktop-evidence).

### T005 Verify desktop metadata and service fallback

- [x] T005.1 Verify local metadata fallback and the Nemo emblem
  - Depends on: none
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `internal/fs/dbus.go`, `internal/nemo`, `internal/fs/cache.go`
  - Acceptance: Exercise delayed discovery, virtual metadata, xattrs and status fallback on a private bus. Verify a pending edit emblem in real Nemo.
  - Evidence: Docker private bus checks passed 23 status, xattr, virtual file and fallback tests plus 11 signal and simulated Nemo checks. Warm lookup improved from 523 ms to 626 µs per request. Real Nemo accepted the pending edit emblem. 70 Python tests passed including delayed discovery. See T005.2 and T005.3.

- [x] T005.2 Verify desktop restart and signal delivery
  - Depends on: T005.1
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `internal/fs/dbus.go`, `internal/nemo`, `internal/fs/cache.go`
  - Acceptance: Interrupt and restart the service under a real desktop client. Verify discovery, signal order, status convergence, virtual metadata and xattrs across the outage.
  - Evidence: Nemo 6.0.2 on private D-Bus and FUSE saw Syncing, Error via xattr during the outage, rediscovery and Conflict in order. Volume metadata stayed readable. The Docker race selection passed 52 tests, plus 70 Python tests and online and offline volume tests. See the desktop and package update.

- [ ] T005.3 Verify concurrent live accounts and batch latency
  - Depends on: T005.1, T005.4
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `internal/fs/dbus.go`, `internal/nemo`, `internal/fs/cache.go`
  - Acceptance: With D001 approval exercise two isolated mounts and concurrent desktop clients. Verify no cross-account status and compare single, concurrent and batch timings.
  - Evidence: Pending D001 approval for two disposable accounts. Repeat the T005.4 measurements with approved live identities and record per-mount distributions.

- [x] T005.4 Measure isolated desktop clients with synthetic accounts
  - Depends on: T005.1
  - Requirement: Requirement 5, AC1
  - Property: CP-005
  - Files: `internal/fs/nemo_real_test.go`, `scripts/nemo-status-probe.sh`
  - Acceptance: Compare two synthetic FUSE mounts with matching paths, distinct statuses and concurrent desktop clients. Measure sequential, concurrent and batch latency per mount.
  - Evidence: [Two Nemo processes and two bus clients](../../updates/2026-12-23-desktop-and-package-checks.md#synthetic-concurrency) returned distinct statuses. The surviving mount answered 100 further calls. Warm batches were slower than individual local reads. T005.3 retains the original live gate.

### T006 Verify Docker and release reproducibility

- [x] T006.1 Verify local bind behavior and earlier package builds
  - Depends on: none
  - Requirement: Requirement 6, AC1
  - Property: CP-006
  - Files: `scripts/build-deb-package.sh`, `.github/workflows/build-packages.yml`, `scripts/timeout-test-wrapper.sh`
  - Acceptance: Characterize stale file binds and fresh probes. Compare independently built archives and packages from the same source and verify offline installation and removal.
  - Evidence: [Docker package checks](verification.md#desktop-and-packaging-measurements) verified stale and fresh binds. Two builds with scripts/build-deb-package.sh produced identical amd64 SHA-256 ccc3cde5d91b3bde4b9f8b155f07577880dbbc2a6edadfeb51756849fa6f8673 before the listing changes. Installation, removal and actionlint passed.

- [x] T006.2 Rebuild current packages and verify user activation
  - Depends on: T006.1
  - Requirement: Requirement 6, AC1
  - Property: CP-006
  - Files: `scripts/build-deb-package.sh`, `.github/workflows/build-packages.yml`, `scripts/timeout-test-wrapper.sh`
  - Acceptance: Resolve the Debian revision warning, compare two clean builds of the current revision, then verify install, user service activation and removal in isolation.
  - Evidence: Two clean builds of isolated input bc0d0769 reproduced all four outputs for 0.1.0rc1-1 without the Debian revision warning. A private systemd user manager activated the installed unit, mounted a synthetic offline cache, exposed volume metadata, stopped and purged cleanly apart from absent system bus diagnostics. See the desktop and package update.

- [ ] T006.3 Verify hosted CI, retained artifacts and removal hooks
  - Depends on: T006.2
  - Requirement: Requirement 6, AC1
  - Property: CP-006
  - Files: `scripts/build-deb-package.sh`, `.github/workflows/build-packages.yml`, `scripts/timeout-test-wrapper.sh`
  - Acceptance: Verify hosted timeouts, failure propagation, credential isolation and artifact selection for the reviewed revision. Review debugedit DWARF diagnostics and user service cleanup during upgrade or removal on a full systemd host.
  - Evidence: Pending. Retain the CI run reference, sanitized logs and package checksums.

### T007 Review credential handling and release maintenance

- [x] T007.1 Verify credential storage, rotation and static checks
  - Depends on: none
  - Requirement: Requirement 7, AC1
  - Property: CP-007
  - Files: `internal/graph/oauth2.go`, `go.mod`
  - Acceptance: Check owner-only mode, synthetic replacement and failed rotation. Verify static checks and module integrity.
  - Evidence: Docker go vet passed for graph, config, fs, CLI, system and inventory. go mod verify passed. Synthetic rotation, mode and failure checks passed. See T007.2.

- [ ] T007.2 Record dependency and diagnostic review
  - Depends on: T007.1
  - Requirement: Requirement 7, AC1
  - Property: CP-007
  - Files: `internal/graph/oauth2.go`, `go.mod`
  - Acceptance: Review dependency maintenance, diagnostic redaction and audit logging on success and failure with synthetic inputs.
  - Evidence: Pending. Record maintainer dispositions, evidence and owners for outstanding actions.

## Release review

- [ ] T008 Review release findings before live qualification
  - Depends on: T001.2, T002, T003.2, T003.3, T004.2, T004.3, T005.2, T005.3, T005.4, T006.2, T006.3, T007.2
  - Requirement: Requirement 8, AC1
  - Property: CP-008
  - Files: `docs/roadmap/README.md`, `docs/backlog/README.md`
  - Approach: Review B018–B024 evidence, privacy and outstanding conditions with maintainers before Spec 002 T005.3.
  - Acceptance: When the release candidate enters qualification, retain the hold until all R004 findings have evidence, owners and reviewed dispositions and route release blockers to Spec 002.
  - Evidence: Pending. Record reviewer, build, evidence, owner and disposition by backlog ID. Unresolved blockers prevent entry into live qualification.
