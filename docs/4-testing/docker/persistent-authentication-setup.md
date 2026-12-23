# Persistent authentication for tests

Keep the credential in its protected source location. Refresh it outside the container and verify the reference again if its path changes. Never duplicate tokens into the test artifact directory.

See [authentication setup and validation](../TEST_SETUP.md#authentication-reference-system), [lookup and migration](../../guides/developer/authentication-token-paths-v2.md) and [test execution](../README.md#test-execution). The former setup-test-auth script and copied-token workflow are obsolete.
