<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# Golang utilities

[![Go Badge](https://img.shields.io/badge/go-v1.26-blue)](https://golang.org/)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)
[![CI](https://github.com/ARM-software/golang-utils/actions/workflows/ci.yml/badge.svg)](https://github.com/ARM-software/golang-utils/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/ARM-software/golang-utils/utils.svg)](https://pkg.go.dev/github.com/ARM-software/golang-utils/utils)
[![Documentation](https://badgen.net/badge/Documentation/GitHub%20Pages/blue?icon=github)](https://arm-software.github.io/golang-utils)
[![Compliance](https://badgen.net/badge/License%20Report/compliant/green?icon=libraries)](https://arm-software.github.io/golang-utils/third_party_IP_report.html)
[![CII Best Practices](https://bestpractices.coreinfrastructure.org/projects/6531/badge)](https://bestpractices.coreinfrastructure.org/projects/6531)
![Scorecard](https://img.shields.io/ossf-scorecard/github.com/ARM-software/golang-utils?label=openssf%20scorecard&style=flat)

## Overview

This repository contains various helpers and utilities for Golang in order to do actions not available in the standard library.
It was initially developed for numerous projects at Arm, including some running in production, in order to apply the DRY principle.

Few helpers may be themselves leveraging 3rd party libraries.

*Maintainers:* @ARM-software/golang-utils-admin

## Using this library

Each top-level consumable package under `utils/` is now its own Go module.

Use the narrowest module that matches the package you import. For example:

```bash
go get github.com/ARM-software/golang-utils/utils/collection@latest
go get github.com/ARM-software/golang-utils/utils/http@latest
go get github.com/ARM-software/golang-utils/utils/serialisation@latest
go get github.com/ARM-software/golang-utils/utils/validation@latest
```

> **Compatibility note:** The `github.com/ARM-software/golang-utils/utils`
> module remains a lightweight umbrella for compatibility and tooling. New
> consumers should depend on an individual submodule. The first submodule tags
> will be published by the next [CDS](https://github.com/ARMmbed/continuous-delivery-scripts)
> project release; `v1.170.7` and earlier contain only the original umbrella module.
>
> If a project still requires a pre-split umbrella version such as
> `github.com/ARM-software/golang-utils/utils v1.170.7`, upgrade that
> requirement to the first split-aware umbrella release before adding an
> individual module such as
> `github.com/ARM-software/golang-utils/utils/collection`. Mixing a pre-split
> umbrella version with a split module causes Go to fail with an `ambiguous
> import` error because both modules appear to provide the same package path.

See the [Go modules guide](guides/go-modules.md) for consumer and developer guidance.

## Releases

For release notes and a history of changes of all **production** releases, please see the following:

- [Changelog](CHANGELOG.md)

## Project Structure

The following describes the major aspects of the project structure:

- `docs/` - Code reference documentation.
- `go.work` - Repository-wide Go workspace definition.
- `utils/` - Umbrella module plus the repository's Go submodules.
- `changes/` - Collection of news files for unreleased changes.

## Getting Help

- For interface definition and usage documentation, please see [GitHub Pages](https://arm-software.github.io/golang-utils).
- For a list of known issues and possible workarounds, please see [Known Issues](KNOWN_ISSUES.md).
- To raise a defect or enhancement please use [GitHub Issues](https://github.com/ARM-software/golang-utils/issues) or [GitHub discussions](https://github.com/ARM-software/golang-utils/discussions).

## Contributing

- The [repository skills](guides/skills.md) give contributors and coding agents
  practical guidance on designing, testing and maintaining Go modules.
- We are committed to fostering a welcoming community, please see our
  [Code of Conduct](CODE_OF_CONDUCT.md) for more information.
- For ways to contribute to the project, please see the [Contributions Guidelines](CONTRIBUTING.md)
- For a technical introduction into developing this package, please see the [Development Guide](DEVELOPMENT.md)
