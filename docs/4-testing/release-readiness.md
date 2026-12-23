# Release readiness

Production writing remains on hold. [Spec 003](../specs/003-release-readiness/tasks.md) records work on B018–B024. Review its [evidence](../specs/003-release-readiness/verification.md) before starting [Spec 002 live editing](resource-pressure-qualification.md).

## What the qualification establishes

Use one fixed candidate, a real FUSE mount, the supported desktop editors and disposable OneDrive accounts. Edit synthetic documents through the mount. After each save check the acknowledgement, close, reopen and copy out. After publication download independently through another client and compare against an expected copy kept outside the mount. A local reopen alone can read cached data. A failed publication must leave visible, recoverable bytes. A silent reversion is a stop condition.

The [runner](qualification-runner.md) passed offline rehearsal. Live bindings and the supervised smoke test remain open. Seven days is the observation window inherited from the hardening plan. There is no established day-seven transition. Repeated work and idle cycles let us check whether memory returns to its agreed range, queues drain, renewed access survives restarts and stale metadata or delayed transfers accumulate. Deliberately schedule contention, loss of connectivity, competing edits, crashes and recovery. Elapsed time alone exercises none of those reliably. Freeze the build, collect a continuous timeline and follow the [stop and review rules](resource-pressure-qualification.md#seven-consecutive-days).

## Test selection

Use a private Docker test checkout with FUSE, a private desktop session, fixture-only settings and no network for local checks. The [inventory](../../scripts/test-inventory/main.go) runs as `go run ./scripts/test-inventory` inside the builder. It counts build-selected Go test signatures separately from hooks and helpers. Prefix counts do not measure executed tests or coverage.

Run one selection at a time from the repository root. Archive each private log before the wrapper replaces it.

```bash
TEST_PACKAGE=./tests/system ./scripts/timeout-test-wrapper.sh '^TestIT_SystemMountedFixture$' 60
TEST_PACKAGE=./internal/graph ./scripts/timeout-test-wrapper.sh '^TestUT_ReleaseAuth' 60
./scripts/timeout-test-wrapper.sh '^TestIT_FS_ReleaseListing$/^(100|1000)$' 60
./scripts/timeout-test-wrapper.sh '^TestIT_FS_ReleaseListing$/^10000$' 60
./scripts/timeout-test-wrapper.sh '^TestIT_FS_Listing(Mount|Identity)$' 60
./scripts/timeout-test-wrapper.sh '^TestIT_FS_OfficeReplay' 60
```

Run the normal build and the race build separately. Record concurrent compilation, CPU load and results for each. Repeat each listing selection with TestIT_FS_OnDemandListing to compare a full foreground traversal. Run large sizes separately. A wrapper timeout is an observation to retain. The listing tests assert under 20% growth in post-GC Go heap both immediately after traversal and after 100 cached reads, with p99 under 50 ms. The mount check needs Linux FUSE. It checks names, requests every file size, repeats attribute reads and checks the first file identity after opening it. For desktop review record peak and retained process memory, swap, logging level, ID lengths, directory sizes, attribute requests and cache activity. Include a details view that requests attributes for all files.

### Nemo desktop rehearsal

Use an isolated Ubuntu 24.04 container with FUSE, a private D-Bus session, Nemo, nemo-python, python3-dbus, python3-gi, Xvfb and xauth. Inside the test runner environment set ONEMOUNT_NEMO_PROBE to the absolute path of [the driver](../../scripts/nemo-status-probe.sh). Disable networking. Run `./scripts/timeout-test-wrapper.sh "^TestIT_FS_Nemo(Real|TwoMounts)$" 60`. The driver uses a temporary home and a copy of the extension to observe the real emblem call. Require a pass and confirm the D-Bus lookup uses the path inside the mount. A skipped probe supplies no desktop evidence.

Keep Nemo running through loss and return of the status service. Require the error emblem during the gap and the conflict warning after rediscovery. For two synthetic accounts compare sequential and concurrent D-Bus requests separately from batches of 32 explicit in-process statuses. Record the normal-build p50 and p95 independently from race checks. See [measurements and limitations](../updates/2026-12-23-desktop-and-package-checks.md). Repeat with two approved disposable identities only under D001.

### Offline Debian package rehearsal

Use two clean checkouts at the same revision and the same builder image. Run `bash scripts/build-deb-package.sh` in each and compare the upstream archive, Debian archive, source descriptor and amd64 package byte for byte. Capture the precise revision and image digest.

In the network-isolated test runner set ONEMOUNT_DEB_SEED to a new directory on a disposable bind mount. Run `./scripts/timeout-test-wrapper.sh "^TestIT_FS_DebSeed$" 60`. Use only that synthetic database. Set ONEMOUNT_DEB_CHECK_IMAGE to a local Ubuntu image with a builder user, package dependencies, FUSE 3 and systemd. Run `scripts/verify-deb-user-service.sh path/to/package.deb path/to/onemount.db` with a trusted local build. The Docker host must support private cgroup v2 namespaces, SYS_ADMIN and /dev/fuse. The probe creates a private user manager, starts the installed template and requires readable metadata, unmount and purge. Record system-bus warnings separately. Verify automatic user-unit cleanup on a full systemd host before release.

The mounted fixture verifies that the cache and mount are distinct. Editor replay and the isolated OnlyOffice desktop checks use a simulated service. None establishes remote durability. Review heap deltas explicitly even when latency and correctness assertions pass.

## Controlled browsing and save checks

Use the [calibration checkout](resource-pressure-qualification.md#host-calibration) and run these profiles separately with the normal build. Each measures a control and two contended passes with a pending edit outside the browsed tree. Inspect the peak and post-drain readings separately. The [case ledger](../updates/2026-12-23-browsing-and-save-checks.md) maps race selections to the observed desktop, integration and property outcomes.

~~~bash
TEST_PACKAGE=./internal/fs ONEMOUNT_PRESSURE_CASE=host-noswap ./scripts/timeout-test-wrapper.sh '^TestIT_FS_ListingPressure$' 60
TEST_PACKAGE=./internal/fs ONEMOUNT_PRESSURE_CASE=host-swap ./scripts/timeout-test-wrapper.sh '^TestIT_FS_ListingPressure$' 60
~~~

## Live isolation

Obtain authorization for the account classes, synthetic workspace, competing client, operations and duration first. Select one permitted probe by anchored name. The wrapper includes `-f docker/compose/docker-compose.auth.yml` and requires an explicit disposable `ONEMOUNT_TEST_ACCOUNT` for live system tests. Check whether a probe skipped. Never count a skip as a pass.

| Opt-in set to 1 | Effect |
|---|---|
| ONEMOUNT_INTERACTIVE_AUTH | Opens a sign-in window on the configured display and checks the resulting test identity |
| ONEMOUNT_LIVE_AUTH | Permits the service connectivity check with a dedicated login |
| ONEMOUNT_LIVE_AUTH and ONEMOUNT_ALLOW_ROTATION | Also permits forced renewal and persistence on a writable test login |
| ONEMOUNT_LIVE_MOUNT | Permits real mounted probes including synthetic remote creation, modification and deletion |

The [reference setup](TEST_SETUP.md) binds one read-only file. After atomic replacement a running container retains the previous file. A fresh probe container sees the new one. Use the reference only for short checks with a valid login. For persistent renewal use a separate private writable directory containing only the authorized disposable login, mounted at a distinct directory path, and point the override's ONEMOUNT_AUTH_PATH inside it. Use one writer. Never expose the whole user cache or put credentials in the checkout or artifacts. Keep the candidate mount alive between bounded probes. Recreating it for each probe would hide long-running failures.

## Release evidence

For each candidate record the exact revision, builder image digest, package checksums, installation result and CI run. Compare two clean builds of the same revision. A matching CLI digest alone does not establish package reproducibility. Retain sanitized diagnostics and reviewer dispositions for each unresolved gate. The release reviewer decides whether to proceed after the live window.
