import importlib.util
from pathlib import Path
import shutil
import tempfile
import unittest


ROOT = Path(__file__).resolve().parents[2]
SPEC = importlib.util.spec_from_file_location("check_version", ROOT / "scripts/check-version.py")
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


class VersionTests(unittest.TestCase):
    def test_repository_and_tag_match(self):
        version = (ROOT / "VERSION").read_text().strip()
        self.assertEqual(MODULE.check(ROOT, f"v{version}"), version)

    def test_wrong_tag_is_rejected(self):
        with self.assertRaisesRegex(ValueError, "Tag"):
            MODULE.check(ROOT, "v999.0.0")

    def test_stale_component_and_missing_notes_are_rejected(self):
        files = [
            "VERSION", "package.json", "package-lock.json",
            "apps/frontend/package.json", "apps/mobile/app/build.gradle.kts",
            "apps/backend/cmd/api/main.go", "apps/backend/docs/docs.go",
            "apps/backend/docs/swagger.json", "apps/backend/docs/swagger.yaml",
        ]
        version = (ROOT / "VERSION").read_text().strip()
        notes = f"docs/releases/{version}.md"
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for file in files + [notes]:
                destination = root / file
                destination.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(ROOT / file, destination)
            for file in files[1:]:
                with self.subTest(file=file):
                    target = root / file
                    original = target.read_text()
                    target.write_text(original.replace(version, "999.0.0"))
                    with self.assertRaises(ValueError):
                        MODULE.check(root)
                    target.write_text(original)
            (root / notes).unlink()
            with self.assertRaisesRegex(ValueError, "release notes"):
                MODULE.check(root)


if __name__ == "__main__":
    unittest.main()
