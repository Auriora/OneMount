"""Run with synthetic credentials and a private working directory."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

SCRIPT = Path(__file__).resolve().parents[1] / "scripts/setup-auth-reference.sh"


class AuthReferenceTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.cache = self.root / "cache space/onemount"
        self.override = self.root / "docker/compose/docker-compose.auth.yml"
        self.token = self.cache / "accounts/abc/auth_tokens.json"
        self.write(self.token)

    def write(self, path, account="test@example.com", expiry=4102444800):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(json.dumps(dict(account=account, access_token="fixture-secret", expires_at=expiry)))

    def configure(self, *args, account="TEST@example.com"):
        return subprocess.run([SCRIPT, *args], cwd=self.root, capture_output=True,
                              env=dict(PATH=os.environ["PATH"], HOME=str(self.root),
                                       XDG_CACHE_HOME=str(self.cache.parent), ONEMOUNT_TEST_ACCOUNT=account))

    def test_selects_nested_match_and_binds_only_one_file(self):
        self.write(self.cache / "mount/auth_tokens.json", "other@example.com")
        result = self.configure()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertNotIn("fixture-secret", self.override.read_text())
        for service in json.loads(self.override.read_text())["services"].values():
            volume, = service["volumes"]
            self.assertEqual(volume["source"], str(self.token))
            self.assertTrue(volume["read_only"])
            self.assertEqual(volume["target"], service["environment"]["ONEMOUNT_AUTH_PATH"])

    def test_duplicate_requires_explicit_path(self):
        self.write(self.cache / "auth_tokens.json")
        self.assertNotEqual(self.configure().returncode, 0)
        self.assertFalse(self.override.exists())
        self.assertEqual(self.configure(self.token).returncode, 0)

    def test_rejects_missing_identity_mismatch_expired_and_malformed(self):
        for account in ("", "other@example.com"):
            self.assertNotEqual(self.configure(self.token, account=account).returncode, 0)
        self.write(self.token, expiry=1)
        self.assertNotEqual(self.configure().returncode, 0)
        self.token.write_text("{")
        self.assertNotEqual(self.configure().returncode, 0)
        self.assertFalse(self.override.exists())


if __name__ == "__main__":
    unittest.main()
