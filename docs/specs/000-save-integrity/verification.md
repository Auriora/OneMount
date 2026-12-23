---
title: Local save integrity verification
doc_type: spec
artifact_type: verification
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Verification

## Scope

T001–T005 cover local FUSE operations and a simulated service. T006 adds [OnlyOffice desktop tests](../../updates/2026-12-23-onlyoffice-save.md). The [test record](../../updates/2026-12-23-save-integrity.md#verification) gives the checks and observed results by task.

## Quality Gates

| Gate | Required? | Status | Evidence |
|---|---|---|---|
| Automated tests for T001–T005 | yes | passed | Docker unit, race and mounted integration selections |
| Editor save, close, reopen and copy | yes | passed | T006 DOCX and XLSX |
| Live new-file upload and download | yes | passed | T006 on one personal test account |
| Conditional remote replacement | yes | pending | B017, release only |
| Product documentation and rollback review | yes | passed | [T007 review](../../updates/2026-12-23-save-review.md) and same-build recovery |

## Validation Commands

| Command | Purpose | Result | Evidence |
|---|---|---|---|
| `./scripts/timeout-test-wrapper.sh "^TestIT_FS_(Save\|FlushReturnsCacheFailure)" 60` | Mounted saves, failure and replay | passed | Ten focused tests with race detection |
| `./scripts/timeout-test-wrapper.sh "^TestIT_FS_OnlyOffice$" 60` | Real editor save and reopen | passed | DOCX and XLSX |
| `./scripts/timeout-test-wrapper.sh "^TestIT_FS_OnlyOfficeFullDisk$" 60` | Failed write warning and retained original | passed | Two dialogs inspected |
| `./scripts/timeout-test-wrapper.sh "^TestIT_FS_OfficeReplay$" 60` | Direct writes and replacement | passed | Both formats |
| `./scripts/timeout-test-wrapper.sh "^TestIT_FS_OfficeCloud$" 60` | OneDrive readback | passed | Two byte comparisons |
| `./scripts/timeout-test-wrapper.sh "^TestIT_FS_(Save\|FlushReturnsCacheFailure\|OfficeReplay)" 60` | T007 recovery and regression with race detection | passed | 12 passes, no skips |

## Requirement Coverage

| Requirement | Acceptance criteria covered | Evidence | Residual risk |
|---|---|---|---|
| Requirement 1 | AC1 | T001 callback and mount fault tests | Editor response |
| Requirement 2 | AC1 | T002 restart and rollback matrix | Device power loss |
| Requirement 3 | AC1 | T003 independent fixture readback | Live service timing |
| Requirement 4 | AC1 | T004 interrupted moves and cross-directory overwrite | D001 |
| Requirement 5 | AC1 | T005 mounted copy and independent service reads | Live multi-client changes |
| Requirement 6 | AC1 | T006 real document tests and OneDrive downloads | Live replacement remains open |

## Correctness Property Coverage

| Property | Covered by | Evidence | Residual risk |
|---|---|---|---|
| CP-001 | T001 | First errno preserved through close | Editor handling |
| CP-002 | T002 | Sixteen process exits | Storage failures |
| CP-003 | T003 | Delayed A and later C download | Account support |
| CP-004 | T004 | Six interruption points | Conditional replacement |
| CP-005 | T005 | Local copy and separate remote bytes | Account support |
| CP-006 | T006 | DOCX and XLSX reopened, copied and downloaded independently | Live phase used separate uploads |

## Scope Reconciliation Before Closure

D001 follows UC-FS-003. B010 and B017 carry the remaining implementation and qualification work. The [T007 review](../../updates/2026-12-23-save-review.md) records all four documentation updates and routes remaining work to the [backlog](../../backlog/README.md#save-qualification). The [promotion map](canonical-context.md#promotion-map) lists the durable targets.

## Evidence Log

| Date | Scope | Observed outcome |
|---|---|---|
| 2026-12-23 | T001–T005 on fix/save-integrity | [45 unit passes, 42 integration passes, one existing skip and ten focused race-enabled integration passes](../../updates/2026-12-23-save-integrity.md#verification) |
| 2026-12-23 | T006 on top of 18798d3 | [Editor, fault and replay matrix](../../updates/2026-12-23-onlyoffice-save.md#verification) |
| 2026-12-23 | T007 on d9a766c with the recovery exercise | [T007 review](../../updates/2026-12-23-save-review.md) confirmed export, refusal of damaged and foreign revisions and replay from a fresh copy |

## Residual Risks

A service may handle a precondition differently from the fixture. Verify conditional replacement for each account type under B017. Pending replacements require extra disk space. R002 owns migration and binary rollback. R003 owns pressure, retention, soak and live account qualification.

## Ship Or Closure Risk

Risk remains high. Preserve the journal and cache together. Require human review of legacy migration, space usage, live conditional requests and rollback before rollout.

## Readiness Decision

- **Ready for promotion:** yes, all four local documentation targets updated
- **Ready for release:** no
- **Ready for closure:** yes, local scope complete

## Related Artifacts

See [requirements](requirements.md), [design](design.md), [tasks](tasks.md) and [traceability](traceability.md).
