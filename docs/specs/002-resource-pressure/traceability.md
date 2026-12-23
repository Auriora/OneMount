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
| T005 | Requirement 5 | AC1 | design.md#requirement-coverage | B017, CP-005 | Build ID, fault timeline, daily resource trends, independent downloads and live conflict checks by account type, rollback exercise and signed disposition | docs/1-requirements/srs/3-specific-requirements.md | D001 |
| T006 | Requirement 1, Requirement 2, Requirement 3, Requirement 4, Requirement 5 | AC1 | design.md#validation-strategy | Documentation and rollout | Evidence review | docs/4-testing/manual-crash-recovery-testing.md | D001 |

## Requirement To Delivery Matrix

| Requirement | Priority | Acceptance Criteria | Design Sections | Tasks | Verification | Durable Targets | Coverage State | Residual Destination |
|---|---|---|---|---|---|---|---|---|
| Requirement 1 | should-have | AC1 | design.md#requirement-coverage | T001, T006 | Peak buffer and RSS series with queue saturation and small foreground edits | docs/1-requirements/srs/3-specific-requirements.md | complete | none |
| Requirement 2 | should-have | AC1 | design.md#requirement-coverage | T002, T006 | Reserved and available byte measurements plus export comparisons | docs/1-requirements/srs/3-specific-requirements.md | complete | none |
| Requirement 3 | should-have | AC1 | design.md#requirement-coverage | T003, T006 | Four victim and swap combinations plus a no-pressure control | docs/1-requirements/srs/3-specific-requirements.md | complete | none |
| Requirement 4 | should-have | AC1 | design.md#requirement-coverage | T004, T006 | Race-enabled stress report with worker counts, lock waits and timeout results | docs/1-requirements/srs/3-specific-requirements.md | complete | none |
| Requirement 5 | must-have | AC1 | design.md#requirement-coverage | T005, T006 | Build ID, fault timeline, daily resource trends, independent downloads and live conflict checks by account type, rollback exercise and signed disposition | docs/1-requirements/srs/3-specific-requirements.md | complete | none |

## Correctness Property Coverage

| Property | Requirements | Design Sections | Tasks | Tests Or Verification | Residual Risk |
|---|---|---|---|---|---|
| CP-001 | Requirement 1 | design.md#requirement-coverage | T001 | Peak buffer and RSS series with queue saturation and small foreground edits | Long-term RSS pending D001 |
| CP-002 | Requirement 2 | design.md#requirement-coverage | T002 | Reserved and available byte measurements plus export comparisons | External writers can consume free space after admission |
| CP-003 | Requirement 3 | design.md#requirement-coverage | T003 | Four victim and swap combinations plus a no-pressure control | Injected exits do not identify the original cause |
| CP-004 | Requirement 4 | design.md#requirement-coverage | T004 | Race-enabled stress report with worker counts, lock waits and timeout results | Blocked transfers and queued cancellation verified locally |
| CP-005 | Requirement 5 | design.md#requirement-coverage | T005 | Build ID, fault timeline, daily resource trends, independent downloads and live conflict checks by account type, rollback exercise and signed disposition | Blocked on R004 and live qualification |

## Design To Implementation Matrix

| Design Section | Requirements | Tasks | Interfaces Or Files | Verification | Coverage State | Residual Destination |
|---|---|---|---|---|---|---|
| design.md#requirement-coverage | Requirement 1 | T001 | internal/fs/upload_manager.go, internal/fs/download_manager.go, internal/fs/upload_session.go | Peak buffer and RSS series with queue saturation and small foreground edits | complete | none |
| design.md#requirement-coverage | Requirement 2 | T002 | internal/fs/cache.go, internal/fs/content_cache.go, internal/fs/file_operations.go | Reserved and available byte measurements plus export comparisons | complete | none |
| design.md#requirement-coverage | Requirement 3 | T003 | internal/fs/pressure_process_test.go | Four victim and swap combinations plus a no-pressure control | complete | none |
| design.md#requirement-coverage | Requirement 4 | T004 | internal/fs/mutation_queue.go, internal/fs/download_manager.go, internal/fs/upload_manager.go | Race-enabled stress report with worker counts, lock waits and timeout results | complete | none |
| design.md#requirement-coverage | Requirement 5 | T005 | docs/4-testing/resource-pressure-qualification.md | Build ID, fault timeline, daily resource trends, independent downloads and live conflict checks by account type, rollback exercise and signed disposition | complete | none |

## Open Decision Impact

| Decision ID | Blocks | Affected Requirements | Affected Tasks | Resolution Needed |
|---|---|---|---|---|
| D001 | Production rollout | Requirement 1 | T001, T005, T006 | Freeze host-specific RSS range and sampling interval before live qualification |

## Maintenance Notes

Update task and property mappings when scope changes. Record the D001 decision in [design](design.md#open-questions) and attach the resulting test evidence before release review.
