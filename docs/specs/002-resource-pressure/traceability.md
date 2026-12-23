---
title: Resource pressure and production qualification traceability
doc_type: spec
artifact_type: traceability
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Traceability Matrix

## Task To Context Matrix

Coverage describes allocation to design, tasks and verification only. See [verification](verification.md) for the local results and pending live qualification. See [requirements](requirements.md), [design](design.md) and [tasks](tasks.md). Each property is scoped to this package.

| Task ID | Requirements | Acceptance Criteria | Design Sections | Change Impact | Verification | Durable Targets | Open Decisions |
|---|---|---|---|---|---|---|---|
| T001 | Requirement 1 | AC1 | design.md#requirement-coverage | B013, CP-001 | Peak buffer and RSS series with queue saturation and small foreground edits | docs/1-requirements/srs/3-specific-requirements.md | D001 |
| T002 | Requirement 2 | AC1 | design.md#requirement-coverage | B014, CP-002 | Reserved and available byte measurements plus export comparisons | docs/1-requirements/srs/3-specific-requirements.md | none |
| T003 | Requirement 3 | AC1 | design.md#requirement-coverage | B015, CP-003 | Four victim and swap combinations plus a no-pressure control | docs/1-requirements/srs/3-specific-requirements.md | none |
| T004 | Requirement 4 | AC1 | design.md#requirement-coverage | B016, CP-004 | Race-enabled stress report with worker counts, lock waits and timeout results | docs/1-requirements/srs/3-specific-requirements.md | none |
| T005.1 | Requirement 5 | AC1 | design.md#requirement-coverage | B017, CP-005 | Define account isolation, fault scenarios, independent readback, stop rules, resource sampling and rollback. | docs/4-testing/resource-pressure-qualification.md | none |
| T005.2 | Requirement 5 | AC1 | design.md#requirement-coverage | B017, CP-005 | Profile representative editing, directory details, transfer saturation and drain cycles with swap enabled and disabled in isolated workloads. | docs/4-testing/resource-pressure-qualification.md | D001 |
| T005.9 | Requirement 5 | AC1 | design.md#qualification-sequence | B017, CP-005 | Repeat the isolated workload with the proposed CLI and a representative synthetic cache under both swap settings. Compare idle and post-drain RSS, growth, swap use and latency with the baseline. | docs/4-testing/resource-pressure-qualification.md | D001 |
| T005.10 | Requirement 5 | AC1 | design.md#qualification-sequence | B017, CP-005 | Review candidate measurements and record explicit approval of the host class, idle and post-drain RSS limits, growth allowance, swap ceilings and sampling interval before freeze. | docs/4-testing/resource-pressure-qualification.md | D001 |
| T005.6 | Requirement 5 | AC1 | design.md#qualification-sequence | B017, CP-005 | Keep the candidate mount outside disposable probes and verify the operator controls. Verify mount and account identity before writes. Schedule real editor actions, capture expected generations independently, verify cloud bytes without the mount and record heartbeat, deadlines, resources and alerts. | docs/4-testing/resource-pressure-qualification.md | none |
| T005.7 | Requirement 5 | AC1 | design.md#qualification-sequence | B017, CP-005 | Compress the schedule in isolated fixtures. Detect a stale save even when local and remote agree, missed heartbeat, unmount, scheduler interruption and skipped probe. Prove a fault restart leaves the continuity mount intact. | docs/4-testing/resource-pressure-qualification.md | none |
| T005.3 | Requirement 5 | AC1 | design.md#requirement-coverage | B017, CP-005 | Require Spec 003 T008 clearance, approved disposable account classes, second client, synthetic workspace, allowed operations and duration. Provision and review the [site bindings](../../4-testing/qualification-runner.md#site-bindings). Freeze both lanes, cadence, deadlines, commit, binary digest, image, editor versions, cache format, mount settings, D001 limits, stopped cache backup and recovery build. | docs/4-testing/resource-pressure-qualification.md | D001 |
| T005.8 | Requirement 5 | AC1 | design.md#qualification-sequence | B017, CP-005 | With explicit authorization verify a mounted OnlyOffice edit of each format, independent remote bytes, delayed publication and reconnect per supported class. Confirm alerts and identity isolation. | docs/4-testing/resource-pressure-qualification.md | D001 |
| T005.4 | Requirement 5 | AC1 | design.md#requirement-coverage | B017, CP-005 | Reconcile all scheduled operations and observations over 168 hours on a persistent continuity mount with a separate fault mount. Exercise the mounted editing and fault scenarios in the [runbook](../../4-testing/resource-pressure-qualification.md#seven-consecutive-days) per account type including offline and idle cycles, renewal, throttling, process exits, disk refusal, conditional and multi-chunk publication, competing edits and ambiguous responses. Independently download published bytes and verify both conflict generations. Block unsafe replacement. Require zero lost acknowledgements, false confirmations, unexplained hangs or unbounded growth. Each fault must yield verified bytes or visible recovery. Stop on failure or a gap and restart the full window after remediation. | docs/4-testing/resource-pressure-qualification.md | D001 |
| T005.5 | Requirement 5 | AC1 | design.md#requirement-coverage | B017, CP-005 | Use a duplicate stopped cache to test legacy migration, incompatible rollback and recovery without risking the original. Verify offline startup, forced unmount, reboot, export and independent readback. | docs/4-testing/resource-pressure-qualification.md | none |
| T006 | Requirement 1, Requirement 2, Requirement 3, Requirement 4, Requirement 5 | AC1 | design.md#validation-strategy | Documentation and rollout | Evidence review | docs/4-testing/manual-crash-recovery-testing.md | D001 |

