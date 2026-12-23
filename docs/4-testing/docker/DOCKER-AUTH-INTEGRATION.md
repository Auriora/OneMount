# Docker authentication integration

The generated Compose override mounts the selected credential file read-only and sets ONEMOUNT_AUTH_PATH. The timeout wrapper includes the override when present. Check it before starting a run that needs authentication.

See [authentication setup and validation](../TEST_SETUP.md#authentication-reference-system), [lookup and migration](../../guides/developer/authentication-token-paths-v2.md) and [test execution](../README.md#test-execution). The former setup-test-auth script and copied-token workflow are obsolete.
