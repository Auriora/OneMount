---
title: Durable document saves traceability
doc_type: spec
artifact_type: traceability
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Traceability Matrix

## Task To Context Matrix

T001–T005 have [Docker and mounted FUSE evidence](../../updates/2026-12-23-save-integrity.md#verification). T006 has real editor and live readback evidence. The [T007 review](../../updates/2026-12-23-save-review.md) records the limits of each result. Coverage state describes allocation. See [requirements](requirements.md), [design](design.md) and [tasks](tasks.md). Each property is scoped to this package.

| Task ID | Requirements | Acceptance Criteria | Design Sections | Change Impact | Verification | Durable Targets | Open Decisions |
|---|---|---|---|---|---|---|---|
| T001 | Requirement 1 | AC1 | design.md#requirement-coverage | B001, CP-001 | Fault table with application return codes, dirty state and previous bytes | docs/1-requirements/srs/3-specific-requirements.md | none |
| T002 | Requirement 2 | AC1 | design.md#requirement-coverage | B002, CP-002 | Crash matrix with restart readback and injected database errors | docs/1-requirements/srs/3-specific-requirements.md | none |
| T003 | Requirement 3 | AC1 | design.md#requirement-coverage | B003, CP-003 | Ordered and reversed completion traces including edits during streaming | docs/1-requirements/srs/3-specific-requirements.md | none |
| T004 | Requirement 4 | AC1 | design.md#requirement-coverage | B004, CP-004 | Fault matrix covering overwrite, offline rename, restart and ambiguous remote success | docs/1-requirements/srs/3-specific-requirements.md | D001 |
| T005 | Requirement 5 | AC1 | design.md#requirement-coverage | B005, CP-005 | Two-client edit and delete cases with independent byte comparisons | docs/1-requirements/srs/3-specific-requirements.md | none |
| T006 | Requirement 6 | AC1 | design.md#requirement-coverage | B006, CP-006 | Original and edited fixture comparisons, observed editor version and save sequence | docs/1-requirements/srs/3-specific-requirements.md | none |
| T007 | Requirement 1, Requirement 2, Requirement 3, Requirement 4, Requirement 5, Requirement 6 | AC1 | design.md#validation-strategy | Documentation and rollout | Fault, privacy and rollback review with TestIT_FS_SaveRecoveryExercise | docs/4-testing/manual-crash-recovery-testing.md | D001 |

## Requirement To Delivery Matrix

| Requirement | Priority | Acceptance Criteria | Design Sections | Tasks | Verification | Durable Targets | Coverage State | Residual Destination |
|---|---|---|---|---|---|---|---|---|
| Requirement 1 | must-have | AC1 | design.md#requirement-coverage | T001, T007 | Fault table with application return codes, dirty state and previous bytes | docs/1-requirements/srs/3-specific-requirements.md | complete | B010 |
| Requirement 2 | must-have | AC1 | design.md#requirement-coverage | T002, T007 | Crash matrix with restart readback and injected database errors | docs/1-requirements/srs/3-specific-requirements.md | complete | B008, B014 |
| Requirement 3 | must-have | AC1 | design.md#requirement-coverage | T003, T007 | Ordered and reversed completion traces including edits during streaming | docs/1-requirements/srs/3-specific-requirements.md | complete | B017 |
| Requirement 4 | must-have | AC1 | design.md#requirement-coverage | T004, T007 | Fault matrix covering overwrite, offline rename, restart and ambiguous remote success | docs/1-requirements/srs/3-specific-requirements.md | complete | B017 (D001) |
| Requirement 5 | must-have | AC1 | design.md#requirement-coverage | T005, T007 | Two-client edit and delete cases with independent byte comparisons | docs/1-requirements/srs/3-specific-requirements.md | complete | B008, B010 |
| Requirement 6 | must-have | AC1 | design.md#requirement-coverage | T006, T007 | Original and edited fixture comparisons, observed editor version and save sequence | docs/1-requirements/srs/3-specific-requirements.md | complete | B009, B017 |

## Correctness Property Coverage

| Property | Requirements | Design Sections | Tasks | Tests Or Verification | Residual Risk |
|---|---|---|---|---|---|
| CP-001 | Requirement 1 | design.md#requirement-coverage | T001 | Fault table with application return codes, dirty state and previous bytes | [Fixture evidence](../../updates/2026-12-23-save-integrity.md#verification) |
| CP-002 | Requirement 2 | design.md#requirement-coverage | T002 | Crash matrix with restart readback and injected database errors | [Fixture evidence](../../updates/2026-12-23-save-integrity.md#verification) |
| CP-003 | Requirement 3 | design.md#requirement-coverage | T003 | Ordered and reversed completion traces including edits during streaming | [Fixture evidence](../../updates/2026-12-23-save-integrity.md#verification) |
| CP-004 | Requirement 4 | design.md#requirement-coverage | T004 | Fault matrix covering overwrite, offline rename, restart and ambiguous remote success | [Fixture evidence](../../updates/2026-12-23-save-integrity.md#verification) |
| CP-005 | Requirement 5 | design.md#requirement-coverage | T005 | Two-client edit and delete cases with independent byte comparisons | [Fixture evidence](../../updates/2026-12-23-save-integrity.md#verification) |
| CP-006 | Requirement 6 | design.md#requirement-coverage | T006 | Original and edited fixture comparisons, observed editor version and save sequence | [Editor and OneDrive evidence](../../updates/2026-12-23-onlyoffice-save.md#verification) |

## Design To Implementation Matrix

| Design Section | Requirements | Tasks | Interfaces Or Files | Verification | Coverage State | Residual Destination |
|---|---|---|---|---|---|---|
| design.md#requirement-coverage | Requirement 1 | T001 | internal/fs/file_operations.go, internal/fs/content_cache.go | Fault table with application return codes, dirty state and previous bytes | complete | B010 |
| design.md#requirement-coverage | Requirement 2 | T002 | internal/fs/file_operations.go, internal/fs/upload_manager.go, internal/fs/save_journal.go | Crash matrix with restart readback and injected database errors | complete | B008, B014 |
| design.md#requirement-coverage | Requirement 3 | T003 | internal/fs/upload_manager.go, internal/fs/upload_session.go, internal/fs/save_worker.go | Ordered and reversed completion traces including edits during streaming | complete | B017 |
| design.md#requirement-coverage | Requirement 4 | T004 | internal/fs/metadata_operations.go, internal/fs/mutation_queue.go, internal/fs/save_rename.go | Fault matrix covering overwrite, offline rename, restart and ambiguous remote success | complete | B017 (D001) |
| design.md#requirement-coverage | Requirement 5 | T005 | internal/fs/file_operations.go, internal/fs/delta.go, internal/fs/cache.go, internal/fs/save_protection.go | Two-client edit and delete cases with independent byte comparisons | complete | B008, B010 |
| design.md#requirement-coverage | Requirement 6 | T006 | internal/fs/onlyoffice_test.go, scripts/onlyoffice-save-probe.sh | Original and edited fixture comparisons, observed editor version and save sequence | complete | B009, B017 |

## Open Decision Impact

| Decision ID | Blocks | Affected Requirements | Affected Tasks | Resolution Needed |
|---|---|---|---|---|
| D001 | Policy resolved. Live verification blocks production rollout | Requirement 4 | T004, T007 | B017 must verify conditional replacement on each supported account type before rollout. |

## Maintenance Notes

Update task and property mappings when scope changes. The [D001 policy](design.md#open-questions) is resolved. B017 requires live evidence before release review.
