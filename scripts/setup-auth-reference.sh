#!/usr/bin/env bash
# Configure read-only Docker access to a single disposable test account.
set -euo pipefail
umask 077
exec python3 - "$@" <<'PY'
import json
import os
from pathlib import Path
import shlex
import sys
import tempfile
import time

account = os.environ.get("ONEMOUNT_TEST_ACCOUNT", "").strip().casefold()
if not account or len(sys.argv) > 2:
    sys.exit("Set ONEMOUNT_TEST_ACCOUNT to the disposable test account and optionally supply its token file path.")

home = Path.home()
cache = Path(os.environ.get("XDG_CACHE_HOME") or home / ".cache")
root = cache / "onemount"
if len(sys.argv) == 2:
    candidates = [Path(sys.argv[1]).expanduser()]
else:
    candidates = [
        *root.glob("accounts/*/auth_tokens.json"),
        *root.glob("*/auth_tokens.json"),
        root / "auth_tokens.json",
        *(cache / "onedriver").glob("*/auth_tokens.json"),
        home / ".config/onemount/auth_tokens.json",
        home / "auth_tokens.json",
    ]

matches = set()
for path in candidates:
    if path.is_symlink() or not path.is_file():
        continue
    try:
        data = json.loads(path.read_text())
    except (OSError, ValueError):
        continue
    if not isinstance(data, dict):
        continue
    identity = data.get("account")
    if isinstance(identity, str) and identity.strip().casefold() == account:
        matches.add(path.resolve())

if len(matches) != 1:
    sys.exit("Expected one matching test credential. Supply the intended token file explicitly.")
token, = matches
data = json.loads(token.read_text())
access = data.get("access_token")
expiry = data.get("expires_at")
if (str(data.get("account", "")).strip().casefold() != account
        or not isinstance(access, str) or not access.strip()
        or type(expiry) is not int or expiry <= time.time()):
    sys.exit("Missing, expired or invalid test credentials. Refresh the test account and retry.")

target = "/tmp/auth-tokens/auth_tokens.json"
values = {
    "ONEMOUNT_AUTH_PATH": str(token),
    "ONEMOUNT_AUTH_MOUNT_SOURCE": str(token),
    "ONEMOUNT_AUTH_MOUNT_TARGET": target,
    "ONEMOUNT_AUTH_FILE_NAME": token.name,
    "ONEMOUNT_AUTH_PATH_DOCKER": target,
}
environment = "".join(f"export {name}={shlex.quote(value)}\n" for name, value in values.items())
service = {
    "volumes": [{"type": "bind", "source": str(token).replace("$", "$$"),
                 "target": target, "read_only": True, "bind": {"create_host_path": False}}],
    "environment": {"ONEMOUNT_AUTH_PATH": target},
}
services = ("test-runner", "unit-tests", "integration-tests", "system-tests", "coverage", "shell")
override = {"services": {name: service for name in services}}

def write_private(path, contents):
    path.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.NamedTemporaryFile(mode="w", dir=path.parent, delete=False) as out:
        out.write(contents)
    os.replace(out.name, path)

write_private(Path(".env.auth"), environment)
# JSON is valid YAML and safely quotes host paths containing spaces.
write_private(Path("docker/compose/docker-compose.auth.yml"), json.dumps(override, indent=2) + "\n")
print("Configured read-only access to the selected test credential.")
PY
