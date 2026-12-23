# System tests

Use [Docker test setup](../../docs/4-testing/TEST_SETUP.md) and the [release checklist](../../docs/4-testing/release-readiness.md#live-isolation). Run the network-isolated check with a synthetic fixture from the repository root.

```bash
TEST_PACKAGE=./tests/system ./scripts/timeout-test-wrapper.sh '^TestIT_SystemMountedFixture$' 60
```

The six live cases skip by default. They cover interactive sign-in, renewal, connectivity, a real FUSE mount, file operations and directory operations. An authorized live run needs the auth override and explicit opt-ins. The mounted file test checks publication through Graph. Mount tests create and remove synthetic entries on the disposable drive. An interrupted probe may leave entries behind. Reconcile only the recorded fixture names. These short probes do not exercise a continuous editor session.
