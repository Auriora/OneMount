---
title: Resource pressure and production qualification requirements
doc_type: spec
artifact_type: requirements
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Requirements

## Introduction

Keep foreground edits recoverable when memory, disk, network or worker capacity runs out. Qualify the combined behavior of Specs 000 and 001 against disposable data.

## Goals

Deliver R003 in the [roadmap](../../roadmap/README.md). Preserve edits without assuming a particular cause for the OneDriver incident.

## Glossary

Accounted memory includes active buffers, queued content, hashing and serialization allocations across the transfer pipeline. RSS includes runtime overhead and needs its own measured limit.

## Non-Goals

No changes to OneDriver or OnlyOffice, automatic repair of lost edits, or guarantee of immediate cloud availability. Other roadmap groups retain separate scope.

## Durable Source Baseline

[Specific requirements](../../1-requirements/srs/3-specific-requirements.md) define NFR-REL-002/003, FR-OFF-003/004 and FR-UI-003. The [source ledger](../../backlog/sources.md) records gaps between these goals and current evidence. The following criteria are proposed.

## Durable Impact

Promote accepted guarantees into the SRS, [design](../../2-architecture/software-design-specification.md), [offline guide](../../3-implementation/offline-functionality.md) and [crash recovery checks](../../4-testing/manual-crash-recovery-testing.md) after validation.

## Requirements

### Requirement 1: Limit aggregate transfer memory across queued and running work, including large files

**Priority:** should-have

As a document owner, I want OneMount to limit allocation before reading data when concurrent transfers saturate the budget. [B013](../../backlog/README.md)

#### Acceptance Criteria

1. IF concurrent transfers saturate the budget, THEN THE SYSTEM SHALL limit allocation before reading data. Accounted buffers stay within the configured aggregate budget. Cancellation returns all credits and queued data does not grow in proportion to file sizes.

### Requirement 2: Reserve disk space and protect outstanding edits during cache cleanup

**Priority:** should-have

As a document owner, I want OneMount to reject unsafe writes visibly when free space approaches the reserve. [B014](../../backlog/README.md)

#### Acceptance Criteria

1. IF free space approaches the reserve, THEN THE SYSTEM SHALL reject unsafe writes visibly. New work that would breach the reserve fails visibly with ENOSPC. Previous and pending contents survive eviction, restart and a later retry.

### Requirement 3: Distinguish editor termination from mount failure under memory and swap pressure

**Priority:** should-have

As a document owner, I want OneMount to distinguish observed exits from suspected causes when the system terminates a process under pressure. [B015](../../backlog/README.md)

#### Acceptance Criteria

1. IF the system terminates a process under pressure, THEN THE SYSTEM SHALL distinguish observed exits from suspected causes. Evidence identifies the affected process or records an unknown cause. Every acknowledged revision survives. An interrupted unacknowledged edit leaves the previous commit readable.

### Requirement 4: Bound worker lifetime, cancellation and lock waits under load

**Priority:** should-have

As a document owner, I want OneMount to bound worker shutdown and preserve recovery state when shutdown overlaps pending work. [B016](../../backlog/README.md)

#### Acceptance Criteria

1. IF shutdown overlaps pending work, THEN THE SYSTEM SHALL bound worker shutdown and preserve recovery state. Workers remain within configured bounds and drain by the configured timeout or report a visible stall. No dirty record is abandoned.

### Requirement 5: Qualify production editing with fault injection, real cloud readback and a seven-day soak

**Priority:** must-have

As a document owner, I want OneMount to demonstrate recovery throughout the soak when a release build undergoes qualification. [B017](../../backlog/README.md)

#### Acceptance Criteria

1. IF a release build undergoes qualification, THEN THE SYSTEM SHALL demonstrate recovery over at least 168 consecutive hours on one frozen candidate with a persistent isolated mount per supported account type. Keep the continuity mount alive between bounded probes. Exercise planned disruptive faults on a separate isolated instance of the same build. Prove active editing, idle and drain cycles and independent cloud readback against externally recorded generations. Require an offline rehearsal and authorized live smoke test before the window. Stop on a discrepancy, observation gap or unexplained hang. Preserve evidence and restart the entire window after remediation. Zero lost acknowledged revisions, false confirmations, unexplained hangs or unbounded memory growth. Every injected fault ends in verified remote bytes or an explicit recoverable state. For each supported account type, exercise live conditional replacement, concurrent edits, ambiguous responses and multi-chunk uploads through a mounted editor. Download independently and verify both versions on conflict. Block replacement where version checks are unsupported.

## Correctness Properties

- **CP-001** — Accounted buffers stay within the configured aggregate budget.
- **CP-002** — New work that would breach the reserve fails visibly with ENOSPC.
- **CP-003** — Evidence identifies the affected process or records an unknown cause.
- **CP-004** — Workers remain within configured bounds and drain by the configured timeout or report a visible stall.
- **CP-005** — Zero lost acknowledged revisions, false confirmations, unexplained hangs or unbounded memory growth.

## Success Criteria

Require a reviewed host budget, approved disposable fixtures, a complete UTC timeline, rollback on a duplicate cache and a signed disposition. All required cases must have reproducible evidence. Record any optional deferral against its backlog ID before sign-off.
