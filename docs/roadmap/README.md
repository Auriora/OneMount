---
title: OneMount roadmap
doc_type: roadmap
planning_schema: slm-planning/v1
status: current
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# OneMount roadmap

This is proposed sequencing for [backlog items](../backlog/README.md). Historical version targets and estimates in the [source ledger](../backlog/sources.md) have no scheduling authority. No release date is implied.

## Horizons

| ID | Horizon | Status | Outcome | Backlog | Exit evidence |
|---|---|---|---|---|---|
| R001 | now | complete | Local saves survive failure and replacement | B001–B006 | [Reviewed evidence](../updates/2026-12-23-save-review.md) covers editor saves, process restart, restored copies and separate live downloads |
| R002 | now | complete | Failed or interrupted saves remain recoverable and visible | B007–B012 | [Recovery evidence](../updates/2026-12-23-recovery-status.md) covers restart, isolated retries, conflict copies, notification, stalls and optional history |
| R003 | now | active | Transfers stay bounded and editors can recover under pressure | B013–B017 | [Local matrix](../updates/2026-12-23-resource-pressure.md) passed. [Seven-day qualification](../4-testing/resource-pressure-qualification.md) and review pending |
| R004 | now | active | Resolve contradictory release evidence in parallel | B018–B024 | [Release readiness](../specs/003-release-readiness/tasks.md) requires [reviewed evidence](../specs/003-release-readiness/verification.md) including service-backed B020 desktop measurements and live B022 and hosted B023 checks after [local verification](../updates/2026-12-23-desktop-and-package-checks.md) |
| R005 | later | proposed | Improve transfer efficiency and cache behavior | B025–B030 | Before and after metrics with integrity tests still passing |
| R006 | later | proposed | Simplify operations, desktop support and maintenance | B031–B037 | Reviewed interfaces, reproducible packages and exercised guidance |
| R007 | later | deferred | Assess optional integrations and platform extensions | B038–B042 | Maintainer scope decision and compatibility assessment per feature |

## Dependencies and release decision

R001 established the [local revision contract](../1-requirements/srs/3-specific-requirements.md#document-save-acceptance). R002 verified local recovery and UC-FS-003 against a simulated service. R003 and R004 still require representative legacy migration, incompatible binary rollback, desktop compatibility and live authentication checks. R003 owns live verification of spec 000 D001 through B017, including live conditional replacement across supported accounts and a continuous mounted editor-to-cloud test. [Host profiling](../updates/2026-12-23-host-calibration.md) identified proposed D001 limits for the isolated desktop. T005.2 established the baseline. T005.9 tests the candidate CLI locally before T005.10 records approval of the limits. Complete the [R004 checks](../specs/003-release-readiness/tasks.md#task-dependency-graph) before candidate freeze. Spec 003 T008 review gates candidate freeze in Spec 002 T005.3. T005.6 and T005.7 passed the [offline rehearsal](../updates/2026-12-23-qualification-rehearsal.md). Live site bindings remain part of candidate preparation. T005.8 verifies live smoke results before T005.4 runs the live window, T005.5 verifies rollback and T006 records the signed review. Keep optional history independent of mandatory recovery. Hold production writing if any P0 fails, a data-loss scenario lacks evidence, or a release-critical R004 finding remains unresolved. Reassess on a named build with a recorded rollback exercise. No current release approval is implied.
