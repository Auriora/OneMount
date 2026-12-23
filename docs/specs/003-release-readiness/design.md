---
title: Release readiness design
doc_type: spec
artifact_type: design
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Technical Design

## Overview

Compare each historical assertion with the current implementation and preserve negative results.

## High-Level Design

Keep account fixtures and private bus instances separate from the desktop. Exercise production code with controlled inputs, then verify the remaining service and UI behavior on approved test installations.

## Requirement Coverage

| Requirement | Acceptance Criteria | Design Coverage | Validation Approach |
|---|---|---|---|
| Requirement 1 | AC1 | Preserve account identity during sign-in and renewal | Test cancelled sign-in, encoded redirects, account migration and expiry against fixtures before disposable live verification |
| Requirement 2 | AC1 | Reconcile test classifications and checksum evidence | Compare literal expected vectors, failure cases and the Docker runner selection against the historical inventories |
| Requirement 3 | AC1 | Measure first listing and directory prefetch | Measure a fixed tree, compare enabled and disabled runs, check file managers and document configuration and ADR-003 |
| Requirement 4 | AC1 | Exercise deterministic integration and desktop workflows | Reproduce timing failures and compare mounted editor output with an independent fixture, tracking remaining UI and property cases |
| Requirement 5 | AC1 | Verify desktop metadata and service fallback | Use a private session bus, real client checks, virtual files, status transitions and xattr boundary tests |
| Requirement 6 | AC1 | Verify Docker and release reproducibility | Check synthetic renewal, wrapper exit behavior, build inputs, repeated artifact digests and CI evidence |
| Requirement 7 | AC1 | Review credential handling and release maintenance | Exercise synthetic replacement and log checks, run static checks and reconcile maintainer-supplied dependency status |
| Requirement 8 | AC1 | Review release findings before live qualification | Review B018–B024 evidence, privacy and outstanding conditions with maintainers before Spec 002 T005.3 |

## Evidence boundaries

Each group separates the available evidence from the outstanding checks. D001 governs live access in T001.2, T003.3 and T005.3. Local pressure, fixture, packaging and maintenance checks can proceed independently. T008 reviews the same candidate and records any evidence that needs repeating after a change. The sustained live editing window belongs to Spec 002.

## Low-Level Design

Keep the fast attribute lookup for directories unrelated to a pending edit. Use the complete listing for the affected directory and for pending moves. Measure a mounted control and two saturated transfer cycles against the same nested tree. Compare cached read latency and retained heap independently of the provisional process RSS limits.

Observe directory promotion, active requests, queue removal and confirmed status. Reopen the durable journal before large-file publication. Verify warning dialogs separately from the preserved bytes. Compare offline writes, error and conflict states with journal snapshots, notification delivery, xattrs and exported revisions.

Stage fresh sign-in separately from stored credentials. Validate identity before replacing the account file. Serialize form data once. Load fixtures in an isolated cache. Compare expected content outside the mount. Record measured intervals, counts, skips and failures separately. Verify packaging from identical clean inputs.

## Correctness Property Coverage

| Property | Design Behavior | Validation Direction |
|---|---|---|
| CP-001 | Preserve account identity during sign-in and renewal | T001.1, T001.2 |
| CP-002 | Reconcile test classifications and checksum evidence | T002 |
| CP-003 | Measure first listing and directory prefetch | T003.1, T003.2, T003.3 |
| CP-004 | Exercise deterministic integration and desktop workflows | T004.1, T004.2, T004.3 |
| CP-005 | Verify desktop metadata and service fallback | T005.1, T005.2, T005.3, T005.4 |
| CP-006 | Verify Docker and release reproducibility | T006.1, T006.2, T006.3 |
| CP-007 | Review credential handling and release maintenance | T007.1, T007.2 |
| CP-008 | Review release findings before live qualification | T008 |

## Directory memory

Prefetch and foreground enumeration share a metadata-only path. Write clean, unreferenced remote file observations in transactions of up to 64 rows. Coordinate first lookup with publication and preserve open files and pending edits. Pack complete remote child lists in name order and expand them before mutation. A single stat can search a fresh list by name. Cached enumeration decodes snapshots with up to six workers per listing. The mount disables READDIRPLUS so a names-only read does not register every child with the kernel. For fresh packed directories without pending saves, attribute requests reserve stable kernel numbers. A later open reuses the number and creates a live node. Compact reservations still grow with distinct lookups.

## Operational Considerations

Keep tokens, response bodies, personal paths and raw diagnostic output private. Preserve stopped caches for rollback. Never use a personal login as a fallback for tests.

## Validation Strategy

Follow [Docker conventions](../../../AGENTS.md). Use the 60-second timeout wrapper for integration tests, the auth override for authenticated runs and independent readback for live claims. Record actual service, build and test boundaries.

## Open Questions

D001 remains open. Confirm the supported disposable account classes, authorized operations and reviewer before live validation. See [live isolation](../../4-testing/release-readiness.md#live-isolation).
