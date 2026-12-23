---
title: Recovery context and precedence
doc_type: spec
artifact_type: canonical-context
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Canonical Context

## Purpose

This package depends on the durable save design and reconciles older reports that conflate retry state, local retention and remote confirmation.

## Authority Hierarchy

Repository instructions and durable requirements govern this work. Current source and reproducible tests establish behavior. This package describes proposed recovery behavior only.

## Always-Canonical External Sources

| Source | Authority reason | Handling |
|---|---|---|
| `AGENTS.md` | Project workflow | Follow current Docker rules |
| `docs/1-requirements/srs/3-specific-requirements.md` | Integrity and recovery | Review NFR-REL-002 and NFR-REL-003 |
| `internal/fs/upload_manager.go` | Current cleanup and retry paths | Recheck against the selected build |

## Spec-Canonical Working Sources

| Source | Role | Scope | Notes |
|---|---|---|---|
| `requirements.md` | Proposed outcomes | B007–B012 | Keep history optional |
| `design.md` | Replay contract | Account and revision isolation | D001 preserves existing status clients |
| `tasks.md` | Implementation order | Recovery and status | Check traceability before each task |

## Imported Sources

| Spec path | Source path | Source revision or date | Status | Canonical scope | Promotion target |
|---|---|---|---|---|---|
| `design.md` | `docs/2-architecture/software-design-specification.md#document-save-journal` | 2026-12-23 | adapted | Durable generation and replacement intents | `docs/2-architecture/software-design-specification.md` |
| `requirements.md` | `docs/backlog/sources.md` | 2026-12-23 | summarized | Failure hypotheses and verification scope | `docs/4-testing/manual-crash-recovery-testing.md` |

## Non-Canonical Background Sources

| Source | Reason non-canonical | Handling |
|---|---|---|
| `docs/reports/verification-report.md` | Earlier release snapshot | Use for regression scenarios only |

## Promotion Map

| Spec-local content | Durable destination or route | Required before closure |
|---|---|---|
| Retry, restore and recovery actions | `docs/3-implementation/offline-functionality.md` | yes |
| Recovery acceptance and compatibility | `docs/4-testing/manual-crash-recovery-testing.md` | yes |
