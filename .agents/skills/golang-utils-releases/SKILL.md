---
name: golang-utils-releases
description: Review Go dependency upgrades, backwards compatibility, migration paths, versioned module requirements and release news in golang-utils.
metadata:
  scope: repo
  references: >-
    [migration guides](https://github.com/ARM-software/golang-utils/blob/master/guides/migrations/index.md),
    [SemVer](https://semver.org/) and [Go major version suffixes](https://go.dev/ref/mod#major-version-suffix).
---

# Prepare a compatible change

Start with what consumers import. Check public symbols, interface method sets,
zero values, serialised field names, error identities and generated mocks.
A method added to an interface can break an external implementation even
when all local tests pass. Prefer an optional capability, an additive
constructor or a forwarding package for a moved API.

Before upgrading, check whether the dependency appears in exported types,
including aliases and embedded interfaces. Compile an old implementation
against the new interface and a new implementation against the old contract.
See the [public API dependency guide](https://github.com/ARM-software/golang-utils/blob/master/guides/public-api-dependencies.md).

For a dependency upgrade, inspect the owning module's `go mod why -m` and
`go list -m all` output with `GOWORK=off`. Upgrade the specific dependency
with `go get module@version`, tidy, and review direct and indirect changes.
Check the Go version, tool requirements and the selected versions in other
consumers. Test both the isolated module and the workspace.

Add a separate single-line news file under `changes/` for each distinct change in a pull request.
Use `golang-utils-versioning` to choose the extension. For a breaking change,
use `.feature` with `:boom:` and migration instructions. Do not use `.major`.
Follow the categories and filename convention in the
[news file guide](https://github.com/ARM-software/golang-utils/blob/master/CONTRIBUTING.md#news-files).
Prefer an emoji shortcode followed by the bracketed module name in backticks
and the change's impact on users. For example:

```text
:bug: `[subprocess]` Fixed a start-up race that could cause a process to start twice.
```

Use the action name or repository area when no Go module applies. Include
migration steps where needed.

Keep edit-time local replacements separate from published version requirements.
Review `.github/workflows/release.yml` before changing release automation;
do not create tags as part of a routine library edit.

References: [migration guides](https://github.com/ARM-software/golang-utils/blob/master/guides/migrations/index.md),
[SemVer](https://semver.org/) and [Go major version suffixes](https://go.dev/ref/mod#major-version-suffix).
