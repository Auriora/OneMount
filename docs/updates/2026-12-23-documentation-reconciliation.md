# Documentation reconciliation and branch review

**Date** 2026-12-23

## Summary

Removed the 19 Git-backed files selected in the [legacy review](../reports/2026-12-23-legacy-document-review.md). The [recovery index](../archive/deleted-documents.md) records each original path, last content commit and surviving reference. The [link inventory](../reports/2026-12-23-legacy-document-links.csv) records 71 replacements and 18 removals from the original 89 findings. Additional repairs cover links outside the original scan.

The [troubleshooting guide](../guides/user/troubleshooting-guide.md) now prioritizes preserving edits outside the mount and checking a separate cloud download. Reconciled authentication, offline behavior, installation, architecture references and Docker testing instructions with the checkout at 5d5756c. The [backlog](../backlog/sources.md#documentation-and-branch-review-follow-up) retains the outstanding implementation and verification work. These edits do not establish production readiness.

## Branch snapshot

Compared committed trees with main at c6d5bf3 and checked published heads. The working tree changes are excluded. No branch decisions have been applied.

| Branch | Difference from main | Suggested disposition |
|---|---|---|
| chore/scripts-cleanup at af8057d | 15 ahead, 64 changed files including scripts, packaging, build tags and test moves | Review build and test changes first. Preserve 7a178a0 for the archive. |
| refactor/auth-token-storage-followup at 5d5756c | 17 ahead, 81 changed files. Two commits beyond cleanup add account lookup, token cleanup and tests. | Review migration and account selection separately before advancing main. |
| docs/debugging-guide-issue34 at 613232c | 265 behind, no unique commits, absent from published heads | Retire locally after confirmation. |
| type/nemo-menu-issue60 at a144ee4 | 265 behind, two unique commits, absent from published heads | Its tree matches 43bc5f3 on main. Retire locally if the individual commit history is no longer needed. |

[Token cleanup](../../internal/graph/oauth2_account_storage.go) checks the replacement path for existence. The 90-day cutoff uses the old file’s modification time. A newly migrated account can therefore lose an old fallback immediately. The [Docker authentication helper](../../scripts/setup-auth-reference.sh) searches one level under the cache and can miss nested account tokens.

## Verification

Compared retired files with their Git blobs before deletion. Checked the index against Git history, local Markdown paths and headings, and whitespace in the diff. External web links and application behavior were outside these checks. No application tests were run.

## Rules applied

Followed the documentation and update indexing conventions using the prior entry format because the referenced template was absent. Only links changed in the agent coding standards and operational best practices guides. Validate those references with the local Markdown scan. Testing instructions retain Docker, the timeout wrapper for integration and system tests, and the authentication override where required.
