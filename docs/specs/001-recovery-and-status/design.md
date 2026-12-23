---
title: Recovery and user-visible status design
doc_type: spec
artifact_type: design
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Technical Design

## Overview

Let a user identify and recover a pending save without clearing cache. Consume the revision and replacement records from Spec 000. Preserve each account boundary during replay.

## High-Level Design

Use Spec 000's durable account and generation keys. Persist state transitions queued → transferring → confirmed, or blocked, failed or conflict. Record retry count, next attempt, resumable offset, base ETag and sanitized failure class. Restore abandoned leases on startup. Reconcile uncertain remote outcomes before resuming. Keep data pinned until confirmed or the user explicitly discards that revision. Exhaustion stops automatic retries and leaves export and retry available.

Expose generation-aware snapshots through existing status, xattrs and D-Bus plus a local recovery listing. Notification delivery is best effort. Derive status from durable state on reconnect. A watchdog inspects progress outside worker locks and never forces unmount while writes are uncommitted. Separate optional history quota from mandatory recovery storage. Restore into a new generation through the normal commit path.

## Requirement Coverage

| Requirement | Acceptance Criteria | Design Coverage | Validation Approach |
|---|---|---|---|
| Requirement 1 | AC1 | Replace terminal cleanup with a durable failed state. Resume only against a matching session and generation. | Retry exhaustion, expired session and duplicate callback traces |
| Requirement 2 | AC1 | Reconcile remote identity before replay and quarantine unverifiable or orphaned records without discarding data. | Two consecutive cold starts at each recovery boundary including legacy records |
| Requirement 3 | AC1 | Separate transport, auth, throttling and permanent errors. Use bounded backoff and check the remote base version on resume. | Two-account reconnect and refresh tests with independent remote readback |
| Requirement 4 | AC1 | Persist status before signaling, deduplicate alerts and expose recovery actions to the owning user only. | Verify both conflict copies after restart, notification without a bus and denied cross-account operation |
| Requirement 5 | AC1 | Use monotonic progress timestamps, bounded probes, cancellation and a guarded restart with a diagnostic snapshot. | Blocked worker and idle control with elapsed times and remount readback |
| Requirement 6 | AC1 | Keep separate retention metadata and quota, default history off and require explicit selection of account and revision. | Quota, restore, disabled-history and pending-data isolation cases |

## Low-Level Design

Spec 000 must provide stable generations, durable intent and replacement records before T001 can complete. Exercise recovery against its fixtures. Record state changes transactionally before publishing events. Suppress stale callbacks using account, item and revision together. Refuse export over an existing file without confirmation. Retry uses the same generation. Quarantine corrupt records and expose a recovery error. Releasing a failed job must leave its journal record intact.

## Correctness Property Coverage

| Property | Design Behavior | Validation Direction |
|---|---|---|
| CP-001 | Replace terminal cleanup with a durable failed state. Resume only against a matching session and generation. | T001 |
| CP-002 | Reconcile remote identity before replay and quarantine unverifiable or orphaned records without discarding data. | T002 |
| CP-003 | Separate transport, auth, throttling and permanent errors. Use bounded backoff and check the remote base version on resume. | T003 |
| CP-004 | Persist status before signaling, deduplicate alerts and expose recovery actions to the owning user only. | T004 |
| CP-005 | Use monotonic progress timestamps, bounded probes, cancellation and a guarded restart with a diagnostic snapshot. | T005 |
| CP-006 | Keep separate retention metadata and quota, default history off and require explicit selection of account and revision. | T006 |

## Operational Considerations

Preserve unknown journal versions read-only and keep an export path. An older client may resume only after outstanding generations are confirmed or exported and the previous store is restored. Never delete cache as a recovery step.

Restrict recovery data to the owning account. Never log document contents, tokens, paths or account identifiers. Use disposable test accounts. Review storage, access boundaries, fault coverage and recovery instructions before promotion.

## Validation Strategy

Follow the [Docker test protocol](../../guides/ai-agent/AGENT-RULE-Testing-Conventions.md) and [root testing instructions](../../../AGENTS.md). Run unit and race checks in Docker. For integration and system tests use `./scripts/timeout-test-wrapper.sh "TestPattern" 60` with the actual test selector and `-f docker/compose/docker-compose.auth.yml` for authenticated Compose runs. Split soak probes into bounded checks against a persistent isolated fixture. Record build, inputs, injected faults, exit status, expected and actual byte comparison results and residual risks. A skipped case remains unverified.

## Open Questions

**D001 resolved** — Keep the existing status strings and D-Bus signature. The explicit recovery listing supplies generation, offline state, failure reason and conflict name. Verify individual desktop integrations under B021 before release.
