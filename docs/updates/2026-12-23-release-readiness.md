# Release readiness and mounted editor rehearsal

**Date** 2026-12-23

## Summary

Opened [Spec 003](../specs/003-release-readiness/tasks.md) for R004 and retained the production hold. Preserved prior logins on cancelled replacement, serialized renewal per login, corrected stale fallback selection, propagated prefetch cancellation and handled transient download responses. Replaced direct cache access in system probes with a FUSE mount. Reduced repeated metadata work for desktop status and corrected Ubuntu package build paths.

## Verification

The [evidence log](../specs/003-release-readiness/verification.md) records the Docker selections, desktop timings, heap measurements, source digests and outstanding release checks. Real OnlyOffice with simulated Graph passed the save and disk-refusal cases. Nemo 6.0.2 initially returned Unknown for a modified file. Fixed the host-to-mount path conversion and the one-argument callback, then verified the pending edit emblem. Full cold listings now avoid redundant database updates for ordinary children. A read-only Docker file bind retained a stale login fixture until a new container was created. Two clean Ubuntu package builds matched. Rebuilds with the latest changes and a warm dependency cache also matched. The updated package installed and uninstalled in a network-isolated container. No live login or user document was accessed.

## Remaining work

B020 initially exceeded its heap target. The [directory memory follow-up](2026-12-23-directory-memory.md) records the local fix and remaining limits. Verify the remaining desktop, account, release and maintenance checks in R004. [Live qualification](../4-testing/resource-pressure-qualification.md) needs authorized disposable fixtures and a reviewed candidate. Its seven-day clock has not started.
