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

T001–T005 cover local FUSE operations and a simulated service. The [test record](../../updates/2026-12-23-save-integrity.md#verification) gives the checks and observed results by task.

## Quality Gates

| Gate | Required? | Status | Evidence |
|---|---|---|---|
| Automated tests for T001–T005 | yes | passed | Docker unit, race and mounted integration selections |
| Editor and live account validation | yes | pending | T006 and D001 |
| Product documentation and rollback review | yes | pending | T007 |

## Validation Commands

| Command | Purpose | Result | Evidence |
|---|---|---|---|
| `./scripts/timeout-test-wrapper.sh "^TestIT_FS_(Save\|FlushReturnsCacheFailure)" 60` | Mounted saves, failure and replay | passed | Ten focused tests with race detection |

## Requirement Coverage

| Requirement | Acceptance criteria covered | Evidence | Residual risk |
|---|---|---|---|
| Requirement 1 | AC1 | T001 callback and mount fault tests | Editor response |
| Requirement 2 | AC1 | T002 restart and rollback matrix | Device power loss |
| Requirement 3 | AC1 | T003 independent fixture readback | Live service timing |
| Requirement 4 | AC1 | T004 interrupted moves and cross-directory overwrite | D001 |
| Requirement 5 | AC1 | T005 mounted copy and independent service reads | Live multi-client changes |
| Requirement 6 | pending | T006 | Real document qualification |

## Correctness Property Coverage

| Property | Covered by | Evidence | Residual risk |
|---|---|---|---|
| CP-001 | T001 | First errno preserved through close | Editor handling |
| CP-002 | T002 | Sixteen process exits | Storage failures |
| CP-003 | T003 | Delayed A and later C download | Account support |
| CP-004 | T004 | Six interruption points | Conditional replacement |
| CP-005 | T005 | Local copy and separate remote bytes | Account support |
| CP-006 | T006 | Pending | OnlyOffice |

## Scope Reconciliation Before Closure

Keep the package active. T006 and T007 remain open. The [promotion map](canonical-context.md#promotion-map) lists the durable targets.

## Evidence Log

| Date | Scope | Observed outcome |
|---|---|---|
| 2026-12-23 | T001–T005 on fix/save-integrity | [45 unit passes, 42 integration passes, one existing skip and ten focused race-enabled integration passes](../../updates/2026-12-23-save-integrity.md#verification) |

## Residual Risks

A service may handle a precondition differently from the fixture. Verify individual account types in D001. Pending replacements require extra disk space. T007 must review pressure, retention and rollback before promotion.

## Ship Or Closure Risk

Risk remains high. Preserve the journal and cache together. Require human review of legacy migration, space usage, live conditional requests and rollback before rollout.

## Readiness Decision

- **Ready for promotion:** no
- **Ready for release:** no
- **Ready for closure:** no

## Related Artifacts

See [requirements](requirements.md), [design](design.md), [tasks](tasks.md) and [traceability](traceability.md).
