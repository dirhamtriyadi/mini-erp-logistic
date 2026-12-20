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
- Before a release, inspect existing versions and tags, identify the component/release scope, and update its version and release notes consistently. Do not silently synchronize independently versioned components or invent release tags for undeclared releases.
- Android `versionName` follows SemVer. Its `versionCode` is a separate monotonically increasing integer for distributed APK updates, not a semantic version.
- If a release tag is created, use `vMAJOR.MINOR.PATCH` for a project release, or an explicitly documented component tag convention. Never move a published release tag to another commit.
