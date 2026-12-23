---
title: Recovery and user-visible status traceability
doc_type: spec
artifact_type: traceability
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Traceability Matrix

## Task To Context Matrix

Coverage describes allocation to design, tasks and verification only. Implementation and test evidence are pending. See [requirements](requirements.md), [design](design.md) and [tasks](tasks.md). Each property is scoped to this package.

| Task ID | Requirements | Acceptance Criteria | Design Sections | Change Impact | Verification | Durable Targets | Open Decisions |
|---|---|---|---|---|---|---|---|
| T001 | Requirement 1 | AC1 | design.md#requirement-coverage | B007, CP-001 | Retry exhaustion, expired session and duplicate callback traces | docs/1-requirements/srs/3-specific-requirements.md | none |
| T002 | Requirement 2 | AC1 | design.md#requirement-coverage | B008, CP-002 | Two consecutive cold starts at each recovery boundary including legacy records | docs/1-requirements/srs/3-specific-requirements.md | none |
| T003 | Requirement 3 | AC1 | design.md#requirement-coverage | B009, CP-003 | Two-account reconnect and refresh tests with independent remote readback | docs/1-requirements/srs/3-specific-requirements.md | none |
| T004 | Requirement 4 | AC1 | design.md#requirement-coverage | B010, CP-004 | Verify both conflict copies after restart, notification without a bus and denied cross-account operation | docs/1-requirements/srs/3-specific-requirements.md | D001 |
| T005 | Requirement 5 | AC1 | design.md#requirement-coverage | B011, CP-005 | Blocked worker and idle control with elapsed times and remount readback | docs/1-requirements/srs/3-specific-requirements.md | none |
| T006 | Requirement 6 | AC1 | design.md#requirement-coverage | B012, CP-006 | Quota, restore, disabled-history and pending-data isolation cases | docs/1-requirements/srs/3-specific-requirements.md | none |
| T007 | Requirement 1, Requirement 2, Requirement 3, Requirement 4, Requirement 5, Requirement 6 | AC1 | design.md#validation-strategy | Documentation and rollout | Evidence review | docs/4-testing/manual-crash-recovery-testing.md | D001 |

## Requirement To Delivery Matrix

| Requirement | Priority | Acceptance Criteria | Design Sections | Tasks | Verification | Durable Targets | Coverage State | Residual Destination |
|---|---|---|---|---|---|---|---|---|
| Requirement 1 | must-have | AC1 | design.md#requirement-coverage | T001, T007 | Retry exhaustion, expired session and duplicate callback traces | docs/1-requirements/srs/3-specific-requirements.md | complete | none |
| Requirement 2 | must-have | AC1 | design.md#requirement-coverage | T002, T007 | Two consecutive cold starts at each recovery boundary including legacy records | docs/1-requirements/srs/3-specific-requirements.md | complete | none |
| Requirement 3 | must-have | AC1 | design.md#requirement-coverage | T003, T007 | Two-account reconnect and refresh tests with independent remote readback | docs/1-requirements/srs/3-specific-requirements.md | complete | none |
| Requirement 4 | must-have | AC1 | design.md#requirement-coverage | T004, T007 | Verify both conflict copies after restart, notification without a bus and denied cross-account operation | docs/1-requirements/srs/3-specific-requirements.md | complete | none |
| Requirement 5 | should-have | AC1 | design.md#requirement-coverage | T005, T007 | Blocked worker and idle control with elapsed times and remount readback | docs/1-requirements/srs/3-specific-requirements.md | complete | none |
| Requirement 6 | should-have | AC1 | design.md#requirement-coverage | T006, T007 | Quota, restore, disabled-history and pending-data isolation cases | docs/1-requirements/srs/3-specific-requirements.md | complete | none |

## Correctness Property Coverage

| Property | Requirements | Design Sections | Tasks | Tests Or Verification | Residual Risk |
|---|---|---|---|---|---|
| CP-001 | Requirement 1 | design.md#requirement-coverage | T001 | Retry exhaustion, expired session and duplicate callback traces | Pending execution |
| CP-002 | Requirement 2 | design.md#requirement-coverage | T002 | Two consecutive cold starts at each recovery boundary including legacy records | Pending execution |
| CP-003 | Requirement 3 | design.md#requirement-coverage | T003 | Two-account reconnect and refresh tests with independent remote readback | Pending execution |
| CP-004 | Requirement 4 | design.md#requirement-coverage | T004 | Verify both conflict copies after restart, notification without a bus and denied cross-account operation | Pending execution |
| CP-005 | Requirement 5 | design.md#requirement-coverage | T005 | Blocked worker and idle control with elapsed times and remount readback | Pending execution |
| CP-006 | Requirement 6 | design.md#requirement-coverage | T006 | Quota, restore, disabled-history and pending-data isolation cases | Pending execution |

## Design To Implementation Matrix

| Design Section | Requirements | Tasks | Interfaces Or Files | Verification | Coverage State | Residual Destination |
|---|---|---|---|---|---|---|
| design.md#requirement-coverage | Requirement 1 | T001 | internal/fs/upload_manager.go, internal/fs/upload_session.go | Retry exhaustion, expired session and duplicate callback traces | complete | none |
| design.md#requirement-coverage | Requirement 2 | T002 | internal/fs/upload_manager.go, internal/fs/mutation_queue.go | Two consecutive cold starts at each recovery boundary including legacy records | complete | none |
| design.md#requirement-coverage | Requirement 3 | T003 | internal/fs/sync_manager.go, internal/fs/upload_manager.go | Two-account reconnect and refresh tests with independent remote readback | complete | none |
| design.md#requirement-coverage | Requirement 4 | T004 | internal/fs/file_status.go, internal/fs/file_status_types.go | Verify both conflict copies after restart, notification without a bus and denied cross-account operation | complete | none |
| design.md#requirement-coverage | Requirement 5 | T005 | internal/fs/mutation_queue.go, internal/fs/fs.go | Blocked worker and idle control with elapsed times and remount readback | complete | none |
| design.md#requirement-coverage | Requirement 6 | T006 | internal/fs/content_cache.go, internal/fs/cache.go | Quota, restore, disabled-history and pending-data isolation cases | complete | none |

## Open Decision Impact

| Decision ID | Blocks | Affected Requirements | Affected Tasks | Resolution Needed |
|---|---|---|---|---|
| D001 | Production rollout | Requirement 4 | T004, T007 | h |

## Maintenance Notes

Update task and property mappings when scope changes. Record the D001 decision in [design](design.md#open-questions) and attach the resulting test evidence before release review.
