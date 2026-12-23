# Authentication and Security Best Practices

**Last Updated**: 2026-02-13  
**Audience**: End Users  
**Related**: [Troubleshooting Guide](troubleshooting-guide.md), [Installation Guide](installation-guide.md)

## Overview

This guide provides security best practices for managing authentication tokens and setting up multiple OneDrive accounts with OneMount. Following these guidelines will help keep your OneDrive data secure.

## Table of Contents

1. [Token Management](#token-management)
2. [Multi-Account Setup](#multi-account-setup)
3. [Security Best Practices](#security-best-practices)
4. [Troubleshooting Authentication](#troubleshooting-authentication)

## Token Management

### What Are Authentication Tokens?

Authentication tokens are credentials that OneMount uses to access your OneDrive account. They consist of:

- **Access Token**: Short-lived token (expires after ~1 hour) used for API requests
- **Refresh Token**: Long-lived token (typically 90 days) used to get new access tokens

### Where Are Tokens Stored?

OneMount stores tokens securely in your home directory:

```
~/.cache/onemount/accounts/{account-hash}/auth_tokens.json
```

The `account-hash` is a unique identifier derived from your account email address.

### Token Security Features

OneMount writes credentials as JSON. New token files request owner-only access (0600) and new parent directories request 0700. Existing permissions may differ. The application does not encrypt this file. Protect the cache like other credentials and never include it in support bundles.

### Token Lifecycle

1. **Initial Authentication**: You authenticate once with Microsoft
2. **Automatic Refresh**: OneMount automatically refreshes expired access tokens
3. **Re-authentication**: If refresh fails, you'll be prompted to authenticate again
4. **Token Expiration**: Refresh tokens expire after ~90 days of inactivity

### Managing Tokens

#### View Token Status

```bash
# Check if tokens exist for a mount point
ls -la ~/.cache/onemount/accounts/*/auth_tokens.json

# View token expiration (requires jq)
cat ~/.cache/onemount/accounts/*/auth_tokens.json | jq '.expires_at, .account'
```

#### Authenticate Without Mounting

```bash
# Authenticate and save tokens without mounting
onemount --auth-only ~/OneDrive
```

#### Recover access to one account

Preserve edited documents outside the mount and verify cloud copies first. Confirm the affected mount and its account. Use `onemount --auth-only ~/OneDrive` with that mount point. Existing credentials may be reused. If access remains blocked, consult the [lookup and migration guide](../developer/authentication-token-paths-v2.md) before changing any files.

Do not wipe the cache to refresh a token. The reset operation removes the configured cache directory and may discard unsynchronized edits from multiple mounts.

## Multi-Account Setup

Use a separate empty mount point for each personal or work account. Confirm the account and drive contents before writing. The CLI has no option for selecting an arbitrary shared drive by ID.

### Setting Up Multiple Accounts

#### Step 1: Create Mount Points

```bash
# Create directories for each account
mkdir -p ~/OneDrive-Personal
mkdir -p ~/OneDrive-Work
```

#### Step 2: Authenticate Each Account

Use these commands for initial setup. Authentication-only mode removes legacy and mount-specific token files before signing in. Check existing mounts and credentials before repeating this step.

```bash
# Authenticate personal account
onemount --auth-only ~/OneDrive-Personal

# Authenticate work account
onemount --auth-only ~/OneDrive-Work
```

#### Step 3: Mount Accounts

Run each mount in its own terminal.

```bash
# Mount personal account
onemount ~/OneDrive-Personal

# Mount work account
onemount ~/OneDrive-Work
```

### Account Isolation

Each account has:

- **Separate tokens**: Stored in account-specific directories
- **Separate cache**: Metadata and file content cached independently
- **Separate sync**: Changes tracked independently per account

### Managing Multiple Accounts

#### List Active Mounts

```bash
# View all mounted OneDrive accounts
mount | grep onemount

# Or use the stats command
onemount --stats ~/OneDrive-Personal
onemount --stats ~/OneDrive-Work
```

#### Unmount Accounts

```bash
# Unmount specific account
fusermount -u ~/OneDrive-Personal
```

#### Switch Between Accounts

You can mount and unmount accounts as needed:

```bash
# Unmount personal account
fusermount -u ~/OneDrive-Personal

# Mount work account instead
onemount ~/OneDrive-Work
```

### Using the Launcher

The OneMount launcher provides a GUI for managing multiple accounts:

```bash
# Start the launcher
onemount-launcher
```

Features:
- View all configured mount points
- See which account is associated with each mount
- Mount/unmount accounts with one click
- Add custom labels to identify accounts

## Security Best Practices

### 1. Protect Your Tokens

- **Never share token files** with others
- **Don't commit tokens to git** (they're in `.gitignore` by default)
- **Use secure backups** if backing up your home directory
- **Rotate tokens regularly** by re-authenticating

### 2. Use Strong Microsoft Account Security

- **Enable two-factor authentication** on your Microsoft account
- **Use a strong password** for your Microsoft account
- **Review authorized apps** regularly in Microsoft account settings
- **Revoke access** if you stop using OneMount

### 3. Secure Your System

- **Use full disk encryption** to protect cached data
- **Lock your screen** when away from your computer
- **Keep your system updated** with security patches
- **Use a firewall** to protect network connections

### 4. Monitor Access

- **Check Microsoft account activity** regularly
- **Review OneMount logs** for suspicious activity
- **Monitor file access** in OneDrive web interface
- **Set up alerts** for unusual activity

### 5. Handle Shared Computers

If using OneMount on a shared computer:

- **Unmount before leaving** your session
- **Protect local data** by signing out of the desktop session when finished. Keep the cache private.
- **Use separate user accounts** on the system
- **Consider using headless mode** to avoid browser history

### 6. Network Security

- **Use trusted networks** for authentication
- **Avoid public Wi-Fi** when authenticating
- **Use VPN** on untrusted networks
- **Verify HTTPS** in browser during authentication

## Troubleshooting Authentication

### "Authentication failed" Error

**Symptoms**: OneMount can't authenticate or mount fails

**Causes**:
- Expired or missing tokens
- Network connectivity issues
- Microsoft account issues
- Incorrect permissions on token files

**Solutions**:

1. **Check token files exist**:
   ```bash
   ls -la ~/.cache/onemount/accounts/*/auth_tokens.json
   ```

2. **Verify file permissions**:
   ```bash
   # Should show -rw------- (0600)
   ls -l ~/.cache/onemount/accounts/*/auth_tokens.json
   ```

3. **Check token expiration**:
   ```bash
   cat ~/.cache/onemount/accounts/*/auth_tokens.json | jq '.expires_at'
   # Compare with current time: date +%s
   ```

4. **Re-authenticate**:
   ```bash
   onemount --auth-only ~/OneDrive
   ```

5. **Check network connectivity**:
   ```bash
   ping graph.microsoft.com
   curl -I https://graph.microsoft.com
   ```

### "Token refresh failed" Error

**Symptoms**: OneMount can't refresh expired access token

**Causes**:
- Refresh token expired (>90 days inactive)
- Microsoft account password changed
- App authorization revoked
- Network issues

**Solutions**:

1. **Re-authenticate**:
   ```bash
   onemount --auth-only ~/OneDrive
   ```

2. **Check Microsoft account**:
   - Verify password hasn't changed
   - Check if OneMount is still authorized
   - Visit https://account.microsoft.com/privacy/app-access

3. **Review the account mapping** in the [token lookup guide](../developer/authentication-token-paths-v2.md). Avoid deleting credentials for other accounts.

### "Permission denied" on Token Files

**Symptoms**: Can't read or write token files

**Causes**:
- Incorrect file permissions
- File owned by different user
- Filesystem issues

**Solutions**:

1. **Fix permissions**:
   ```bash
   chmod 600 ~/.cache/onemount/accounts/*/auth_tokens.json
   ```

2. **Fix ownership**:
   ```bash
   chown $USER:$USER ~/.cache/onemount/accounts/*/auth_tokens.json
   ```

3. **Retry authentication** for the affected mount once its owner and permissions are correct.

### Multiple Accounts Not Working

**Symptoms**: Can't mount multiple accounts simultaneously

**Causes**:
- Using same mount point for different accounts
- Token conflicts
- Registry issues

**Solutions**:

1. **Use different mount points**:
   ```bash
   # Wrong - same mount point
   onemount ~/OneDrive  # Personal
   onemount ~/OneDrive  # Work (conflicts!)
   
   # Right - different mount points
   onemount ~/OneDrive-Personal
   onemount ~/OneDrive-Work
   ```

2. **Check mount registry**:
   ```bash
   cat ~/.config/onemount/mounts.json
   ```

3. **Compare the registered accounts with your mount points.** Keep the registry intact while checking account-specific authentication.

### Headless Authentication Issues

**Symptoms**: Can't authenticate on headless system

**Causes**:
- No browser available
- Display not set
- GTK not available

**Solutions**:

1. **Use headless mode**:
   ```bash
   onemount --auth-only --no-browser ~/OneDrive
   ```

2. **Follow device code flow**:
   - OneMount displays a URL and code
   - Open URL in browser on another device
   - Enter the code
   - Copy the redirect URL back to OneMount

3. **Use SSH with X11 forwarding** (if available):
   ```bash
   ssh -X user@server
   onemount --auth-only ~/OneDrive
   ```

### Docker/Container Authentication

**Symptoms**: Authentication fails in Docker containers

**Causes**:
- Token files not mounted into container
- Incorrect paths in container
- Permission issues

**Solutions**:

See [Docker Test Environment](../../4-testing/docker/persistent-authentication-setup.md) for detailed Docker authentication setup.

## Getting Help

If you continue to have authentication issues:

1. **Check logs**:
   ```bash
   journalctl -u onemount@$(systemd-escape ~/OneDrive).service
   ```

2. **Enable debug logging**:
   ```bash
   onemount --debug ~/OneDrive
   ```

3. **Review documentation**:
   - [Troubleshooting Guide](troubleshooting-guide.md)
   - [Installation Guide](installation-guide.md)
   - [Architecture Documentation](../../2-architecture/authentication.md)

4. **Report issues**:
   - GitHub Issues: https://github.com/jstaf/onedriver/issues
   - Include logs (with tokens redacted)
   - Describe steps to reproduce

## References

- [Authentication Architecture](../../2-architecture/authentication.md)
- [Authentication Token Paths](../developer/authentication-token-paths-v2.md)
- [Security Testing Guide](../../4-testing/guides/frameworks/security-testing-guide.md)
- [Troubleshooting Guide](troubleshooting-guide.md)
