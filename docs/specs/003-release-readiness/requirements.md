---
title: Release readiness requirements
doc_type: spec
artifact_type: requirements
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Requirements

## Introduction

Protect existing accounts and document edits while resolving contradictory release reports.

## Goals

Establish the evidence needed by [R004](../../roadmap/README.md) before live production qualification.

## Glossary

A fixture contains disposable synthetic data. A live result requires the real client or service named by the check.

## Non-Goals

No deployment or expansion of authorized accounts. The sustained editing trial belongs to [Spec 002](../002-resource-pressure/tasks.md).

## Durable Source Baseline

[Source ledger](../../backlog/sources.md) and [backlog](../../backlog/README.md) B018–B024 govern scope. Historical success reports need a reproducible current check. Each acceptance criterion covers all its mapped subtasks. A completed fixture or historical package check cannot satisfy an outstanding live, desktop or candidate check.

## Durable Impact

Record decisions and residuals in [release readiness](../../4-testing/release-readiness.md) and update planning status after review.

## Requirements

### Requirement 1: Preserve account identity during sign-in and renewal

**Priority:** must-have

As a maintainer, I want evidence for B018 before relying on this build for editing.

#### Acceptance Criteria

1. IF a sign-in fails or a credential rotates, THEN THE SYSTEM SHALL retain the previous usable login on failure, persist only the intended identity and verify launcher discovery, live renewal and two isolated accounts.

### Requirement 2: Reconcile test classifications and checksum evidence

**Priority:** must-have

As a maintainer, I want evidence for B019 before relying on this build for editing.

#### Acceptance Criteria

1. IF a test suite selects offline cases, THEN THE SYSTEM SHALL exclude interactive authentication, inventory runnable cases separately from helpers and assert independent content and checksum vectors.

### Requirement 3: Measure first listing and directory prefetch

**Priority:** must-have

As a maintainer, I want evidence for B020 before relying on this build for editing.

#### Acceptance Criteria

1. IF a cold directory opens and prefetch completes, THEN THE SYSTEM SHALL return the complete first listing, avoid content fetches, measure API calls and duration, keep memory growth below 20% and cached access below 50 ms.

### Requirement 4: Exercise deterministic integration and desktop workflows

**Priority:** must-have

As a maintainer, I want evidence for B021 before relying on this build for editing.

#### Acceptance Criteria

1. IF a save or download changes state, THEN THE SYSTEM SHALL replace timing assumptions with observed completion, check realistic mock responses, and verify integration, UI and property coverage.

### Requirement 5: Verify desktop metadata and service fallback

**Priority:** must-have

As a maintainer, I want evidence for B022 before relying on this build for editing.

#### Acceptance Criteria

1. IF desktop clients inspect a mount, THEN THE SYSTEM SHALL preserve virtual metadata, xattrs and status through discovery delays and service loss, verify signal order and measure concurrent and batch latency.

### Requirement 6: Verify Docker and release reproducibility

**Priority:** must-have

As a maintainer, I want evidence for B023 before relying on this build for editing.

#### Acceptance Criteria

1. IF a candidate is built and tested, THEN THE SYSTEM SHALL isolate credentials, observe replacement through the test mount, retain artifacts, enforce CI timeouts and reproduce release packages.

### Requirement 7: Review credential handling and release maintenance

**Priority:** must-have

As a maintainer, I want evidence for B024 before relying on this build for editing.

#### Acceptance Criteria

1. IF a credential is updated or a candidate is reviewed, THEN THE SYSTEM SHALL preserve owner-only storage, redact responses, verify rotation and record static checks, dependency maintenance and audit dispositions.

### Requirement 8: Review release findings before live qualification

**Priority:** must-have

As a maintainer, I want evidence for R004 before relying on this build for editing.

#### Acceptance Criteria

1. IF the release candidate enters qualification, THEN THE SYSTEM SHALL retain the hold until all R004 findings have evidence, owners and reviewed dispositions and route release blockers to Spec 002.

## Correctness Properties

- **CP-001** — When a sign-in fails or a credential rotates, retain the previous usable login on failure, persist only the intended identity and verify launcher discovery, live renewal and two isolated accounts.
- **CP-002** — When a test suite selects offline cases, exclude interactive authentication, inventory runnable cases separately from helpers and assert independent content and checksum vectors.
- **CP-003** — When a cold directory opens and prefetch completes, return the complete first listing, avoid content fetches, measure API calls and duration, keep memory growth below 20% and cached access below 50 ms.
- **CP-004** — When a save or download changes state, replace timing assumptions with observed completion, check realistic mock responses, and verify integration, UI and property coverage.
- **CP-005** — When desktop clients inspect a mount, preserve virtual metadata, xattrs and status through discovery delays and service loss, verify signal order and measure concurrent and batch latency.
- **CP-006** — When a candidate is built and tested, isolate credentials, observe replacement through the test mount, retain artifacts, enforce CI timeouts and reproduce release packages.
- **CP-007** — When a credential is updated or a candidate is reviewed, preserve owner-only storage, redact responses, verify rotation and record static checks, dependency maintenance and audit dispositions.
- **CP-008** — When the release candidate enters qualification, retain the hold until all R004 findings have evidence, owners and reviewed dispositions and route release blockers to Spec 002.

## Success Criteria

All seven dispositions reviewed. A missing live check remains explicit and blocks its dependent release claim.
