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

The [local evidence](../../updates/2026-12-23-resource-pressure.md) covers T001–T004 on a working tree based on ba5dcd2. T005.1 documents the protocol. T005.2, T005.6 and T005.7 passed locally. T005.3–T005.5, T005.8–T005.10 and T006 remain open. No live run has started. See [traceability](traceability.md).

## Quality Gates

| Gate | Required? | Status | Evidence |
|---|---|---|---|
| CP-001 aggregate budget | yes | passed locally | PressureHash, PressureMixed and PressureAdmission |
| CP-002 capacity refusal | yes | passed locally | PressureDisk with kernel short write and injected sync failure |
| CP-003 independent exits | yes | passed locally | PressureProcess control and four victim and swap combinations |
| CP-004 bounded cancellation | yes | passed locally | PressureWorkers with blocked transfers, queued waiter cancellation and journal reopen |
| T005.1 protocol | yes | documented | [Live runbook](../../4-testing/resource-pressure-qualification.md) defines scenarios and stop rules |
| T005.2 isolated host profile | yes | passed locally | [Calibration](../../updates/2026-12-23-host-calibration.md) passed for the isolated desktop. |
| T005.9 candidate measurements | yes | open | Repeat both swap settings with the proposed CLI and representative cache. |
| T005.10 D001 approval | yes | blocked | The owner deferred approval until T005.9 results are reviewed. |
| T005.6 persistent runner | yes | passed locally | [Operator controls](../../4-testing/qualification-runner.md) and real mounted editor probes with simulated service readback |
| T005.7 rehearsal | yes | passed locally | [Case ledger](../../updates/2026-12-23-qualification-rehearsal.md#verification) covers 112 mounted writes, an isolated restart, actual unmount and negative controls |
| T005.3 candidate freeze | yes | blocked | Site bindings, Spec 003 T008, D001, authorized matrix and candidate manifest pending |
| T005.8 live smoke | yes | blocked | No frozen candidate, approved dual fixtures or supervised comparisons |
| T005.4 live window | yes | blocked | No 168-hour timeline or independent account matrix yet |
| T005.5 rollback | yes | open | Duplicate-cache recovery and independent comparisons pending |
| CP-005 live qualification | yes | blocked | Requires all T005 checks before T006 review |
| T006 promotion | yes | pending | Requires CP-005 and signed review |

## Validation Commands

Use the [Docker matrix and live protocol](../../4-testing/resource-pressure-qualification.md). The offline matrix never authorizes production writing.

## Residual Risks

The workload measures synthetic transfers. The cause of the original application failures is unknown. Actual service behavior during concurrent conditional publication, prolonged resource use and recovery on older installations remains unqualified under B017 and R004.

## Evidence Log

2026-12-23 — The [host profile](../../updates/2026-12-23-host-calibration.md) passed four network-isolated OnlyOffice cases and twelve saturated transfer and drain cycles. One swap-enabled XLSX drain took 1.071 seconds. The calibrated host remains subject to frozen candidate verification.

2026-12-23 — [Runner rehearsal](../../updates/2026-12-23-qualification-rehearsal.md) completed in a network-isolated Docker environment. The compressed schedule contributes zero hours to the live window.

2026-12-23 — Eight controlled Docker profiles completed with zero container restarts and zero OOM kills. See the [measurements and regression selections](../../updates/2026-12-23-resource-pressure.md#verification). D001 host limits require review before live work.

## Ship Or Closure Risk

The [remaining work](../../updates/2026-12-23-resource-pressure.md#remaining-work) blocks production qualification and closure.

## Readiness Decision

- **Ready for promotion:** no
- **Ready for release:** no
- **Ready for closure:** no
