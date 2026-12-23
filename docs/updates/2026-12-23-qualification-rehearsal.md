# Qualification runner and offline rehearsal

**Date** 2026-12-23

## Summary

Implemented [Spec 002 T005.6 and T005.7](../specs/002-resource-pressure/tasks.md) with a separate observer and scheduler, a private evidence ledger, explicit operator stop and export, and [reproduction instructions](../4-testing/qualification-runner.md). No live account or external notification destination was used.

## Verification

Docker ran the following cases with networking disabled. The mounted Go selections used the race detector and 60-second wrapper. The negative cases passed by rejecting the run.

| Case | Expected | Observed |
|---|---|---|
| Compressed schedule | 56 paired slots, 24 fault slots, 7 drains and 2 final reads | All 145 operations accounted for. The 112 saves use deterministic bytes. Fault receipts simulate scheduling. |
| Two mounted processes | Preserve the continuity mount across a fault daemon restart | 112 FUSE writes completed. Fault PID changed and continuity identity and bytes survived. Linux reused a mount ID on the first attempt, so the final check reads a daemon-specific marker. |
| Remove continuity mount | Stop before any backing-directory write | Real unmount triggered mount-lost. Neither underlying document path existed. |
| OnlyOffice DOCX and XLSX | Match the journal, reopen, copy and independent service download | Both passed, one real editor save per format against simulated Graph. |
| Local and remote agree on old bytes | Reject the missing intended generation | stale-generation |
| Cloud differs from the acknowledged bytes | Reject at the publication deadline | cloud-mismatch |
| Delay heartbeat or block operation | Reject the gap or deadline | heartbeat-gap and scheduler-timeout |
| Kill scheduler, skip work or omit acknowledgement | Reject incomplete coverage | scheduler-exit, missing-or-duplicate and missing-ack |
| Wrong identity or ordinary directory | Refuse before editor invocation | wrong-account and mount-lost |
| Operator stop and evidence export | Alert, preserve evidence and reject damaged ledger | operator-stop, local notification receipt, successful clean export and rejection after removing acknowledgements |

Eleven Python checks passed, as did Go vet for internal/fs and shell syntax validation. The updated Docker inventory reports 862 Go tests in 199 files, including 320 integration signatures. These are inventory counts only.

## Remaining work

Agree D001 limits and complete R004 review. Before live use, provision and verify the site identity, capture, independent reader, fault, drain and alert bindings. The real editor checks were bounded single saves. No seven-day observation, live publication, full fault matrix or release sign-off occurred. Production writing remains on hold.
