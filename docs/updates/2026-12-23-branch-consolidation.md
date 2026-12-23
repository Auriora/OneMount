# Branch consolidation and account safeguards

**Date** 2026-12-23

## Summary

The approved [branch plan](2026-12-23-documentation-reconciliation.md#branch-snapshot) preserves the cleanup and authentication commits by fast-forwarding main in that order. The obsolete debugging branch was already merged. The retired Nemo branch matched the tree of 43bc5f3. The [archive](../archive/deleted-documents.md) remains recoverable through the cleanup history.

- B018 — Cleanup checks both account identities, replacement credential fields and expiry. A private marker starts the 90-day window after local verification. Old, mismatched and recently modified fallbacks are protected as described in the [migration guide](../guides/developer/authentication-token-paths-v2.md).
- B023 — [Docker setup](../4-testing/TEST_SETUP.md) requires the disposable account email. The generated override is now local and binds one file read-only. Regenerate it before authenticated testing. The timeout wrapper also supports Graph fixtures, propagates failures and restricts cleanup to its container.
- A newly enabled URI test expected the GTK helper to drop explicit ports. Preserved the exact authority comparison used by the TLS callback and corrected the assertion. The helper now returns a terminated substring and the callback releases it.

## Verification

Docker checks used separate exports of the cleanup and authentication revisions and the local OneMount builder. The wrapper ran with an isolated Compose test service, a fixture-only authentication override and networking disabled. No personal credentials, live OneDrive operations or desktop editor sessions were used.

- Validated changed shell scripts, compiled the changed Python helpers, checked WebKit 4.1 build selection and built the headless CLI.
- Passed three Python discovery tests and validated the generated override with Docker Compose. Passed the targeted Graph unit suite and all six account migration integration tests.
- Of 33 selected filesystem integration tests, 32 passed. The existing large-file serialization placeholder explicitly skips. The passing tests include the mock LibreOffice save pattern. This provides no evidence of crash durability.

## Rules applied

Used the repository Git, documentation and Docker testing conventions. Integration tests used the timeout wrapper with 60 seconds and the authentication override. Followed the existing update format because the referenced template is absent.
