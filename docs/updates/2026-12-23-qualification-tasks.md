# Qualification and release task split

**Date** 2026-12-23

## Summary

[Spec 002](../specs/002-resource-pressure/tasks.md) separates the written protocol from host limits, candidate approval, live execution, rollback and signed review. [Spec 003](../specs/003-release-readiness/tasks.md) preserves the former task IDs as group headings for the six split tasks. Numbered subtasks distinguish completed local checks from outstanding verification.

## Verification

Reviewed task evidence, dependencies and mappings against the [qualification runbook](../4-testing/resource-pressure-qualification.md) and [release evidence](../specs/003-release-readiness/verification.md). Spec 002 has five completed and five open tasks. Spec 003 has seven completed and eleven open tasks. This planning change adds no runtime or live evidence.

## Remaining work

Agree host limits while completing outstanding R004 checks. Spec 003 T008 gates the candidate freeze in Spec 002 T005.3. The 168-hour live trial has not started. Production writing remains on hold.
