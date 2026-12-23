# OneMount Test Environment Setup

See [live isolation](release-readiness.md#live-isolation) for explicit system test opt-ins. The default read-only file reference cannot persist renewal and can retain an old login inside a running container.

## Overview

This document describes the test environment setup for OneMount, including Docker configuration, reference-based authentication, and test data.

## Authentication Reference System

### Reference-based authentication

Use a separate test account and a disposable mount. The [authentication helper](../../scripts/setup-auth-reference.sh) requires Python 3 and the expected account email. It checks [nested account and legacy paths](../guides/developer/authentication-token-paths-v2.md) and rejects missing, ambiguous or expired credentials. Replace the example address with your disposable account.

On an isolated test host with the intended credentials available, generate the local reference:

```bash
export ONEMOUNT_TEST_ACCOUNT="disposable@example.com"
./scripts/setup-auth-reference.sh
```

### Token Validation

Check the generated `docker/compose/docker-compose.auth.yml` privately. Confirm the host source file belongs to the disposable test account, the mount is read-only and the container path matches `ONEMOUNT_AUTH_PATH`. Stop if discovery selected a personal account or cannot locate the test credentials. Never commit credentials or paste the generated file into issue reports.

### Token Refresh

Refresh the dedicated account outside the container, then recheck the selected reference. Regenerate it when the source path changes. Do not copy token JSON into test artifacts.

## Test Data

### Sample Files

The test OneDrive account should contain sample files for testing:

- Small text files (< 1MB) for basic read/write tests
- Medium files (1-10MB) for download/upload tests
- Large files (> 10MB) for chunked upload tests
- Directories with multiple files for directory operations
- Files with special characters in names

### Test Directory Structure

```
OneDrive (Test Account)
├── test-files/
│   ├── small-file.txt (< 1MB)
│   ├── medium-file.dat (1-10MB)
│   └── large-file.bin (> 10MB)
├── test-directories/
│   ├── dir1/
│   │   ├── file1.txt
│   │   └── file2.txt
│   └── dir2/
│       └── nested/
│           └── file3.txt
└── special-chars/
    ├── file with spaces.txt
    ├── file-with-dashes.txt
    └── file_with_underscores.txt
```

## Docker Test Environment

### Images

Two Docker images are used for testing:

1. **onemount-base:latest** (1.49GB)
   - Ubuntu 24.04
   - Go 1.24.2
   - FUSE3 support
   - Build dependencies

2. **onemount-test-runner:latest** (2.21GB)
   - Extends onemount-base
   - Python 3.12 for test scripts
   - Pre-built OneMount binaries
   - Test utilities

### Building Images

```bash
# Build test runner (includes latest authentication system)
./docker/scripts/build-images.sh test-runner
```

### Running Tests

Use the [Docker commands and timeout wrapper](README.md#test-execution). Authenticated runs require `-f docker/compose/docker-compose.auth.yml`. Verify that the wrapper selected the expected test before recording a result.

### Environment Validation

The Docker test environment provides:

- **FUSE device**: `/dev/fuse` is accessible with proper permissions
- **Go environment**: Go 1.24.2 installed and configured
- **Python environment**: Python 3.12.3 with required packages
- **Workspace mounting**: Project source mounted at `/workspace`
- **Authentication reference**: Canonical tokens mounted via reference system
- **Test artifacts**: Output directory at `/tmp/home-tester/.onemount-tests`

Validation commands:

```bash
# Check FUSE device
docker compose -f docker/compose/docker-compose.test.yml run --rm shell \
  bash -c "ls -l /dev/fuse"

# Check authentication reference system
docker compose -f docker/compose/docker-compose.test.yml \
  -f docker/compose/docker-compose.auth.yml run --rm shell \
  bash -c "ls -la \$ONEMOUNT_AUTH_PATH && echo 'Auth: OK'"

# Check Go version
docker compose -f docker/compose/docker-compose.test.yml run --rm shell \
  bash -c "go version"

# Check Python version  
docker compose -f docker/compose/docker-compose.test.yml run --rm shell \
  bash -c "python3 --version"

# Check workspace
docker compose -f docker/compose/docker-compose.test.yml run --rm shell \
  bash -c "ls -la /workspace"
```

## Test Artifacts

Test artifacts are stored in `test-artifacts/` directory:

- `debug/`: Timeout wrapper logs and debugging information
- `logs/`: Test execution logs
- `system-test-data/`: System test data and cache
- `tmp/`: Temporary files created during tests

**Note**: Authentication tokens are no longer stored in `test-artifacts/`. They remain in their canonical location and are referenced via the authentication reference system.

## Troubleshooting

### Authentication Reference Issues

Check [token validation](#token-validation) and confirm that the account is authorized. An existing override does not establish that the credential is valid. If more than one file matches, pass the intended path as the only argument to the helper. Stop after any setup error. An older override may still exist.

### Docker Issues

If Docker tests fail:

1. Verify FUSE device is available: `ls -l /dev/fuse`
2. Check Docker has necessary capabilities: `--device=/dev/fuse --cap-add=SYS_ADMIN`
3. Rebuild images if dependencies changed: `./docker/scripts/build-images.sh test-runner`
4. Verify authentication reference system: `./scripts/setup-auth-reference.sh`

### Hanging Tests

If tests hang indefinitely:

1. **Use timeout wrapper**: `./scripts/timeout-test-wrapper.sh "TestPattern" 60`
2. **Check for FUSE deadlocks**: Look for goroutine dumps in logs
3. **Verify authentication**: Expired tokens can cause hangs during initialization
4. **Interactive debugging**: Use shell service to investigate manually

### Network Issues

If tests fail with network errors:

1. Check internet connectivity
2. Verify OneDrive API is accessible
3. Check firewall rules
4. Try with IPv4-only networking (already configured in docker-compose.test.yml)

## Security Best Practices

1. **Never use production credentials** for testing
2. **Use a dedicated test account** with minimal data
3. **Rotate test credentials** regularly
4. **Don't commit credentials** to version control
5. **Limit test account permissions** to minimum required
6. **Monitor test account activity** for suspicious access
7. **Use environment variables** for CI/CD credentials

## CI/CD Integration

Provision a disposable test account using your CI secret store. Supply the verified local Compose override in the isolated runner. Apply the same [Docker and timeout rules](README.md#test-execution) and exclude credentials, local reference files and sensitive logs from published artifacts.

## Maintenance

### Regular Tasks

1. **Weekly**: Verify test credentials are still valid
2. **Monthly**: Refresh test data in OneDrive
3. **Quarterly**: Rotate test account credentials
4. **As needed**: Update Docker images when dependencies change

### Updating Test Data

To update test files in OneDrive:

1. Authenticate with test account
2. Mount OneDrive: `./build/onemount /mnt/onedrive`
3. Update files in `/mnt/onedrive/test-files/`
4. Unmount: `fusermount3 -uz /mnt/onedrive`

## References

- [Archived system verification design](../../.kiro/specs/archive/system-verification-and-fix/design.md)
- [Archived system verification requirements](../../.kiro/specs/archive/system-verification-and-fix/requirements.md)
- [Docker Compose Configuration](../../docker/compose/docker-compose.test.yml)
- [Test Entrypoint Script](../../docker/scripts/test-entrypoint.sh)
