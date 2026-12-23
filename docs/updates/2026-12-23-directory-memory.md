# Directory memory and mounted listings

**Date** 2026-12-23

## Summary

[Spec 003 T003.1](../specs/003-release-readiness/tasks.md) addresses B020. Prefetch and foreground listing now keep clean, unused remote file metadata in bounded database batches. Complete remote directories retain compact child IDs. File lookup reserves a kernel number and opening the file binds a live node with its stored revision. Plain Linux FUSE enumeration no longer requests attributes for every entry. Local edits and pending replacements retain precedence.

## Verification

The [normal and race builds](../specs/003-release-readiness/verification.md#final-build-comparison) each passed all six heap and latency checks. Four workers missed the latency target in some race runs. Eight exceeded the warm heap limit. Six passed both checks. In the initial race comparison at 10000 files the prefetch sample fell from 8005192 to 1796400 retained bytes. Warm p99 increased from 5.336 to 26.510 ms. Mounted enumeration left all 128 files unbound. Requesting attributes for 1000 files initially retained 1000 full nodes. Reserving kernel numbers reduced that count to zero and heap growth from 24.9% to 6.3%. Tests covered concurrent lookup, metadata persistence, editor replay and save recovery. OnlyOffice on a private desktop passed the DOCX and XLSX save and disk-full scenarios with simulated Graph. Nemo displayed the pending edit emblem. One mock directory deletion check skipped its final verification.

## Remaining work

Measure process memory and swap with representative IDs, deeper trees, desktop attribute requests and live service latency. Attribute reservations still consume memory. Open files and directories with pending edits need separate measurements. Rebuild the release candidate after review. Production writing remains on hold. No live account was accessed and no qualification clock started.
