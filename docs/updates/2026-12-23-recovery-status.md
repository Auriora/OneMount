# Recovery, status and revision history

**Date** 2026-12-23

## Summary

Spec 001 adds durable retry state, interrupted publication checks and owner-operated recovery for journalled document saves. The [operator guide](../4-testing/manual-crash-recovery-testing.md#inspect-a-stopped-cache) covers listing, export, retry, conflict choices and history restore. Preserve the entire stopped cache before using it. Deployment remains on hold.

## Verification

The baseline at `dd260f5` retained the document after three failed attempts, but a restart showed LocalModified instead of Error. The candidate passed the same regression. The [recovery tests](../../internal/fs/recovery_test.go) and [desktop and account tests](../../internal/fs/recovery_desktop_test.go) use synthetic documents and controlled service responses.

| Task | Evidence and result |
|---|---|
| T001 | Three failed writes for 5 and 10,485,763 bytes survived two restarts. Export matched. Retry resumed the accepted chunk range where applicable and produced one matching fixture download. Expired and misaligned checkpoints were ineligible. Duplicate completion had no effect. |
| T002 | A child exited after the service accepted the bytes but before local completion. Two starts reconciled the remote item with zero additional writes. Legacy and malformed checkpoints survived read-only failure and quarantine. Unknown journal format refused startup without modifying the record. |
| T003 | Missing credentials and 401 paused the affected mount. A second account published a document with the same name. The fixture returned 403, 429 with a 20-second delay, and 503. Early retry was refused and a competing edit survived reconnect. Retry used restored fixture credentials. |
| T004 | The private D-Bus service received one redacted warning. The file status xattr showed Error. With no bus, the remote conflict copy survived restart. Export and local, remote and manual merge selections returned the expected bytes. Wrong-account retry, overwrite and access during an active mount failed. |
| T005 | A 150 ms deadline cancelled a blocked transfer within the 500 ms test bound. An idle interval produced no diagnostic. Pending bytes survived restart. A separate 100 ms mutation deadline cancelled the blocked operation. |
| T006 | Three three-byte publications under a six-byte quota retained two history entries. Restore rejected the evicted generation and an outstanding edit. The chosen bytes returned as a higher generation with history disabled. |
| T007 | Reviewed the [requirements](../1-requirements/srs/3-specific-requirements.md#save-recovery-acceptance), [journal design](../2-architecture/software-design-specification.md#document-save-journal), [offline guide](../3-implementation/offline-functionality.md#recovery-after-an-error) and [recovery procedure](../4-testing/manual-crash-recovery-testing.md). Updated B007–B012 and R002. |

The expanded selection exposed two fixture races and an outdated offline rename assertion. Mock directory updates now share the reader lock, the offline upload fixture waits for prefetch, and the rename test verifies a single durable replay owner. The ambiguous rename case waits for the scheduled retry.

Docker used a private Linux FUSE instance, network isolation, generated Office fixtures, `dbus-daemon`, fixture-only Compose override and `GOFLAGS="-tags=webkit41 -race"`. No live account was accessed. The filesystem selection passed 31 integration and 12 unit tests. The Graph selection passed 20 unit tests. Neither selection skipped a test. WebKit and CGO-disabled command builds succeeded. The headless command displayed recovery usage.

```bash
./scripts/timeout-test-wrapper.sh "^Test(IT_FS_(Recovery|Save|OfficeReplay|FlushReturnsCacheFailure)|UT_(Save|FS_(Flush|MutationQueue|UploadSession|FileStatus))|IT_FS_(Metadata_RenameRecordsOfflineChange|Cache_Get.*WhenOffline|09_02_03_SmallFileUpload_OfflineQueuing|05_03_RepeatedUploads_OfflineMode))" 60
TEST_PACKAGE=./internal/graph ./scripts/timeout-test-wrapper.sh "^TestUT_.*(NetworkErrorPatterns|OfflineStateTransition|Conditional|Rename|Upload|Retry)" 60
```

## Privacy and rollback review

Codex reviewed access boundaries and failure handling. The database and snapshot files can contain account names, document content and resumable upload URLs. Never share them or raw logs. Listing and export take read-only locks. Mutations need an exclusive lock and matching account and generation. The account argument selects data within an owner-controlled cache. It does not authenticate another operating system user. The desktop warning contains no document identifiers. A timestamped conflict copy is accessed through the recovery listing and export command.

Use the [rollback exercise](../4-testing/manual-crash-recovery-testing.md#rollback-and-reconciliation) on a copy. Preserve the source and verify exports independently. An old binary cannot be trusted to understand the new state. Unbound legacy records remain quarantined for manual review. The test exercised same-build restart and export. No incompatible downgrade or real device failure was attempted.

## Release limits

The [backlog](../backlog/README.md#save-qualification) and [roadmap](../roadmap/README.md#dependencies-and-release-decision) retain live qualification, hardware pressure, storage, desktop integrations and the seven-day soak. Real Microsoft sign-in and token refresh remain under B018. Account-specific conditional replacement, reboot, forced unmount and rollback qualification remain under B017. Independent maintainer release review is outstanding.