## Requirement To Delivery Matrix

| Requirement | Priority | Acceptance Criteria | Design Sections | Tasks | Verification | Durable Targets | Coverage State | Residual Destination |
|---|---|---|---|---|---|---|---|---|
| Requirement 1 | should-have | AC1 | design.md#requirement-coverage | T001, T006 | Peak buffer and RSS series with queue saturation and small foreground edits | docs/1-requirements/srs/3-specific-requirements.md | complete | none |
| Requirement 2 | should-have | AC1 | design.md#requirement-coverage | T002, T006 | Reserved and available byte measurements plus export comparisons | docs/1-requirements/srs/3-specific-requirements.md | complete | none |
| Requirement 3 | should-have | AC1 | design.md#requirement-coverage | T003, T006 | Four victim and swap combinations plus a no-pressure control | docs/1-requirements/srs/3-specific-requirements.md | complete | none |
| Requirement 4 | should-have | AC1 | design.md#requirement-coverage | T004, T006 | Race-enabled stress report with worker counts, lock waits and timeout results | docs/1-requirements/srs/3-specific-requirements.md | complete | none |
| Requirement 5 | must-have | AC1 | design.md#requirement-coverage | T005.1, T005.2, T005.9, T005.10, T005.6, T005.7, T005.3, T005.8, T005.4, T005.5, T006 | Build ID, fault timeline, daily resource trends, independent downloads and live conflict checks by account type, rollback exercise and signed disposition | docs/1-requirements/srs/3-specific-requirements.md | complete | none |

## Correctness Property Coverage

| Property | Requirements | Design Sections | Tasks | Tests Or Verification | Residual Risk |
|---|---|---|---|---|---|
| CP-001 | Requirement 1 | design.md#requirement-coverage | T001 | Peak buffer and RSS series with queue saturation and small foreground edits | Long-term RSS pending D001 |
| CP-002 | Requirement 2 | design.md#requirement-coverage | T002 | Reserved and available byte measurements plus export comparisons | External writers can consume free space after admission |
| CP-003 | Requirement 3 | design.md#requirement-coverage | T003 | Four victim and swap combinations plus a no-pressure control | Injected exits do not identify the original cause |
| CP-004 | Requirement 4 | design.md#requirement-coverage | T004 | Race-enabled stress report with worker counts, lock waits and timeout results | Blocked transfers and queued cancellation verified locally |
| CP-005 | Requirement 5 | design.md#requirement-coverage | T005.1, T005.2, T005.9, T005.10, T005.6, T005.7, T005.3, T005.8, T005.4, T005.5 | Build ID, fault timeline, daily resource trends, independent downloads and live conflict checks by account type, rollback exercise and signed disposition | Blocked on R004 and live qualification |

## Design To Implementation Matrix

| Design Section | Requirements | Tasks | Interfaces Or Files | Verification | Coverage State | Residual Destination |
|---|---|---|---|---|---|---|
| design.md#requirement-coverage | Requirement 1 | T001 | internal/fs/upload_manager.go, internal/fs/download_manager.go, internal/fs/upload_session.go | Peak buffer and RSS series with queue saturation and small foreground edits | complete | none |
| design.md#requirement-coverage | Requirement 2 | T002 | internal/fs/cache.go, internal/fs/content_cache.go, internal/fs/file_operations.go | Reserved and available byte measurements plus export comparisons | complete | none |
| design.md#requirement-coverage | Requirement 3 | T003 | internal/fs/pressure_process_test.go | Four victim and swap combinations plus a no-pressure control | complete | none |
| design.md#requirement-coverage | Requirement 4 | T004 | internal/fs/mutation_queue.go, internal/fs/download_manager.go, internal/fs/upload_manager.go | Race-enabled stress report with worker counts, lock waits and timeout results | complete | none |
| design.md#requirement-coverage | Requirement 5 | T005.1, T005.2, T005.9, T005.10, T005.6, T005.7, T005.3, T005.8, T005.4, T005.5 | internal/fs/pressure_host_test.go, scripts/profile-qualification-host.sh, docker/compose/docker-compose.pressure.yml, scripts/qualification/runner.py, scripts/qualification/rehearsal.py, scripts/qualification/mounted_rehearsal.py, scripts/qualification/test_runner.py, internal/fs/qualification_test.go, scripts/onlyoffice-save-probe.sh, docs/4-testing/resource-pressure-qualification.md | Build ID, fault timeline, daily resource trends, independent downloads and live conflict checks by account type, rollback exercise and signed disposition | complete | none |

## Open Decision Impact

| Decision ID | Blocks | Affected Requirements | Affected Tasks | Resolution Needed |
|---|---|---|---|---|
| D001 | Production rollout | Requirement 1, Requirement 5 | T001, T005.2, T005.9, T005.10, T005.3, T005.8, T005.4, T006 | Approval deferred until local candidate testing. Agree RSS limits, swap ceiling and sampling before T005.3 freeze |

## Maintenance Notes

Complete coverage means every requirement has a mapped check. See [verification](verification.md) for execution status. Record the D001 decision in [design](design.md#open-questions) and attach the resulting test evidence before release review.
