# Desktop restart, account isolation and Debian package checks

**Date** 2026-12-23

## Summary

[Spec 003](../specs/003-release-readiness/tasks.md) covers B022 and B023. A private bus connection now belongs to each running status server. Only a registered owner publishes discovery information. Nemo refreshes visible rows on loss and return of the service. When two mounts are visible, their file attributes keep identical relative paths distinct.

The first offline package probe mounted the cache but lacked volume metadata because startup tried to fetch the online profile. The CLI now uses the cached account label offline. The virtual lookup also bypasses parent enumeration. A race run had exceeded the existing 10 ms assertion at 11.62 ms. After this change the lookup took 128 µs with the same assertion.

## Verification

### Desktop

The [rehearsal](../4-testing/release-readiness.md#nemo-desktop-rehearsal) used Ubuntu 24.04, Nemo 6.0.2, nemo-python 6.0.0, python3-dbus 1.3.2 and D-Bus 1.14.10 in Docker with networking disabled. The race selection passed 52 filesystem tests without skips. Two CLI volume tests and 70 Python tests passed. Both mounted probes also passed in a normal build.

The [probe](../../internal/fs/nemo_real_test.go) recorded the following normal-build timeline from driver startup. Times include observation and polling delays. The real Nemo extension accepted these emblems on Xvfb. No human assessed theme rendering.

| Elapsed | Event |
|---|---|
| 498 ms | Discovered the registered service |
| 625 ms | Accepted the pending edit emblem |
| 626 ms | Received Syncing and accepted its emblem |
| 732 ms | After service stop and discovery file removal, showed Error from the mounted xattr |
| 844 ms | Rediscovered the service and retained Error |
| 845 ms | Received Conflict and accepted the warning emblem |

The test checked mounted volume content and status xattrs before, during and after the interruption. The mount stayed active while the status service restarted.

### Synthetic concurrency

Two isolated caches and FUSE mounts used different synthetic identities, the same filename and item ID, and opposing statuses. Two Nemo processes accepted pending edit on A and error on B. The second used a separate desktop bus to prevent window forwarding. Two independent D-Bus clients queried the services on the same bus. Every response matched, including 100 further A calls after B stopped.

Each cell shows p50 / p95 in microseconds across 100 normal-build samples. The last two rows compare the same 32 warm IDs in process. There is no batch D-Bus call.

| Operation | A | B |
|---|---:|---:|
| One D-Bus request, sequential | 186.5 / 257.1 | 186.0 / 244.0 |
| One D-Bus request, both clients active | 213.2 / 271.0 | 212.6 / 277.4 |
| 32 individual local lookups | 1.09 / 1.25 | 1.07 / 1.68 |
| One local batch of 32 | 1.58 / 5.61 | 1.65 / 2.85 |

Batching was slower for these warm explicit statuses. This does not predict cold-cache or live latency.

### Packaging

Two clean local clones used the same isolated input commit `bc0d0769dc56e4649a51a278f074d6eb493d65b4`, tree `2cf25dfa38082748bf52cc99206a995a62f2c47e`, based on fdf5a77 plus the pending browsing, desktop and packaging changes before the evidence edits. This temporary build identity is outside the project branch. Both builds used the same warmed builder image `sha256:35fa080e8d2b571d90ecf37371e13aba461057006843b3c3ef90002aa4da9c43`. The [builder](../../scripts/build-deb-package.sh) reads Debian version 0.1.0rc1-1 from the Ubuntu changelog. Both changelogs and version bump rules include the revision.

Byte comparisons passed for all four outputs. The missing Debian revision warning disappeared. The separate debugedit diagnostic about DWARF version 0 for the two Go binaries remains for hosted artifact review in T006.3.

| Artifact | SHA-256 |
|---|---|
| Upstream archive | `fde383c07731f9e6ef27573ed9e0adb3d48836fabeb1c0978df345440c37f5d8` |
| Debian archive | `602aa384523540bf8316d24971052eff687d320c53d130e3c6136b4e0290aca8` |
| Source descriptor | `ac08152767751f5dfad0aafe1ceaace72ff09a2be79bc0f46a29644773a746ae` |
| amd64 package | `9606487b7293d0c2a3a5373873c10a5c96d1ea052051856c4e380e9adea743ea` |

The [package probe](../../scripts/verify-deb-user-service.sh) used image `sha256:19468576e1d3590c69594bb349a936a4a2ded29314ac98dcb79b5cf47ba72667`, systemd 255.4 and FUSE 3.14.0. Installation, enablement and startup of the installed template passed with no unit overrides. The user manager reported active, the mount existed and the synthetic volume name matched. Disabling stopped and unmounted the instance. Purge succeeded, the binary was gone and the user manager reported the unit missing after reload.

The isolated manager ran without a system bus. The package removal hooks logged three failed system bus connections. They target system units even though OneMount installs a user unit. This check explicitly stopped the user unit before removal. T006.3 must review that behavior on a full systemd host before relying on automatic cleanup during upgrades.

## Remaining work

D001 approval and two isolated disposable accounts are still required for T005.3. Retain the production hold. Hosted CI, retained artifacts and maintainer review remain open. No live identity was used, no package was published and no host service was changed.
