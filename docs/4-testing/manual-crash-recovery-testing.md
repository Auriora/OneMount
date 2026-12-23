# Manual crash recovery testing guide

Maintained by OneMount maintainers. Reviewed 2026-12-23 for the version 1 save journal. Use this procedure with the [offline behavior guide](../3-implementation/offline-functionality.md) and [save architecture](../2-architecture/software-design-specification.md#document-save-journal). Recheck it whenever cache layout, acknowledgement or replay changes.

## Protect the original

1. If the editor still has the edit, save a copy outside the mount under a new name. Reopen that copy and verify the edit before closing the editor. A failed write may never have reached OneMount.
2. Record the build and last observed status. Stop editing and stop only the affected mount using its normal unmount procedure. Prevent automatic restart. If a process still owns the cache or the mount is busy, stop the exercise. Preserve the running state for diagnosis.
3. Identify the **instance cache directory** from the affected mount's configuration. It contains `onemount.db` (bbolt), `content/` and, after journalled saves, `saved-revisions/`. Preserve the entire stopped directory together. Include any older upload state. A database by itself cannot restore the document bytes.
4. Keep an untouched private backup on storage with enough free space. Make a separate working copy for each attempt. Preserve file modes and check that copies are independent of the source. Never clear a cache, remove a lock, edit a database or run a corruption test on the original.
5. Treat all copies as confidential. They may include documents, account references, authentication material and upload URLs. Limit access to the owner. Exclude raw logs, database dumps, account names, paths, credentials and document contents from shared test reports.

For memory, swap, capacity and worker faults use the [pressure matrix and live qualification procedure](resource-pressure-qualification.md). Keep production writes on hold pending B017 and R004.

## Isolated recovery exercise

Use Docker with the [testing protocol](../../AGENTS.md). Use a temporary cache, mock Graph and no external network. The test service needs FUSE for mounted cases. The editor replay additionally needs [generated fixtures](../updates/2026-12-23-onlyoffice-save.md#reproduction). Run from the checkout root.

```bash
./scripts/timeout-test-wrapper.sh "^TestIT_FS_SaveRecoveryExercise$" 60
./scripts/timeout-test-wrapper.sh "^TestIT_FS_Save(CrashMatrix|RenameCrash|Generations|Protection|ConditionalConflict)$" 60
```

[SaveRecoveryExercise](../../internal/fs/save_recovery_test.go) performs the following checks on synthetic data. A failed assertion, timeout or skipped case cannot qualify a build.

| Step | Required observation |
|---|---|
| Exit an offline writer immediately after the second successful sync | The child exits at the requested boundary. Preserve that stopped cache as the source. |
| Open an independent copy with the matching account | Resolve the journal head, export its bytes outside the cache and compare with the second edit. Check owner-only database, snapshot and journal directory modes. |
| Damage only the referenced snapshot in a second copy | Recovery fails and leaves the deliberately divergent working file intact. |
| Supply a different account to another copy | Recovery rejects the record and preserves the working file. |
| Discard failed copies and start from another intact copy with its working file removed | Lookup returns the saved name and replay reconstructs the acknowledged bytes from the same head. The original database and snapshot remain byte-identical. |

For a real incident, keep the mount disconnected during inspection. Use a compatible build and the same account on a working copy only. Offline startup also needs cached root metadata, children and a delta link. If startup fails, keep every copy and escalate. A missing or unreadable snapshot is a stop condition. Never infer the latest edit from a filename or timestamp. An abandoned staging file or divergent revision may warrant manual recovery but cannot authorize automatic replay.

## Inspect a stopped cache

Follow [Protect the original](#protect-the-original) first. Use a private working copy of the complete stopped instance. The command needs the database owner, an owner-only database and the exact account. Inspection and export open it read-only. Changes require an exclusive lock. Keep the listing private because it contains filenames. Substitute the instance directory, account and generation from your own listing. Export into an existing private directory outside the cache.

```bash
onemount recover "$CACHE" "$ACCOUNT" list
onemount recover "$CACHE" "$ACCOUNT" export "$GEN" "$PRIVATE/local.docx"
onemount recover "$CACHE" "$ACCOUNT" export-remote "$GEN" "$PRIVATE/remote.docx"
```

The first column is the generation. The remaining fields identify state, document name, failure class and any timestamped conflict copy. Exports verify the snapshot and refuse existing destinations. A confirmed receipt can coexist with a newer pending generation. An interrupted entry needs a compatible restart for reconciliation. A legacy count means account or generation ownership could not be established. Preserve all copies and escalate for manual inspection. Never submit unbound data automatically.

After verifying exports, choose **one** applicable action. Mutating a working copy changes only that copy. Resume with that same cache and account after inspection and keep other copies stopped. Do not mount two copies against the same account.

| Action after `onemount recover "$CACHE" "$ACCOUNT"` | When to use it |
|---|---|
| `retry "$GEN"` | After fixing the failure or restoring authentication. Respect the server delay. A failed conflict download may be retried without lifting the conflict. |
| `local "$GEN"` or `remote "$GEN"` | Select a verified version after comparing both exports. |
| `merge "$GEN" "$PRIVATE/merged.docx"` | Supply a manually merged regular file. First reopen and verify its contents. |
| `restore "$GEN"` | Select a history generation. A pending edit or replacement blocks restore. |

Selection, merge and restore create new local generations. Reconnect and verify remotely. A competing update can cause a new conflict. If the copy is unavailable, the operation fails or the local working data differs unexpectedly, preserve all versions and investigate.

For a synthetic rehearsal in the [Docker fixture](../updates/2026-12-23-recovery-status.md#verification), run the following command. The desktop case starts a private session bus and needs `dbus-daemon`.

```bash
./scripts/timeout-test-wrapper.sh "^TestIT_FS_Recovery" 60
```

## Rollback and reconciliation

- **Recover documents first.** Export each pending document under a new name outside the mount. Compare its contents with the expected edit. Download the remote version independently into another location, if available. Retain both versions on disagreement. Leave conflicted items pending until the owner chooses a resolution.
- **Roll back a failed recovery attempt** by stopping the isolated instance and returning to a fresh copy of the preserved cache. Never mix a database from one attempt with content from another.
- **Roll back a binary** only after accounting for every pending, failed or conflicted save. An older build may ignore the journal. Keep the candidate cache intact and use a separate, compatible cache for the older build. If the edits cannot be exported and verified, keep writing disabled. The automated exercise covers cache restoration with the same build. It does not qualify a binary downgrade.
- **Reconnect deliberately.** Use a disposable account for release tests and the [read-only authentication override](TEST_SETUP.md). Verify remote bytes independently after reconnect. A disappearing queue entry or a green icon alone is insufficient. Preserve the source until the owner confirms the result.

## Remaining qualification

| Scenario | What to verify | Route |
|---|---|---|
| Graceful stop, forced unmount, repeat crash, reboot, interrupted delta sync or shutdown timeout | Stop only the disposable instance. Check pending records, restored names, metadata and byte comparisons after each restart. Record the actual timeout and transfer restart point. | B007–B011 |
| Unreadable database, legacy uploads, incompatible build or failed migration | Restore from the intact backup and prove independent export. Stop on any unaccounted revision. | B008, B018 |
| Low disk, swap pressure, worker stalls or hardware power loss | Use a disposable machine. Distinguish application, mount and host failure. Measure space, latency and unresolved saves. | B013–B017 |
| Conditional remote replacement and concurrent clients | Verify the observed destination revision, both versions on conflict, ambiguous responses and final cloud bytes for each supported account type. | B017, spec 000 D001 |

Use the [backlog](../backlog/README.md) for ownership and the [roadmap](../roadmap/README.md) for release gates. Record the build, scenario, fault boundary, acknowledgement, restart result, independent byte comparisons, rollback outcome and any unverified conditions. See the [review record](../updates/2026-12-23-save-review.md) for the latest exercise.
