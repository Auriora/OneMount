---
title: Durable document saves requirements
doc_type: spec
artifact_type: requirements
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Requirements

## Introduction

Protect a writer from apparent success followed by stale content. Acknowledgement means the local revision and replay record survive process death. Remote completion is a separate observable event.

## Goals

Deliver R001 in the [roadmap](../../roadmap/README.md). Preserve edits without assuming a particular cause for the OneDriver incident.

## Glossary

A save is acknowledged when fsync or dirty flush succeeds. A successful write alone accepts bytes for staging. The latest committed content must remain recoverable until safely superseded or explicitly discarded. A remote confirmation must match that exact revision.

## Non-Goals

No changes to OneDriver or OnlyOffice, automatic repair of lost edits, or guarantee of immediate cloud availability. Other roadmap groups retain separate scope.

## Durable Source Baseline

[Specific requirements](../../1-requirements/srs/3-specific-requirements.md) define NFR-REL-002/003, FR-OFF-003/004 and FR-UI-003. The [source ledger](../../backlog/sources.md) records gaps between these goals and current evidence. The following criteria are proposed.

## Durable Impact

Promote accepted guarantees into the SRS, [design](../../2-architecture/software-design-specification.md), [offline guide](../../3-implementation/offline-functionality.md) and [crash recovery checks](../../4-testing/manual-crash-recovery-testing.md) after validation.

## Requirements

### Requirement 1: Report write, sync, queue and close errors to the editor

**Priority:** must-have

As a document owner, I want OneMount to return the first applicable error to the caller when a write, sync, queue or close fails. [B001](../../backlog/README.md)

#### Acceptance Criteria

1. IF a write, sync, queue or close fails, THEN THE SYSTEM SHALL return the first applicable error to the caller. Each failing operation returns the corresponding FUSE error and close cannot erase an earlier failure. Successful close cannot mask failed queue admission.

### Requirement 2: Commit local bytes and replay intent durably before acknowledging saves, including offline

**Priority:** must-have

As a document owner, I want OneMount to recover every acknowledged local save when the process exits at a commit boundary. [B002](../../backlog/README.md)

#### Acceptance Criteria

1. IF the process exits at a commit boundary, THEN THE SYSTEM SHALL recover every acknowledged local save. The latest acknowledged revision reopens byte-for-byte after restart. Serialization, database or directory sync failure prevents acknowledgement.

### Requirement 3: Serialize repeated saves by revision and keep newer work pending

**Priority:** must-have

As a document owner, I want OneMount to keep the newer revision pending until verified when a newer edit arrives during upload. [B003](../../backlog/README.md)

#### Acceptance Criteria

1. IF a newer edit arrives during upload, THEN THE SYSTEM SHALL keep the newer revision pending until verified. For saves A, B and C in order, the independent download after reconnect equals C. A late completion cannot clear B or C or mark them synced.

### Requirement 4: Replace documents safely through temporary files without early deletion

**Priority:** must-have

As a document owner, I want OneMount to preserve a recoverable original or its committed successor when a replacement is interrupted. [B004](../../backlog/README.md)

#### Acceptance Criteria

1. IF a replacement is interrupted, THEN THE SYSTEM SHALL preserve a recoverable original or its committed successor. Before success the original remains recoverable. After success the replacement reopens locally. A failed remote rename leaves recoverable bytes and a visible pending action.

### Requirement 5: Protect dirty content on reopen, remote change, conflict and eviction

**Priority:** must-have

As a document owner, I want OneMount to protect local content from stale reads when local edits overlap remote changes. [B005](../../backlog/README.md)

#### Acceptance Criteria

1. IF local edits overlap remote changes, THEN THE SYSTEM SHALL protect local content from stale reads. Reopen and copy return the latest local bytes. Conflicting remote content is preserved separately and cache eviction skips dirty data.

### Requirement 6: Reproduce OnlyOffice save, close, copy and reopen with real files

**Priority:** must-have

As a document owner, I want OneMount to allow the saved edit to be independently verified when an editor saves and closes a document. [B006](../../backlog/README.md)

#### Acceptance Criteria

1. IF an editor saves and closes a document, THEN THE SYSTEM SHALL allow the saved edit to be independently verified. A unique edit survives local reopen, copy and independent cloud download. On failure capture the actual editor response and preserve a recoverable version. A simulated flag change cannot pass.

## Correctness Properties

- **CP-001** — Each failing operation returns the corresponding FUSE error and close cannot erase an earlier failure.
- **CP-002** — The latest acknowledged revision reopens byte-for-byte after restart.
- **CP-003** — For saves A, B and C in order, the independent download after reconnect equals C.
- **CP-004** — Before success the original remains recoverable.
- **CP-005** — Reopen and copy return the latest local bytes.
- **CP-006** — A unique edit survives local reopen, copy and independent cloud download.

## Success Criteria

All required cases have reproducible evidence. Record any optional deferral against its backlog ID before sign-off.
