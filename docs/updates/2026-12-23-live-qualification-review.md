# Live qualification feasibility review

**Date** 2026-12-23

## Summary

The earlier split documented the protocol but missed implementation of the long-lived test environment. [Spec 002](../specs/002-resource-pressure/tasks.md) adds T005.6, T005.7 and T005.8 for the runner, offline rehearsal and supervised smoke test. The [runbook](../4-testing/resource-pressure-qualification.md) proposes a daily schedule and separates uninterrupted observation from destructive faults.

## Verification

Reviewed the mount lifecycle, editor and direct cloud paths, wrapper cleanup and offline pressure matrix. None provides a persistent qualifying week. The proposed cadence yields 56 active slots and 112 normal saves per account class before fault cases. No service access or runtime test was performed during this review.

## Remaining work

Build and rehearse the runner, calibrate host limits and review coverage before freezing the candidate. The duration remains the original B017 policy choice. Production writing stays on hold.
