# Mini ERP project conventions

These rules apply to the entire monorepo and all future changes.

## Commit messages

Use Conventional Commits:

```text
<type>[optional scope][optional !]: <description>
```

- Types: `feat`, `fix`, `refactor`, `perf`, `docs`, `style`, `test`, `build`, `ci`, `chore`, and `revert`.
- Prefer a scope when useful, such as `backend`, `frontend`, `mobile`, `infra`, or `repo`.
- Describe the actual change concisely. Use a semantic title for squash commits too.
- Mark breaking changes with `!` or a `BREAKING CHANGE:` footer and explain the migration required.
- Examples: `feat(vehicles): add identity editing`, `fix(frontend): simplify delete action label`, `docs(repo): document release conventions`.
- Do not rewrite published commits just to change their message format without explicit authorization.

## Versioning

Use Semantic Versioning (`MAJOR.MINOR.PATCH`) for releases:

- MAJOR: incompatible changes to the public contract.
- MINOR: backward-compatible features.
- PATCH: backward-compatible fixes.
- Classify compatibility from the actual changes, not only the commit type. Document breaking changes and upgrade steps.
- A version describes a release, not every commit. Documentation, tests, refactoring without behavior changes, or CI changes do not automatically require a new application version.
- Starting with the corrected v0.3.0 release, use one project version from root VERSION for frontend, backend Swagger metadata, and Android versionName. This intentionally replaces the earlier independent component numbering. Keep package manifests, lockfile, generated Swagger, and release notes consistent; run python3 scripts/check-version.py. Inspect remote tags and GitHub Releases before choosing the next release number. Unreleased builds are not prior releases. See docs/versioning.md.
- Android `versionName` follows SemVer. Its `versionCode` is a separate monotonically increasing integer for distributed APK updates, not a semantic version.
- If a release tag is created, use `vMAJOR.MINOR.PATCH` for a project release, or an explicitly documented component tag convention. Never move a published release tag to another commit.
