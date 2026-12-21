<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# Migration guides

These guides describe transitions between supported APIs and import paths:

- [Filesystem globbing](filesystem-glob.md): update custom `FS.Open` methods
  and mocks after the move to doublestar v4.
- [Replacing ozzo `validation.Required`](ozzo-required.md): preserve pre-v4.4
  zero-valued struct semantics with `utils/validation.IsRequired`.
- [Migrating pagination](pagination.md): upgrade the collection and pagination
  modules together and update test fixture and mock imports.
- [Refactoring Go modules without breaking imports](refactoring-go-modules.md):
  split modules, preserve old paths, and verify compatibility.
- [Serialisation packages](serialisation.md): new import paths and existing
  compatible imports.
