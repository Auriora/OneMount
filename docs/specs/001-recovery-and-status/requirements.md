---
title: Recovery and user-visible status requirements
doc_type: spec
artifact_type: requirements
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Requirements

## Introduction

Let a user identify and recover a pending save without clearing cache. Consume the revision and replacement records from Spec 000. Preserve each account boundary during replay.

## Goals

Deliver R002 in the [roadmap](../../roadmap/README.md). Preserve edits without assuming a particular cause for the OneDriver incident.

## Glossary

Required recovery applies to the latest committed version and unresolved conflicts. Once a later save safely supersedes an earlier one, access to the prior version is optional history.

## Non-Goals

No changes to OneDriver or OnlyOffice, automatic repair of lost edits, or guarantee of immediate cloud availability. Other roadmap groups retain separate scope.

## Durable Source Baseline

[Specific requirements](../../1-requirements/srs/3-specific-requirements.md) define NFR-REL-002/003, FR-OFF-003/004 and FR-UI-003. The [source ledger](../../backlog/sources.md) records gaps between these goals and current evidence. The following criteria are proposed.

## Durable Impact

Promote accepted guarantees into the SRS, [design](../../2-architecture/software-design-specification.md), [offline guide](../../3-implementation/offline-functionality.md) and [crash recovery checks](../../4-testing/manual-crash-recovery-testing.md) after validation.

## Requirements

### Requirement 1: Retain failed uploads after retry exhaustion and resume interrupted transfers

**Priority:** must-have

As a document owner, I want OneMount to retain the failed revision for recovery when automatic retries are exhausted. [B007](../../backlog/README.md)

#### Acceptance Criteria

1. IF automatic retries are exhausted, THEN THE SYSTEM SHALL retain the failed revision for recovery. A failed record and its bytes survive restart. Export matches the fixture and retry produces one verified cloud version.

### Requirement 2: Replay after crash, forced unmount or reboot without losing pending revisions

**Priority:** must-have

As a document owner, I want OneMount to reconcile unfinished operations before replay when the mount restarts. [B008](../../backlog/README.md)

#### Acceptance Criteria

1. IF the mount restarts, THEN THE SYSTEM SHALL reconcile unfinished operations before replay. Each acknowledged save is confirmed or listed for recovery. A second restart introduces no duplicate rename, upload or deletion.

### Requirement 3: Recover from connectivity changes, false offline detection and expired authentication

**Priority:** must-have

As a document owner, I want OneMount to isolate the affected account and resume safely when authentication or connectivity changes. [B009](../../backlog/README.md)

#### Acceptance Criteria

1. IF authentication or connectivity changes, THEN THE SYSTEM SHALL isolate the affected account and resume safely. Auth expiry pauses only its account. Throttling honors server delay. A service error alone cannot mark all accounts offline. Reconnect preserves concurrent edits.

### Requirement 4: Expose unsynced, failed and conflicting saves through desktop and persistent status

**Priority:** must-have

As a document owner, I want OneMount to make its actual status visible when a queued operation changes state. [B010](../../backlog/README.md)

#### Acceptance Criteria

1. IF a queued operation changes state, THEN THE SYSTEM SHALL make its actual status visible. Failed, offline, pending, conflict and confirmed states are distinguishable after restart. Desktop users see an actionable warning and headless users can list, export and retry. For UC-FS-003, keep the local name and create a durable timestamped remote conflict copy. Verify both versions after restart, notify the user and allow selection or manual merge before synchronization. On failure keep the conflict unresolved and visible.

### Requirement 5: Detect a stalled mount, preserve diagnostics and allow safe recovery

**Priority:** should-have

As a document owner, I want OneMount to report the stall without dropping edits when a worker exceeds its progress deadline. [B011](../../backlog/README.md)

#### Acceptance Criteria

1. IF a worker exceeds its progress deadline, THEN THE SYSTEM SHALL report the stall without dropping edits. Health reports the stall within one additional check interval. An idle mount stays healthy. Recovery preserves pending bytes.

### Requirement 6: Offer bounded local revision history and restore as a new save

**Priority:** should-have

As a document owner, I want OneMount to preserve pending data during rotation and restore when the user enables history. [B012](../../backlog/README.md)

#### Acceptance Criteria

1. IF the user enables history, THEN THE SYSTEM SHALL preserve pending data during rotation and restore. Only eligible confirmed history expires. Restore creates a new revision and disabling history leaves all outstanding saves intact.

## Correctness Properties

- **CP-001** — A failed record and its bytes survive restart.
- **CP-002** — Each acknowledged save is confirmed or listed for recovery.
- **CP-003** — Auth expiry pauses only its account.
- **CP-004** — Failed, offline, pending, conflict and confirmed states are distinguishable after restart.
- **CP-005** — Health reports the stall within one additional check interval.
- **CP-006** — Only eligible confirmed history expires.

## Success Criteria

All required cases have reproducible evidence. Record any optional deferral against its backlog ID before sign-off.
