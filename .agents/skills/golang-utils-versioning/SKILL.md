---
name: golang-utils-versioning
description: Choose Go release increments and write or review changes/ news files for pull requests, including breaking changes, API removals and deprecations without a major version bump.
metadata:
  scope: repo
  references: >-
    [News files](https://github.com/ARM-software/golang-utils/blob/master/CONTRIBUTING.md#news-files),
    [Semantic Versioning](https://semver.org/) and
    [Go module paths](https://go.dev/ref/mod#major-version-suffix).
---

# Choose the release impact

Start with what an existing caller must change. Check imports, function
signatures, interface implementations, error identities and behaviour.
Prefer a compatible addition or staged deprecation where possible.

**Do not create a `.major` file or bump the major version.** Under SemVer,
a breaking change normally requires a major increment. For these Go modules,
v2 would require `/v2` in module declarations and imports. The release
automation does not rewrite those paths. Treat a future module migration
as a separate project, including sibling requirements and consumer upgrades.

## Write the news file

Add one single-line file to `changes/` per distinct change, even within the
same module or pull request. Use the issue number or, if there is no issue
or the filename is taken, a unique timestamp in `YYYYMMDDHHMM` format.
Choose the extension by impact:

| Impact | Extension | Increment |
| --- | --- | --- |
| Callers must change code or behaviour, including an API removal | `.feature` with `:boom:` | Minor |
| New capability or compatible enhancement | `.feature` | Minor |
| Compatible correction | `.bugfix` | Patch |
| Deprecated API still available | `.removal` | None |
| Consumer documentation | `.doc` | None |
| Repository guidance, tooling or CI only | `.misc` | None |

Start with an emoji shortcode and the bracketed module or area in backticks.
Describe the effect on users. For a break, name the old API and give the
replacement or migration step. A minor increment does not imply that callers
can upgrade unchanged.

For example, in `changes/202612210930.feature`:

```text
:boom: `[collection]` Moved pagination mocks to `paginationtest`. Replace `pagination.MockItem` with `paginationtest.MockItem`.
```

Before submitting, check the filename and message together. A `:boom:`
prefix alerts readers; the extension determines the release increment.
Check that the pull request describes the same migration.

References: [News files](https://github.com/ARM-software/golang-utils/blob/master/CONTRIBUTING.md#news-files),
[Semantic Versioning](https://semver.org/) and
[Go module paths](https://go.dev/ref/mod#major-version-suffix).
