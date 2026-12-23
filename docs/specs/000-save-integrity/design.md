---
title: Durable document saves design
doc_type: spec
artifact_type: design
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Technical Design

## Overview

Protect a writer from apparent success followed by stale content. Acknowledgement means the local revision and replay record survive process death. Remote completion is a separate observable event.

## High-Level Design

Key each journal head by the original inode ID in the mount database and check its account at recovery. Store the remote ID separately until the current generation completes. A single mount mutex orders working-file mutations, snapshot publication, replacement and completion. Each upload streams outside the mutex. Large local copies can delay unrelated writers. Track generation, parent, base ETag, length, checksum, immutable content path and operation state. Never hold inode locks across Graph requests. A write accepts bytes into staging. At fsync or dirty flush, sync content, publish under a unique name, sync its directory and commit the pending record in the durable metadata store before success. Preserve the first failure across handles. A failed operation must leave the last committed revision readable.

Workers claim a specific generation. Publish only verified content, compare the completion generation with the current head in one transaction and queue any successor. Use a recoverable replacement intent with old and staged IDs. Commit the local name switch atomically. For remote replacement, condition on the destination version, verify the new object and retain the prior recovery copy until confirmation. Where conditional replacement is unavailable, preserve both and surface a conflict. Never schedule an unconditional delete before replacement. Reconcile ambiguous outcomes by reading remote identity and content before retry.

### Flush and status publication

Attempt sync before closing the cached descriptor. Retain the first failed status, including a rejected upload session, even if close succeeds. Preserve a local errno where available and use EIO for an unclassified cache failure. A successful close alone cannot prove that the local replay record is durable.

Release the inode write lock before looking up the path or deriving status. A cache miss can read the same inode. Use an independent read-only descriptor for checksum comparisons so status checks cannot close the writer’s descriptor. Limit the publication lock to updating the stored attributes and send notifications after unlocking.

## Requirement Coverage

| Requirement | Acceptance Criteria | Design Coverage | Validation Approach |
|---|---|---|---|
| Requirement 1 | AC1 | Propagate the first errno through Flush and Fsync, keep dirty state until commit and retain failed content for export. | Fault table with application return codes, dirty state and previous bytes |
| Requirement 2 | AC1 | Stage immutable bytes before the database transaction and recover abandoned staging separately from committed records. | Crash matrix with restart readback and injected database errors |
| Requirement 3 | AC1 | Compare generation on completion, enqueue the latest pending revision and retain superseded content until its successor is safe. | Ordered and reversed completion traces including edits during streaming |
| Requirement 4 | AC1 | Journal name replacement before changing mappings, defer destructive cleanup and propagate tracking failures. | Fault matrix covering overwrite, offline rename, restart and ambiguous remote success |
| Requirement 5 | AC1 | Check pending generations before checksum fallback, hydration, invalidation and deletion. Use conditional upload and keep both on conflict. | Two-client edit and delete cases with independent byte comparisons |
| Requirement 6 | AC1 | Record sanitized filesystem call order for real DOCX and XLSX fixtures, replay direct writes and temporary replacement in integration tests. | Original and edited fixture comparisons, observed editor version and save sequence |

## Low-Level Design

Begin with a failing FUSE test. Keep test inputs independent of the production mount. Make commit idempotent for duplicate flushes on the same handle. After local commit the journal itself is the queue of record. A failed worker wake-up leaves the revision pending. Only failures before durable admission fail the save. Return EIO for an unexplained short write and preserve the error for sync. Test zero-length truncation and replacement across directories.

### Editor saves

[OnlyOffice 10.0.0](../../updates/2026-12-23-onlyoffice-save.md#observed-save-sequence) writes through an existing descriptor and sets the intended length even after a failed write. A subsequent nonzero resize must preserve that error and leave the working bytes intact. Directory refreshes must preserve inode identity across the write, resize and final flush. Verify reopening in the editor and compare the external copy to a separate download.

### Journal and replay

Each staged revision is a private file in `saved-revisions` next to the mount database. Sync the file, link it under a unique name, sync the directory and write its description and generation to the synchronous bbolt bucket `save-heads-v1`. Repeated syncs without another edit reuse the head. Recover before starting transfer workers. Verify size and QuickXORHash before restoring a working copy. A divergent working file is retained separately. Unreferenced files never authorize an upload.

A file replacement commits the new name, source, destination and recovery copy in one head. Directory moves use the existing mutation queue. Conditional requests use the observed ETag or require an absent destination. A worker can advance the base revision of a newer save. Only completion of the current generation can clear its head. A conflicting delta or rejected precondition freezes publication, retains local bytes and leaves the other client's version in OneDrive. A deletion leaves the local copy available. An explicit unlink can cancel a new local creation by deleting its journal entry before removing its cache. A pending replacement, existing remote item, conflict or in-flight upload returns EBUSY.

See the [implementation evidence](../../updates/2026-12-23-save-integrity.md#verification) for the limits of the fixture tests.

## Correctness Property Coverage

| Property | Design Behavior | Validation Direction |
|---|---|---|
| CP-001 | Propagate the first errno through Flush and Fsync, keep dirty state until commit and retain failed content for export. | T001 |
| CP-002 | Stage immutable bytes before the database transaction and recover abandoned staging separately from committed records. | T002 |
| CP-003 | Compare generation on completion, enqueue the latest pending revision and retain superseded content until its successor is safe. | T003 |
| CP-004 | Journal name replacement before changing mappings, defer destructive cleanup and propagate tracking failures. | T004 |
| CP-005 | Check pending generations before checksum fallback, hydration, invalidation and deletion. Use conditional upload and keep both on conflict. | T005 |
| CP-006 | Record sanitized filesystem call order for real DOCX and XLSX fixtures, replay direct writes and temporary replacement in integration tests. | T006 |

## Operational Considerations

The new journal supersedes same-ID legacy checkpoints on commit. Before rollout, migrate other legacy pending uploads by copying and verifying content before switching the index. Keep unreadable sessions quarantined and visible. Refuse a writable downgrade while pending records cannot be represented. Export first and retain the original store.

Restrict recovery data to the owning account. Never log document contents, tokens, paths or account identifiers. Use disposable test accounts. Review storage, access boundaries, fault coverage and recovery instructions before promotion.

## Validation Strategy

Follow the [Docker test protocol](../../guides/ai-agent/AGENT-RULE-Testing-Conventions.md) and [root testing instructions](../../../AGENTS.md). Run unit and race checks in Docker. For integration and system tests use `./scripts/timeout-test-wrapper.sh "TestPattern" 60` with the actual test selector and `-f docker/compose/docker-compose.auth.yml` for authenticated Compose runs. Split soak probes into bounded checks against a persistent isolated fixture. Record build, inputs, injected faults, exit status, expected and actual byte comparison results and residual risks. A skipped case remains unverified.

## Open Questions

**D001 resolved** — [UC-FS-003](../../1-requirements/srs/4-use-cases.md#L57) and the [conflict policy](../../2-architecture/software-design-specification.md#L793) govern replacement. Keep the local name, preserve the remote version as a timestamped conflict copy, notify the user and retain both until resolution. Block unsafe replacement. B010 owns the remaining user workflow. B017 verifies conditional operations by account type before rollout.
