# Authentication and Account Management Architecture

**Last Updated**: 2026-02-13  
**Status**: Active  
**Related Specs**: `.kiro/specs/authentication-and-accounts/`

## Overview

OneMount implements secure authentication with Microsoft accounts using OAuth2, supporting multiple accounts simultaneously with account-based token storage. This document describes the authentication architecture, security measures, and multi-account support.

## Table of Contents

1. [Authentication Flow](#authentication-flow)
2. [Account-Based Token Storage](#account-based-token-storage)
3. [Token Security](#token-security)
4. [Multi-Account Support](#multi-account-support)
5. [Mount-Account Registry](#mount-account-registry)
6. [Migration Strategy](#migration-strategy)
7. [Security Properties](#security-properties)

## Authentication Flow

### OAuth2 Implementation

OneMount uses OAuth2 for authentication with Microsoft Graph API. The implementation supports two modes:

1. **Interactive Mode (GTK)**: Opens a browser window for authentication
2. **Headless Mode**: Uses device code flow for systems without a GUI

### Authentication Sequence

```
User → OneMount → Microsoft OAuth2 → Access Token + Refresh Token → Secure Storage
```

For detailed sequence diagrams, see [auth-sequence-diagram.puml](resources/auth-sequence-diagram.puml).

### Code Structure

- `internal/graph/oauth2.go` - Core OAuth2 implementation
- `internal/graph/oauth2_gtk.go` - GTK-based interactive authentication
- `internal/graph/oauth2_headless.go` - Headless device code flow
- `internal/graph/authenticator.go` - Authenticator interface and implementations

### Authentication Process

1. Resolve the registered account. When a fallback identifies an unregistered account, prefer its current account file before renewal.
2. Load an existing login and use its recorded expiry. A mount may retain cached access after renewal fails. A background request that needs a fresh login returns an authentication error.
3. For a missing login or explicit `--auth-only`, complete sign-in and check the service identity before replacing the account file. A cancelled replacement keeps the previous login.

### Token Refresh

Concurrent refreshes on the same Auth object share an exchange. Save the new login through a private 0600 file and atomic rename. Failure to renew may require explicit sign-in. See [renewal in Docker](../4-testing/release-readiness.md#live-isolation).

## Account-Based Token Storage

### Architecture

Tokens are stored using account identity (email hash) rather than mount point location:

```
{cacheDir}/accounts/{account-hash}/auth_tokens.json
```

The cache root normally resolves to `~/.cache/onemount`. [The path helper](../../internal/graph/oauth2_account_storage.go) takes the first 16 hexadecimal characters of the SHA-256 digest of the trimmed, lowercased email address.

### Benefits

Each account has a preferred token path independent of the mount location. Old credentials may coexist during migration. Docker test discovery has [separate limitations](../guides/developer/authentication-token-paths-v2.md#docker-test-environment).

### Implementation

The [CLI authentication entry point](../../internal/graph/oauth2.go) resolves the account from the mount registry before searching for credentials.

### Token Lookup with Fallback

The system searches multiple locations in priority order:

1. **Account-based location** (new): `{cacheDir}/accounts/{account-hash}/auth_tokens.json`
2. **Instance-based location** (old): `{cacheDir}/{instance}/auth_tokens.json`
3. **Legacy location** (oldest): `{cacheDir}/auth_tokens.json`

If the account email is known, the lookup attempts migration from a fallback location. A failure can leave the old file in use.

## Token Security

### Storage protection

[SaveAuthTokens](../../internal/graph/oauth2.go) serializes the Auth structure as JSON, including the access and refresh tokens. Application-level encryption is pending under [B024](../backlog/README.md). File permissions restrict access. Separate host storage protection may also apply.

### File Permissions

- Token files created with `0600` permissions (owner read/write only)
- Prevents unauthorized access by other users
- Verified by property-based test `TestProperty1_OAuth2TokenStorageSecurity`

### Storage Location

- Tokens stored in XDG cache directory with restricted access
- Default: `~/.cache/onemount/accounts/{account-hash}/`
- Can be overridden with `--cache-dir` flag

### Transport Security

- All Microsoft Graph API communications use HTTPS/TLS 1.2 or higher
- Certificate validation enforced
- TLS errors properly handled and logged
- Verified by integration tests `TestUT_GR_ERR_07_*`

### Logging Security

- Authentication tokens never logged
- Sensitive data redacted in error messages
- Verified by property-based test `TestProperty47_SensitiveDataLoggingPrevention`

### Rate Limiting

- Authentication failures trigger rate limiting
- Prevents brute force attacks
- Exponential backoff on repeated failures

## Multi-Account Support

### Architecture

OneMount supports mounting multiple OneDrive accounts simultaneously:

- Personal OneDrive accounts
- OneDrive for Business accounts

### Account Isolation

Each mounted account has:

1. **Separate authentication tokens**: Stored in account-specific directory
2. **Separate cache directory**: Metadata and content cache isolated per account
3. **Separate delta sync loop**: Independent change tracking per account
4. **Separate FUSE filesystem**: Each mount point has its own filesystem instance

### Drive selection

The mount command uses the signed-in account’s default drive. It does not expose a flag for selecting a shared drive by ID.

### Concurrent Mounts

Multiple accounts can be mounted simultaneously at different mount points:

```bash
# Personal account
onemount ~/OneDrive-Personal

# Work account
onemount ~/OneDrive-Work
```

Each mount maintains independent state and authentication.

## Mount-Account Registry

### Purpose

The mount registry maps mount points to account identities, enabling:

- Persistent mount-account associations
- Automatic token lookup by account
- Multi-account management
- Launcher integration

### Registry Location

```
~/.config/onemount/mounts.json
```

### Registry Format

```json
{
  "mounts": {
    "/home/user/OneDrive-Personal": {
      "account": "user@example.com",
      "label": "Personal OneDrive",
      "created": "2026-02-13T10:00:00Z",
      "last_mounted": "2026-02-13T10:00:00Z"
    },
    "/home/user/OneDrive-Work": {
      "account": "user@company.com",
      "label": "Work OneDrive",
      "created": "2026-02-13T10:05:00Z",
      "last_mounted": "2026-02-13T10:05:00Z"
    }
  }
}
```

### Registry Operations

1. **Register mount**: Add mount point and account mapping
2. **Lookup account**: Find account for a mount point
3. **Update last mounted**: Track mount usage
4. **Remove mount**: Clean up unmounted entries
5. **List mounts**: Display all registered mounts

### Launcher Integration

The launcher uses the registry to:

- Display account names for each mount point
- Check authentication status before mounting
- Provide user-friendly mount management
- Show optional labels for better identification

## Migration Strategy

### Automatic Migration

[Account lookup](../../internal/graph/oauth2_account_storage.go) checks a known account, then the instance path and the legacy cache root. Migration copies credentials to account storage when the identity is available. If copying fails, lookup can return the older path. [Authentication](../../internal/graph/oauth2.go) can also discover the account after loading the old file.

### Backward Compatibility

The current follow-up branch attempts cleanup of eligible legacy files after successful loading. See the [developer guide](../guides/developer/authentication-token-paths-v2.md) for conditions and test configuration. Never rely on old token files as a recovery mechanism.

## Security Properties

### Property-Based Testing

The authentication system is validated using property-based tests:

**Property 43 — Encryption at rest remains a target.** The [capability test](../../internal/graph/security_property_test.go#L81) does not establish that the production writer encrypts stored tokens.

**Property 44: Token File Permissions**  
*For any* token storage file creation, the system sets file permissions to 0600 (owner read/write only).  
**Validates**: Requirements 2.2

**Property 45: Secure Token Storage Location**  
*For any* authentication token storage, the system stores tokens in the configured cache directory with restricted access.
**Validates**: Requirements 2.3

**Property 46: HTTPS/TLS Communication**  
*For any* Microsoft Graph API communication, the system uses HTTPS/TLS 1.2 or higher for all connections.  
**Validates**: Requirements 2.4

**Property 47: Sensitive Data Logging Prevention**  
*For any* logging operation, the system never logs authentication tokens, passwords, or sensitive user data.  
**Validates**: Requirements 2.6

**Property 48: Cache File Security**  
*For any* cached file content storage, the system sets appropriate file permissions to prevent unauthorized access.  
**Validates**: Requirements 2.8

### Security Testing

See [Security Testing Guide](../4-testing/guides/frameworks/security-testing-guide.md) for comprehensive security testing approach.

## References

### Design Documents

- [Mount-Account Registry Design](../designs/mount-account-registry.md)
- [Account Storage Migration](../issues/account-storage-incomplete-migration.md)

### Implementation

- `internal/graph/oauth2.go` - Core OAuth2 and token storage
- `internal/graph/authenticator.go` - Authenticator interface
- `cmd/onemount/main.go` - Main application auth flow

### Testing

- `internal/graph/oauth2_test.go` - Unit tests
- `internal/graph/oauth2_integration_test.go` - Integration tests
- `internal/graph/oauth2_property_test.go` - Property-based tests

### Documentation

- [Authentication Token Paths](../guides/developer/authentication-token-paths-v2.md)
- [Security Testing Guide](../4-testing/guides/frameworks/security-testing-guide.md)
- [Test Setup](../4-testing/TEST_SETUP.md)

### Reports

- [Auth Token Storage Architecture Analysis](../reports/2026-01-23-063800-auth-token-storage-architecture-analysis.md)
- [Auth Token Storage Refactoring Plan](../plans/auth-token-storage-refactoring-plan.md)
