#!/usr/bin/env python3
"""Fail CI if release metadata, generated docs, or a release tag drift."""
import argparse
import json
import re
from pathlib import Path


def check(root: Path, tag: str = "") -> str:
    version = (root / "VERSION").read_text().strip()
    if not re.fullmatch(r"(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)", version):
        raise ValueError("VERSION must use MAJOR.MINOR.PATCH")

    def same(label, actual):
        if actual != version:
            raise ValueError(f"{label}: expected {version}, found {actual!r}")

    def match(file, pattern):
        result = re.search(pattern, (root / file).read_text(), re.M)
        if not result:
            raise ValueError(f"Missing version in {file}")
        same(file, result.group(1))

    for file in ("package.json", "apps/frontend/package.json"):
        same(file, json.loads((root / file).read_text()).get("version"))
    lock = json.loads((root / "package-lock.json").read_text())
    same("lockfile", lock.get("version"))
    for package in ("", "apps/frontend"):
        same(f"lockfile packages[{package}]", lock["packages"][package].get("version"))
    match("apps/mobile/app/build.gradle.kts", r'versionName\s*=\s*"([^"]+)"')
    match("apps/backend/cmd/api/main.go", r"@version\s+(\S+)")
    match("apps/backend/docs/docs.go", r'Version:\s*"([^"]+)"')
    match("apps/backend/docs/swagger.yaml", r"^  version: [\"']?([0-9.]+)[\"']?$")
    swagger = json.loads((root / "apps/backend/docs/swagger.json").read_text())
    same("Swagger JSON", swagger["info"]["version"])
    notes = root / "docs/releases" / f"{version}.md"
    if not notes.exists() or not notes.read_text().startswith(f"# Mini ERP {version}\n"):
        raise ValueError(f"Missing or mismatched release notes: {notes}")
    if tag and tag != f"v{version}":
        raise ValueError(f"Tag {tag!r} does not match v{version}")
    return version


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--tag", default="")
    args = parser.parse_args()
    try:
        version = check(Path(__file__).resolve().parents[1], args.tag)
    except (ValueError, KeyError, OSError) as error:
        parser.exit(1, f"Version check failed: {error}\n")
    print(f"Version consistent: {version}")
