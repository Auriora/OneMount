---
title: Recovery and status verification
doc_type: spec
artifact_type: verification
status: current
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Verification

## Scope

The [review record](../../updates/2026-12-23-recovery-status.md#verification) contains the failing baseline, exact Docker commands, build results and observed fault boundaries. See [traceability](traceability.md) for the routes to implementation.

## Quality Gates

| Gate | Required? | Status | Evidence |
|---|---|---|---|
| Local recovery, account isolation and concurrency | yes | passed | 43 filesystem and 20 Graph race-enabled tests |
| Desktop and headless recovery | yes | passed | Private notification receiver and stopped-cache operations |
| Privacy and rollback review | yes | passed | [Review limits](../../updates/2026-12-23-recovery-status.md#privacy-and-rollback-review) |
| Live service and resource qualification | release | pending | B013–B018 |

## Validation Commands

Use the [exact selections](../../updates/2026-12-23-recovery-status.md#verification) with Docker and the 60-second timeout wrapper. The focused recovery selector is `^TestIT_FS_Recovery`.

## Requirement Coverage

| Requirement | Acceptance criteria covered | Evidence | Residual risk |
|---|---|---|---|
| Requirement 1 | AC1 | RecoveryExhaustion, RecoveryRetry and RecoveryExpiredSession | Live service timing |
| Requirement 2 | AC1 | RecoveryInterrupted, RecoveryLegacy, RecoveryUnknownVersion and SaveRenameCrash | Device failure and downgrade |
| Requirement 3 | AC1 | RecoveryResponses and RecoveryAccountIsolation | Live token refresh |
| Requirement 4 | AC1 | RecoveryDesktop, RecoveryConflict and RecoveryOfflineListing | Individual desktop clients |
| Requirement 5 | AC1 | RecoveryStall and RecoveryMutationDeadline | Host pressure |
| Requirement 6 | AC1 | RecoveryHistory | Space under sustained load |

## Correctness Property Coverage

| Property | Covered by | Evidence | Residual risk |
|---|---|---|---|
| CP-001 | T001 | Failed bytes exported and retried once | B017 |
| CP-002 | T002 | Two starts with zero duplicate writes | B017, B018 |
| CP-003 | T003 | Second account uploaded during first account pause | B018 |
| CP-004 | T004 | Durable status, both versions and three resolution choices | B021 |
| CP-005 | T005 | Idle control, deadline cancellation and restart | B016 |
| CP-006 | T006 | Quota rotation protected outstanding work | B014 |

## Scope Reconciliation Before Closure

All six local criteria have evidence. D001 retains the existing D-Bus signature. T007 promoted the four durable targets in the [review](../../updates/2026-12-23-recovery-status.md). The package remains available for formal closure.

## Evidence Log

2026-12-23 — The candidate based on `dd260f5` passed both selections with exit code zero. The [verification record](../../updates/2026-12-23-recovery-status.md#verification) describes corrections from the baseline.

## Residual Risks

See [release limits](../../updates/2026-12-23-recovery-status.md#release-limits) for B013–B018 and B021. The simulated service cannot establish production account behavior.

## Ship Or Closure Risk

Keep production writing on hold through live qualification, pressure testing and maintainer review.

## Readiness Decision

- **Ready for promotion:** yes
- **Ready for release:** no
- **Ready for closure:** yes
