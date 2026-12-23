---
title: OneMount backlog
doc_type: backlog
planning_schema: slm-planning/v1
status: current
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# OneMount backlog

Use this index for intake and disposition, the [roadmap](../roadmap/README.md) for order and the [source ledger](sources.md) for conflicting reports. [GitHub crosswalk](github.md) maps each open ticket to one primary item. Maintainers update all affected routes together and retain IDs when merging duplicates.

P0 blocks a production writing recommendation. P1 covers resilience and verification. P2 and P3 identify improvements and exploratory scope. Priorities are proposed. Promoted means a draft specification exists. An open ticket or a historical failure alone does not establish a current defect.

## Save qualification

[Spec 002](../specs/002-resource-pressure/tasks.md) records the completed B017 protocol, [offline rehearsal](../updates/2026-12-23-qualification-rehearsal.md) and isolated calibration (T005.2). Candidate testing (T005.9) precedes approval of [host limits](../4-testing/resource-pressure-qualification.md#host-calibration) in T005.10. Site bindings, candidate approval, supervised smoke testing, live evidence, rollback and sign-off remain open. The [Spec 003 task register](../specs/003-release-readiness/tasks.md#task-dependency-graph) lists the completed and open checks for each R004 item. T008 reviews the full set before candidate freeze.

[Release evidence](../specs/003-release-readiness/verification.md) closes the local B019 inventory and records passing local B020 heap checks after an initial failure. [Controlled pressure and local save checks](../updates/2026-12-23-browsing-and-save-checks.md) passed for B020 and B021. [Local desktop and package checks](../updates/2026-12-23-desktop-and-package-checks.md) passed. B022 still needs approved live accounts. B023 retains hosted CI, debug information and full-host removal checks. Representative service-backed desktop measurements remain open. B018 and B020–B024 remain with OneMount maintainers for R004 review.

B001–B006 are done for the [reviewed save scope](../updates/2026-12-23-save-review.md). The [acceptance criteria](../1-requirements/srs/3-specific-requirements.md#document-save-acceptance) and [recovery procedure](../4-testing/manual-crash-recovery-testing.md) remain authoritative. B007–B012 cover the [verified recovery scope](../updates/2026-12-23-recovery-status.md). Release qualification continues under the following items, owned by OneMount maintainers.

| Route | Remaining evidence |
|---|---|
| B017, B018 | Verify cold offline startup, account migration, real sign-in and refresh, forced unmount, reboot and binary rollback with representative older caches |
| B013–B017 | Storage for snapshots and abandoned revisions, memory and swap pressure, lock latency, interruption and seven-day soak |
| B017, B021 | Verify desktop client integrations, remote deletion and ambiguous replacements against supported live accounts |
| B017 | Spec 000 D001 live conditional replacement by account type, concurrent edits, ambiguous responses, multi-chunk publication and a continuous editor-to-cloud run |
| B018, B024, B032 | Account isolation and sign-in, sensitive diagnostic handling and authentication alternatives |

## Items

| ID | Status | Topic | Priority | Roadmap | Source |
|---|---|---|---|---|---|
| B001 | done | Report write, sync, queue and close errors to the editor | P0 | R001 | docs/1-requirements/srs/3-specific-requirements.md#document-save-acceptance |
| B002 | done | Commit local bytes and replay intent durably before acknowledging saves, including offline | P0 | R001 | docs/1-requirements/srs/3-specific-requirements.md#document-save-acceptance |
| B003 | done | Serialize repeated saves by revision and keep newer work pending | P0 | R001 | docs/1-requirements/srs/3-specific-requirements.md#document-save-acceptance |
| B004 | done | Replace documents safely through temporary files without early deletion | P0 | R001 | docs/1-requirements/srs/3-specific-requirements.md#document-save-acceptance |
| B005 | done | Protect dirty content on reopen, remote change, conflict and eviction | P0 | R001 | docs/1-requirements/srs/3-specific-requirements.md#document-save-acceptance |
| B006 | done | Reproduce OnlyOffice save, close, copy and reopen with real files | P0 | R001 | docs/1-requirements/srs/3-specific-requirements.md#document-save-acceptance |
| B007 | done | Retain failed uploads after retry exhaustion and resume interrupted transfers | P0 | R002 | docs/1-requirements/srs/3-specific-requirements.md#save-recovery-acceptance |
| B008 | done | Replay after crash, forced unmount or reboot without losing pending revisions | P0 | R002 | docs/1-requirements/srs/3-specific-requirements.md#save-recovery-acceptance |
| B009 | done | Recover from connectivity changes, false offline detection and expired authentication | P0 | R002 | docs/1-requirements/srs/3-specific-requirements.md#save-recovery-acceptance |
| B010 | done | Expose unsynced, failed and conflicting saves through desktop and persistent status | P0 | R002 | docs/1-requirements/srs/3-specific-requirements.md#save-recovery-acceptance |
| B011 | done | Detect a stalled mount, preserve diagnostics and allow safe recovery | P1 | R002 | docs/1-requirements/srs/3-specific-requirements.md#save-recovery-acceptance |
| B012 | done | Offer bounded local revision history and restore as a new save | P1 | R002 | docs/1-requirements/srs/3-specific-requirements.md#save-recovery-acceptance |
| B013 | done | Limit aggregate transfer memory across queued and running work, including large files | P1 | R003 | docs/1-requirements/srs/3-specific-requirements.md#resource-pressure-acceptance |
| B014 | done | Reserve disk space and protect outstanding edits during cache cleanup | P1 | R003 | docs/1-requirements/srs/3-specific-requirements.md#resource-pressure-acceptance |
| B015 | done | Distinguish editor termination from mount failure under memory and swap pressure | P1 | R003 | docs/1-requirements/srs/3-specific-requirements.md#resource-pressure-acceptance |
| B016 | done | Bound worker lifetime, cancellation and lock waits under load | P1 | R003 | docs/1-requirements/srs/3-specific-requirements.md#resource-pressure-acceptance |
| B017 | promoted | Qualify production editing with fault injection, real cloud readback and a seven-day soak | P0 | R003 | docs/specs/002-resource-pressure/requirements.md |
| B018 | promoted | Verify account migration, launcher discovery, refresh and multi-account isolation | P1 | R004 | docs/specs/003-release-readiness/requirements.md |
| B019 | done | Recheck test labels, QuickXORHash vectors, fixture realism and interactive auth isolation | P1 | R004 | docs/4-testing/release-readiness.md#test-selection |
| B020 | promoted | Measure directory prefetch and first listing correctness, complete manual checks and ADR | P1 | R004 | docs/specs/003-release-readiness/requirements.md |
| B021 | promoted | Replace sleep-based tests, simplify mocks and finish integration, UI and property coverage | P1 | R004 | docs/specs/003-release-readiness/requirements.md |
| B022 | promoted | Validate virtual volume metadata, xattrs, status discovery, Nemo and D-Bus performance | P1 | R004 | docs/specs/003-release-readiness/requirements.md |
| B023 | promoted | Verify Docker mounts, test artifacts, package CI timeouts and release reproducibility | P1 | R004 | docs/specs/003-release-readiness/requirements.md |
| B024 | promoted | Revalidate static analysis, dependency review, token protection, rotation and audit logging | P1 | R004 | docs/specs/003-release-readiness/requirements.md |
| B025 | proposed | Optimize statistics, cache hit metrics and file, age, depth and size breakdowns | P2 | R005 | docs/backlog/sources.md |
| B026 | proposed | Limit thumbnail crawler downloads and evaluate desktop thumbnail providers | P2 | R005 | docs/backlog/sources.md |
| B027 | proposed | Improve range reads, stream-through downloads, prefetch hints and large-file guidance | P2 | R005 | docs/backlog/sources.md |
| B028 | proposed | Tune adaptive throttling, delta bandwidth, polling fallback, rate limits and retries | P2 | R005 | docs/backlog/sources.md |
| B029 | proposed | Review lock ordering, mutex ownership, critical sections, timeouts and benchmark harness | P2 | R005 | docs/backlog/sources.md |
| B030 | proposed | Evaluate cache policy, pinning, invalidation, metadata freshness and sync alternatives | P2 | R005 | docs/backlog/sources.md |
| B031 | proposed | Split filesystem and main services, introduce dependency injection and assess plugin layout | P2 | R006 | docs/backlog/sources.md |
| B032 | proposed | Reduce CGO and WebKit dependencies, evaluate browser and device authentication | P2 | R006 | docs/backlog/sources.md |
| B033 | proposed | Provide CLI diagnosis, verification, auth checks, actionable errors and troubleshooting | P2 | R006 | docs/backlog/sources.md |
| B034 | proposed | Expand structured logs, shutdown capture, timing, error metrics, monitoring and localization | P2 | R006 | docs/backlog/sources.md |
| B035 | proposed | Update installation, PPA, upgrade, contribution, API, ADR and developer documentation | P2 | R006 | docs/backlog/sources.md |
| B036 | proposed | Fix Fedora distribution availability and review packaging, updates and containers | P2 | R006 | docs/backlog/sources.md |
| B037 | proposed | Extend tray, progress, notification preferences, status icons and D-Bus versioning | P2 | R006 | docs/backlog/sources.md |
| B038 | deferred | Evaluate shared folders, Business special folders, SharePoint and selective sync | P3 | R007 | docs/backlog/sources.md |
| B039 | deferred | Assess cached content encryption and Conditional Access integration | P3 | R007 | docs/backlog/sources.md |
| B040 | deferred | Evaluate additional desktops, file managers, distributions and non-Linux platforms | P3 | R007 | docs/backlog/sources.md |
| B041 | deferred | Assess recycle bin recovery, special file types and unsupported symbolic links | P3 | R007 | docs/backlog/sources.md |
| B042 | deferred | Evaluate advanced conflict policies and collaboration beyond safe preservation | P3 | R007 | docs/backlog/sources.md |
