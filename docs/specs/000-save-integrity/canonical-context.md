---
title: Save integrity evidence and scope
doc_type: spec
artifact_type: canonical-context
status: draft
owner: OneMount maintainers
last_reviewed: 2026-12-23
---

# Canonical Context

## Purpose

The reported missing edits occurred in OneDriver. They establish the user workflow to qualify. Only reproducible OneMount tests establish the behavior of this implementation.

## Authority Hierarchy

Follow repository instructions and durable integrity requirements. Use the selected source revision and test evidence for implementation claims. Keep local acceptance, cloud confirmation and editor behavior distinct.

## Always-Canonical External Sources

| Source | Authority reason | Handling |
|---|---|---|
| `AGENTS.md` | Testing protocol | Use Docker and bounded integration runs |
| `docs/1-requirements/srs/3-specific-requirements.md` | Durable reliability requirements | Review before promotion |
| `internal/fs/save_journal.go` | On-disk publication and replay | Check the candidate build before recovery |

## Spec-Canonical Working Sources

| Source | Role | Scope | Notes |
|---|---|---|---|
| `requirements.md` | Acceptance | B001–B006 | Includes OnlyOffice |
| `design.md` | Save and replay contract | T001–T005 | D001 resolved by UC-FS-003. B017 owns live tests. |
| `tasks.md` | Execution evidence | T001–T007 | Review before rollout |

## Imported Sources

| Spec path | Source path | Source revision or date | Status | Canonical scope | Promotion target |
|---|---|---|---|---|---|
| `requirements.md` | `docs/backlog/sources.md` | 2026-12-23 | summarized | Reported failures and candidate scenarios | `docs/4-testing/manual-crash-recovery-testing.md` |

## Non-Canonical Background Sources

| Source | Reason non-canonical | Handling |
|---|---|---|
| `docs/updates/2026-12-23-production-risk-review.md` | Earlier source snapshot | Preserve the incident context and retest hypotheses |

## Promotion Map

| Spec-local content | Durable destination or route | Required before closure |
|---|---|---|
| Save guarantees | `docs/1-requirements/srs/3-specific-requirements.md` | yes |
| Journal and namespace rules | `docs/2-architecture/software-design-specification.md` | yes |
| Offline replay | `docs/3-implementation/offline-functionality.md` | yes |
| Failure matrix | `docs/4-testing/manual-crash-recovery-testing.md` | yes |
