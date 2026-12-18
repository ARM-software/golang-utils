<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# Go multimodules composite action

This action orchestrates the individually reusable
[`detect-go-modules`](../detect-go-modules/README.md),
[`run-go-modules`](../run-go-modules/README.md), and
[`test-go-modules`](../test-go-modules/README.md) composite actions. It checks
that no module is omitted and keeps generation, lint, tests, JUnit and coverage
reporting consistent across the repository. Each action may also be called
independently from another Go repository.

Tasks: `list`, `build`, `download`, `analyze`, `generate`, `lint`, `verify`.
`verify` runs generation, lint and `gotestsum` tests, uploads per-module JUnit
and coverage reports plus combined coverage, and writes the Actions summary.
The JUnit artifact also contains EnricoMi's combined JSON report.
Grant the calling job `checks: write` and `pull-requests: write` if you want
same-repository pushes and pull requests to also receive a GitHub check run and
PR comment for the parsed JUnit results.
Applicable tasks use the `integration` build tag by default; callers can
override it with `build-tags`.

`verify` generates sequentially to protect shared outputs. It then lints one
module at a time because the linter already uses multiple CPUs. Set
`lint-max-parallel` to change the verification lint limit independently.
`max-parallel` controls tests during verification and standalone tasks.
Its default, `auto`, uses one module per available logical CPU except for
standalone lint, which uses one module at a time. Set `1` for sequential
execution. Each stage reports live progress and its five slowest modules.

`gomaxprocs` is optional. Omit it to preserve the environment and Go runtime
defaults, set `auto` to divide CPUs between workers, or set a positive integer
such as `'1'` to limit each Go process across the selected stages.

Callers must check out the repository, set up Go, and install
`gotestsum` and `golangci-lint` when running `verify`. The
[`setup-gotestsum`](../setup-gotestsum/README.md) action and official
[`golangci-lint-action`](https://github.com/golangci/golangci-lint-action)
can prepare the tools:

```yaml
- uses: actions/checkout@v7
- uses: actions/setup-go@v7
  with:
    go-version: '1.26.1'
- uses: ARM-software/golang-utils/actions/sync-go-workspace@<commit-sha>
  if: ${{ hashFiles('go.work') != '' }}
- uses: golangci/golangci-lint-action@v9
  with:
    version: latest
    install-only: true
- uses: ARM-software/golang-utils/actions/setup-gotestsum@<commit-sha>
  with:
    version: v1.13.0
- uses: ARM-software/golang-utils/actions/go-multimodules@<commit-sha>
  with:
    task: verify
    build-tags: integration
    artifact-prefix: '${{ github.job }}-'
```

Use a pinned commit SHA for the remote action reference. Within this repository,
use `uses: $/actions/go-multimodules`. `artifact-prefix` is
optional; its default keeps the artifact names `junit-reports` and `coverage`.

`modules-json` is available as an output for callers that need a matrix or
another workflow step. For separate-action examples, task modes, and how `$`
resolves across repositories, see
the [Go multimodules action guide](../../guides/action-go-multimodules.md).
