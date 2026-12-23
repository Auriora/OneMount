# Account storage and migration

This guide describes account lookup, migration and the verification grace period.

## Token storage architecture

The configured cache root defaults to the OneMount directory under the user's XDG cache location, normally `~/.cache/onemount`. The [CLI](../../../cmd/onemount/main.go) accepts `--cache-dir`. Paths below are relative to that root.

| Lookup order | Location | When considered |
|---|---|---|
| 1 | `accounts/<account-hash>/auth_tokens.json` | Account email is known |
| 2 | `<instance>/auth_tokens.json` | A mount instance is available |
| 3 | `auth_tokens.json` | Legacy fallback |

Use [GetAuthTokensPathByAccount](../../../internal/graph/oauth2_account_storage.go) to construct the first path. The directory uses the first 16 hexadecimal characters of SHA-256 over the trimmed, lowercase email. This identifies a directory. [SaveAuthTokens](../../../internal/graph/oauth2.go) writes JSON containing credentials. New directories request 0700 and new files request 0600. Protect existing files and backups accordingly.

## Automatic migration

1. [AuthenticateWithAccountStorage](../../../internal/graph/oauth2.go) resolves the account from the mount registry. A missing registry permits fallback. An unreadable or malformed registry stops sign-in so that no fallback can silently replace an existing binding.
2. [FindAuthTokens](../../../internal/graph/oauth2_account_storage.go) checks the paths above. With a known identity it tries to migrate an older file. A failed migration can leave the old path in use.
3. If the registry lacks an account, resolve the fallback identity and check its canonical path before renewal. A fresh login stays in memory until the account is verified. Replacement uses a private temporary file in the destination directory and an atomic rename.
4. [CleanupOldTokens](../../../internal/graph/oauth2_account_storage.go) requires matching account identities, an unexpired replacement access token and a refresh token. The first successful local check with a matching fallback creates `auth_tokens.json.verified` in the account directory. Cleanup waits at least 90 days from that marker and retains fallbacks modified afterwards. Refreshes do not reset the clock. A new migration resets it. Local checks cannot establish whether Microsoft has revoked a token.

## Troubleshooting

Check the effective cache root, expected account and mount registration before reauthenticating. Keep the cache intact if any edits are unconfirmed. See [recovery guidance](../user/troubleshooting-guide.md#emergency-recovery). Do not copy credential contents into logs, tickets or examples.

## Docker test environment

Use [test setup](../../4-testing/TEST_SETUP.md) with a dedicated test account. The [helper](../../../scripts/setup-auth-reference.sh) checks account-based and legacy locations against `ONEMOUNT_TEST_ACCOUNT`. Supply a file path when multiple files match. The generated Compose override binds only that file read-only.

## References

- [Authentication architecture](../../2-architecture/authentication.md)
- [User authentication guide](../user/authentication-security-guide.md)
- [Account migration review](../../issues/account-storage-incomplete-migration.md)
