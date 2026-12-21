<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# Golang utilities guides

Use these task guides alongside the generated Go API reference.

- [Read one file from a filesystem, a URL or Git](../utils/fetch/README.md):
  load a schema or release asset, limit how much you read, check its SHA-256
  digest and record the Git commit or final URL for later use.
- [Repository skills](skills.md): discover and load skills in a coding harness.
- [Public API dependencies](public-api-dependencies.md): keep implementation
  choices out of exported Go contracts and preserve existing callers.

- [Go modules](go-modules.md): consuming individual modules, developing with
  the repository workspace, running checks, and preparing [CDS](https://github.com/ARMmbed/continuous-delivery-scripts) releases.
- [Reusable Go multimodules actions](action-go-multimodules.md): choose the
  orchestrator or individual discovery, tool setup, command, and test/coverage actions for
  this repository or another Go project.
- [Migration guides](migrations/index.md): backward-compatible module
  refactoring and supported import-path transitions.
