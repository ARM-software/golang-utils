---
name: golang-utils-releases
description: Review Go dependency upgrades, backwards compatibility, migration paths, versioned module requirements and release news in golang-utils.
metadata:
  scope: repo
  references: >-
    [migration guides](https://github.com/ARM-software/golang-utils/blob/master/guides/migrations/index.md),
    [SemVer](https://semver.org/) and [Go major version suffixes](https://go.dev/ref/mod#major-version-suffix).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Prepare a compatible change

Start with what consumers import. Check public symbols, interface method sets,
zero values, serialised field names, error identities and generated mocks.
A method added to an interface can break an external implementation even
when all local tests pass. Prefer an optional capability, an additive
constructor or a forwarding package for a moved API.

For a dependency upgrade, inspect the owning module's `go mod why -m` and
`go list -m all` output with `GOWORK=off`. Upgrade the specific dependency
with `go get module@version`, tidy, and review direct and indirect changes.
Check the Go version, tool requirements and the selected versions in other
consumers. Test both the isolated module and the workspace.

Use the news categories and filename convention in `CONTRIBUTING.md`. Describe
the consumer-visible effect, including migration steps for changed behaviour.
Keep edit-time local replacements separate from published version requirements.
Review `.github/workflows/release.yml` before changing release automation;
do not create tags as part of a routine library edit.

References: [migration guides](https://github.com/ARM-software/golang-utils/blob/master/guides/migrations/index.md),
[SemVer](https://semver.org/) and [Go major version suffixes](https://go.dev/ref/mod#major-version-suffix).
