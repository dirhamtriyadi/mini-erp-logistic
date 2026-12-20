"""No network or real secrets: exercise the same preflight invoked by CI."""
import os
from pathlib import Path
import subprocess
import unittest

SCRIPT = Path(__file__).resolve().parents[1] / "deploy-preflight.sh"
BASE = {
    "DEPLOY_SERVER": "192.0.2.10",
    "DEPLOY_USER_NAME": "root",
    "DEPLOY_SSH_PORT": "1122",
    "SSH_KEY": "fixture-private-key-not-a-real-key",
    "KNOWN_HOSTS": "fixture-known-host-not-a-real-host-key",
}

class DeployPreflightTest(unittest.TestCase):
    def run_check(self, **changes):
        env = {**os.environ, **BASE, **changes}
        result = subprocess.run(["bash", str(SCRIPT)], env=env, text=True, capture_output=True)
        output = result.stdout + result.stderr
        for value in BASE.values():
            if value not in ("root", "1122"):
                self.assertNotIn(value, output)
        return result.returncode, output

    def test_valid_configuration(self):
        self.assertEqual(self.run_check(), (0, ""))

    def test_missing_or_blank_secrets_are_named(self):
        for variable, name in [("DEPLOY_SERVER", "DEPLOY_HOST"), ("DEPLOY_USER_NAME", "DEPLOY_USER"), ("SSH_KEY", "DEPLOY_SSH_KEY"), ("KNOWN_HOSTS", "DEPLOY_KNOWN_HOSTS")]:
            for value in ("", " \n"):
                with self.subTest(variable=variable, value=value):
                    code, output = self.run_check(**{variable: value})
                    self.assertNotEqual(code, 0)
                    self.assertIn(name, output)
                    self.assertIn("Environment secrets", output)

    def test_malformed_destination(self):
        for host in ("root@example.com", "https://example.com", "example.com:1122", "example.com\n", "-option"):
            with self.subTest(host=host):
                self.assertNotEqual(self.run_check(DEPLOY_SERVER=host)[0], 0)
        self.assertNotEqual(self.run_check(DEPLOY_USER_NAME="root@host")[0], 0)

    def test_port_validation(self):
        for port in ("", "0", "65536", "-p 1122", "01122"):
            with self.subTest(port=port):
                self.assertNotEqual(self.run_check(DEPLOY_SSH_PORT=port)[0], 0)
        self.assertEqual(self.run_check(DEPLOY_SSH_PORT="65535"), (0, ""))

if __name__ == "__main__":
    unittest.main()
