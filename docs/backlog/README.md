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

## Items

| ID | Status | Topic | Priority | Roadmap | Source |
|---|---|---|---|---|---|
| B001 | promoted | Report write, sync, queue and close errors to the editor | P0 | R001 | docs/specs/000-save-integrity/requirements.md |
| B002 | promoted | Commit local bytes and replay intent durably before acknowledging saves, including offline | P0 | R001 | docs/specs/000-save-integrity/requirements.md |
| B003 | promoted | Serialize repeated saves by revision and keep newer work pending | P0 | R001 | docs/specs/000-save-integrity/requirements.md |
| B004 | promoted | Replace documents safely through temporary files without early deletion | P0 | R001 | docs/specs/000-save-integrity/requirements.md |
| B005 | promoted | Protect dirty content on reopen, remote change, conflict and eviction | P0 | R001 | docs/specs/000-save-integrity/requirements.md |
| B006 | promoted | Reproduce OnlyOffice save, close, copy and reopen with real files | P0 | R001 | docs/specs/000-save-integrity/requirements.md |
| B007 | promoted | Retain failed uploads after retry exhaustion and resume interrupted transfers | P0 | R002 | docs/specs/001-recovery-and-status/requirements.md |
| B008 | promoted | Replay after crash, forced unmount or reboot without losing pending revisions | P0 | R002 | docs/specs/001-recovery-and-status/requirements.md |
| B009 | promoted | Recover from connectivity changes, false offline detection and expired authentication | P0 | R002 | docs/specs/001-recovery-and-status/requirements.md |
| B010 | promoted | Expose unsynced, failed and conflicting saves through desktop and persistent status | P0 | R002 | docs/specs/001-recovery-and-status/requirements.md |
| B011 | promoted | Detect a stalled mount, preserve diagnostics and allow safe recovery | P1 | R002 | docs/specs/001-recovery-and-status/requirements.md |
| B012 | promoted | Offer bounded local revision history and restore as a new save | P1 | R002 | docs/specs/001-recovery-and-status/requirements.md |
| B013 | promoted | Limit aggregate transfer memory across queued and running work, including large files | P1 | R003 | docs/specs/002-resource-pressure/requirements.md |
| B014 | promoted | Reserve disk space and protect outstanding edits during cache cleanup | P1 | R003 | docs/specs/002-resource-pressure/requirements.md |
| B015 | promoted | Distinguish editor termination from mount failure under memory and swap pressure | P1 | R003 | docs/specs/002-resource-pressure/requirements.md |
| B016 | promoted | Bound worker lifetime, cancellation and lock waits under load | P1 | R003 | docs/specs/002-resource-pressure/requirements.md |
| B017 | promoted | Qualify production editing with fault injection, real cloud readback and a seven-day soak | P0 | R003 | docs/specs/002-resource-pressure/requirements.md |
| B018 | proposed | Verify account migration, launcher discovery, refresh and multi-account isolation | P1 | R004 | docs/backlog/sources.md |
| B019 | proposed | Recheck test labels, QuickXORHash vectors, fixture realism and interactive auth isolation | P1 | R004 | docs/backlog/sources.md |
| B020 | proposed | Measure directory prefetch and first listing correctness, complete manual checks and ADR | P1 | R004 | docs/backlog/sources.md |
| B021 | proposed | Replace sleep-based tests, simplify mocks and finish integration, UI and property coverage | P1 | R004 | docs/backlog/sources.md |
| B022 | proposed | Validate virtual volume metadata, xattrs, status discovery, Nemo and D-Bus performance | P1 | R004 | docs/backlog/sources.md |
| B023 | proposed | Verify Docker mounts, test artifacts, package CI timeouts and release reproducibility | P1 | R004 | docs/backlog/sources.md |
| B024 | proposed | Revalidate static analysis, dependency review, token protection, rotation and audit logging | P1 | R004 | docs/backlog/sources.md |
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
