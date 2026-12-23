---
title: Resource pressure verification
doc_type: spec
artifact_type: verification
status: current
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Verification

## Scope

The [local evidence](../../updates/2026-12-23-resource-pressure.md) covers T001–T004 on a working tree based on ba5dcd2. T005 and T006 remain open. See [traceability](traceability.md).

## Quality Gates

| Gate | Required? | Status | Evidence |
|---|---|---|---|
| CP-001 aggregate budget | yes | passed locally | PressureHash, PressureMixed and PressureAdmission |
| CP-002 capacity refusal | yes | passed locally | PressureDisk with kernel short write and injected sync failure |
| CP-003 independent exits | yes | passed locally | PressureProcess control and four victim and swap combinations |
| CP-004 bounded cancellation | yes | passed locally | PressureWorkers with blocked transfers, queued waiter cancellation and journal reopen |
| CP-005 live qualification | yes | blocked | R004 review, D001, authorized account matrix, seven consecutive days and rollback pending |
| T006 promotion | yes | pending | Requires CP-005 and signed review |

## Validation Commands

Use the [Docker matrix and live protocol](../../4-testing/resource-pressure-qualification.md). The offline matrix never authorizes production writing.

## Residual Risks

The workload measures synthetic transfers. The cause of the original application failures is unknown. Actual service behavior during concurrent conditional publication, prolonged resource use and recovery on older installations remains unqualified under B017 and R004.

## Evidence Log

2026-12-23 — Eight controlled Docker profiles completed with zero container restarts and zero OOM kills. See the [measurements and regression selections](../../updates/2026-12-23-resource-pressure.md#verification). D001 host limits require review before live work.

## Ship Or Closure Risk

The [remaining work](../../updates/2026-12-23-resource-pressure.md#remaining-work) blocks production qualification and closure.

## Readiness Decision

- **Ready for promotion:** no
- **Ready for release:** no
- **Ready for closure:** no
