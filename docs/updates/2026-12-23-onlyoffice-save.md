# OnlyOffice document saves on OneMount

**Date** 2026-12-23

## Summary

[Spec 000 T006](../specs/000-save-integrity/tasks.md) uses real OnlyOffice Desktop Editors 10.0.0 on Linux. An isolated Docker service ran the installed Flatpak application files on Xvfb with no external network. The input files were the editor's blank English DOCX and XLSX templates. No personal documents were used.

## Verification

The [GUI driver](../../scripts/onlyoffice-save-probe.sh) typed a unique marker into a document paragraph or cell A1, saved with Ctrl+S, closed the tab, reopened the file and copied the text from the editor. The [mounted tests](../../internal/fs/onlyoffice_test.go) then inspected the OOXML parts through FUSE, copied each file outside the mount and compared the full bytes. The simulated Graph service returned identical bytes through a separate client after reconnect.

| Check | DOCX | XLSX |
|---|---|---|
| Unique marker absent in original and present on editor reopen | Passed | Passed |
| Mounted document and external copy match | Passed | Passed |
| Independent fixture download matches | Passed | Passed |
| Live OneDrive download matches the external copy byte for byte | 25,638 bytes | 8,528 bytes |
| Injected ENOSPC is visible in the editor | Warning dialog | Warning dialog |
| Working file and prior committed snapshot match original on ENOSPC | Passed | Passed |
| Direct-write replay and separate temporary-file replacement | Passed | Passed |

## Observed save sequence

Both formats followed the same sequence. Repeated read-only opens and metadata probes are omitted. No account data, document text, identifiers or raw FUSE payloads are included.

1. Open the document for writing and create a sibling lock file. Write and flush the lock file.
2. On Save, reopen for reading, then write the ZIP data at offset zero through the original writable descriptor.
3. Set the document size to the new length, then open and flush read handles.
4. On close, unlink the lock, flush the writable descriptor and release it.

Neither trace showed a document rename or explicit fsync. Temporary replacement is a separate regression case. The first run exposed a directory refresh that assigned a second inode to the open document. Refresh now preserves that inode. Explicit unlink of a new local file cancels its pending creation before deleting the cache. Pending replacements, conflicts, active uploads and existing remote files remain protected.

On an injected full disk, the editor still requested the intended file size after its write failed. The old path could zero-extend the original. The resize now returns the stored error. Both [warning dialogs](assets/2026-12-23-onlyoffice-save-warning.png) said “This file cannot be saved or created.” The edit remained visible and marked unsaved. These tests verified recovery of the previous version. They did not recover an edit rejected by the filesystem.

## Additional findings

The race detector caught a directory lookup logging the full child map while a background refresh updated an inode. Directory exit logging now records only the child count. The editor, full-disk and replacement replay tests then passed with race detection. The broader race-enabled selection passed 53 unit tests. The integration selection passed 43 tests and skipped the existing incomplete large-file serialization case.

The original test login could not refresh. The normal sign-in flow also failed after Microsoft accepted login. A temporary diagnostic build accepted a complete redirect without the fixed buffer, parsed its query and encoded the exchange as form data. Authentication then succeeded. These changes were tested together, so the exact cause remains unconfirmed. Follow up under B009. No production authentication code changed.

## Reproduction

Use an isolated Docker checkout with the [repository test protocol](../../AGENTS.md). Provide a private FUSE device, a writable temporary home, 1 GiB shared memory, Xvfb, Metacity, xdotool, xclip, xwd, Liberation fonts and the editor's runtime libraries. Mount the editor installation read-only. Keep desktop sockets, user profiles and authentication files out of the GUI service. Set these variables inside the test service.

| Variable | Value |
|---|---|
| `ONEMOUNT_EDITOR_DIR` | Absolute directory containing DesktopEditors and converter/empty/en-US |
| `ONEMOUNT_ONLYOFFICE` | Absolute path to scripts/onlyoffice-save-probe.sh |
| `ONEMOUNT_OFFICE_OUTPUT` | Private empty directory shared between the runs |

Run the selectors separately. The second saves two screenshots for manual inspection. The third replays the documents produced by the first.

```bash
./scripts/timeout-test-wrapper.sh "^TestIT_FS_OnlyOffice$" 60
./scripts/timeout-test-wrapper.sh "^TestIT_FS_OnlyOfficeFullDisk$" 60
./scripts/timeout-test-wrapper.sh "^TestIT_FS_OfficeReplay$" 60
```

## Cloud verification

The live run confirmed the disposable identity using Graph. It used the two exact copies from the desktop test as inputs to the production upload session and downloaded each item by ID. Both downloads contained the unique edits and matched the full input bytes. The GUI mount used a fixture service. The live phase created new items separately. This establishes readback of the edited documents. It leaves live replacement, competing updates and other account types open under D001.

Use a separate network-enabled service with the [read-only account override](../4-testing/TEST_SETUP.md) and only the two generated probe documents in its read-only fixture directory. Set `ONEMOUNT_OFFICE_OUTPUT` to that directory, `ONEMOUNT_TEST_ACCOUNT` to the confirmed disposable identity and `ONEMOUNT_OFFICE_LIVE=1` only for this run. The test verifies the local and Graph identities, creates two uniquely named items and reads them by remote ID. It leaves them in the test account.

```bash
./scripts/timeout-test-wrapper.sh "^TestIT_FS_OfficeCloud$" 60
```
