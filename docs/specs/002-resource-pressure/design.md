---
title: Resource pressure and production qualification design
doc_type: spec
artifact_type: design
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Technical Design

## Overview

Keep foreground edits recoverable when memory, disk, network or worker capacity runs out. Qualify the combined behavior of Specs 000 and 001 against disposable data.

## High-Level Design

Use one weighted transfer allocator per mount shared by queued and running uploads, downloads and prefetch. Queue immutable disk references and acquire credit before allocating a buffer. Reserve foreground capacity and stream in bounded chunks. Bound detached work and release reservations on cancellation and error. Measure process RSS separately from accounted buffers. Include serialization and hashing in profiling.

Reserve disk capacity across concurrent writers before staging and check actual write and sync errors even after reservation. Evict only clean, unpinned data. Exercise limits inside isolated Docker workloads. Track process identity, pressure, worker counts, queue depth, reserved bytes and sync state with synthetic IDs. Compare the real cloud download to an independent local fixture after every recovery.

## Requirement Coverage

| Requirement | Acceptance Criteria | Design Coverage | Validation Approach |
|---|---|---|---|
| Requirement 1 | AC1 | Apply weighted admission before reading bytes, stream oversized items and apply bounded backpressure to prefetch. | Peak buffer and RSS series with queue saturation and small foreground edits |
| Requirement 2 | AC1 | Serialize reservations and report capacity warnings. Inject real short writes and sync failures on a constrained test volume. | Reserved and available byte measurements plus export comparisons |
| Requirement 3 | AC1 | Use separate container limits and capture sanitized OOM events, exit reason, restart count and edit markers. | Four victim and swap combinations plus a no-pressure control |
| Requirement 4 | AC1 | Replace detached retries with bounded admission and ensure cancellation releases locks, credits and worker ownership. | Race-enabled stress report with worker counts, lock waits and timeout results |
| Requirement 5 | AC1 | Repeat editor saves, auth expiry, concurrent edits, throttling, abrupt exits and restarts. Check conditional replacement and independent conflict readback per account type. Stop qualification on first mismatch and preserve evidence. | Build ID, fault timeline, daily resource trends, independent downloads, rollback exercise and signed disposition |

## Low-Level Design

Profiling may start independently. T005.3 requires Specs 000 and 001 and reviewed R004 findings. Apply the configurable limit to the whole transfer pipeline, including serialization, with per-mount shares of a process-wide ceiling. Keep only bounded metadata in queues. Use separate memory and disk counters. A pressure failure must leave enough capacity to record errors. Measure idle baseline and sample after each queue drain to distinguish steady-state retention from growth.

## Correctness Property Coverage

| Property | Design Behavior | Validation Direction |
|---|---|---|
| CP-001 | Apply weighted admission before reading bytes, stream oversized items and apply bounded backpressure to prefetch. | T001 |
| CP-002 | Serialize reservations and report capacity warnings. Inject real short writes and sync failures on a constrained test volume. | T002 |
| CP-003 | Use separate container limits and capture sanitized OOM events, exit reason, restart count and edit markers. | T003 |
| CP-004 | Replace detached retries with bounded admission and ensure cancellation releases locks, credits and worker ownership. | T004 |
| CP-005 | Repeat editor saves, auth expiry, concurrent edits, throttling, abrupt exits and restarts. Check conditional replacement and independent conflict readback per account type. Stop qualification on first mismatch and preserve evidence. | T005.1, T005.2, T005.9, T005.10, T005.6, T005.7, T005.3, T005.8, T005.4, T005.5 |

## Qualification sequence

The [runbook](../../4-testing/resource-pressure-qualification.md) defines the prepared protocol. Use representative directory browsing and attribute requests alongside the transfer workload when selecting D001 limits. The B020 post-GC fixture heap threshold cannot establish process RSS or swap limits. Collect the idle baseline and post-drain series for the candidate host.

The [runner gap analysis](../../4-testing/resource-pressure-qualification.md#what-is-ready) shows why repeating short tests cannot qualify a long-lived mount. The [supervisor](../../../scripts/qualification/runner.py) observes a separate scheduler and a persistent external mount. T005.6 and T005.7 passed [offline rehearsal](../../updates/2026-12-23-qualification-rehearsal.md). The [site bindings](../../4-testing/qualification-runner.md#site-bindings) require review for the chosen environment. After Spec 003 T008, freeze the reviewed candidate, approved operations, numeric deadlines, workload and isolated fixtures. Require the T005.8 live smoke test before starting the clock. Keep the continuity mount alive while the separate fault mount experiences planned interruptions. An observer outside both captures evidence throughout. Capture one continuous UTC timeline for at least 168 hours. A changed build, missing observation, unexplained hang or mismatch invalidates the run. Preserve the cache and repeat the full window after remediation. Rehearse rollback on a duplicate before promotion.

## Operational Considerations

Validate positive budget, worker and timeout settings at startup. Record the selected limits in each test. Reject inconsistent settings before mounting. Roll back configuration after draining reservations and preserve the revision journal.

Restrict recovery data to the owning account. Never log document contents, tokens, paths or account identifiers. Use disposable test accounts. Review storage, access boundaries, fault coverage and recovery instructions before promotion.

## Validation Strategy

Follow the [Docker test protocol](../../guides/ai-agent/AGENT-RULE-Testing-Conventions.md) and [root testing instructions](../../../AGENTS.md). Run unit and race checks in Docker. For integration and system tests use `./scripts/timeout-test-wrapper.sh "TestPattern" 60` with the actual test selector and `-f docker/compose/docker-compose.auth.yml` for authenticated Compose runs. Split soak probes into bounded checks against a persistent isolated fixture. Record build, inputs, injected faults, exit status, expected and actual byte comparison results and residual risks. A skipped case remains unverified.

## Open Questions

**D001** — The [desktop profile](../../updates/2026-12-23-host-calibration.md) covers mounted editing and three load and drain cycles per format and swap setting. The [proposed limits](../../4-testing/resource-pressure-qualification.md#host-calibration) apply to this desktop class only. The runner checks idle, absolute post-drain and relative growth limits independently. Retain 64 MiB per mount, 128 MiB per process, a 64 MiB disk reserve and two mutation workers. T005.2 establishes the isolated baseline. T005.9 measures the proposed CLI locally. T005.10 records the D001 decision against that evidence before T005.3. Recheck the limits on the frozen candidate and repeat calibration for additional host classes.
