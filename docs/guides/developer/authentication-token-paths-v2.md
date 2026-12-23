# Account storage and migration

This guide describes the authentication flow at `5d5756c`. When backporting to another revision, check its lookup and cleanup code first.

## Token storage architecture

The configured cache root defaults to the OneMount directory under the user's XDG cache location, normally `~/.cache/onemount`. The [CLI](../../../cmd/onemount/main.go) accepts `--cache-dir`. Paths below are relative to that root.

| Lookup order | Location | When considered |
|---|---|---|
| 1 | `accounts/<account-hash>/auth_tokens.json` | Account email is known |
| 2 | `<instance>/auth_tokens.json` | A mount instance is available |
| 3 | `auth_tokens.json` | Legacy fallback |

Use [GetAuthTokensPathByAccount](../../../internal/graph/oauth2_account_storage.go#L49) to construct the first path. The directory uses the first 16 hexadecimal characters of SHA-256 over the trimmed, lowercase email. This identifies a directory. [SaveAuthTokens](../../../internal/graph/oauth2.go#L64) writes JSON containing credentials. New directories request 0700 and new files request 0600. Protect existing files and backups accordingly.

## Automatic migration

1. [AuthenticateWithAccountStorage](../../../internal/graph/oauth2.go#L589) resolves the account from the mount registry when possible.
2. [FindAuthTokens](../../../internal/graph/oauth2_account_storage.go#L112) checks the paths above. With a known identity it tries to migrate an older file. A failed migration can leave the old path in use.
3. When identity becomes available only after loading a token, the caller can retry migration. A fresh login starts with a temporary path and attempts account storage once the account is known.
4. After loading credentials the caller can invoke [CleanupOldTokens](../../../internal/graph/oauth2_account_storage.go#L302). Cleanup checks for the account file and uses the old file's modification time with a 90-day cutoff. Do not rely on a 90-day window starting at migration or use this mechanism to verify account identity.

## Troubleshooting

Check the effective cache root, expected account and mount registration before reauthenticating. Keep the cache intact if any edits are unconfirmed. See [recovery guidance](../user/troubleshooting-guide.md#emergency-recovery). Do not copy credential contents into logs, tickets or examples.

## Docker test environment

Use [test setup](../../4-testing/TEST_SETUP.md) with a dedicated test account. The generated Compose override mounts a directory read-only and sets `ONEMOUNT_AUTH_PATH` inside the container. [The setup script](../../../scripts/setup-auth-reference.sh) searches older locations by modification time and size. Its single-directory glob misses the nested account layout. Check that the selected source belongs to the intended test account before using it. Never assume that the newest file is the correct account.

## References

- [Authentication architecture](../../2-architecture/authentication.md)
- [User authentication guide](../user/authentication-security-guide.md)
- [Account migration review](../../issues/account-storage-incomplete-migration.md)
