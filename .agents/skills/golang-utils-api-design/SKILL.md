---
name: golang-utils-api-design
description: Design or refactor exported Go APIs in golang-utils, including naming, initialisms, receivers, package documentation and runnable examples.
metadata:
  scope: repo
  references: >-
    [Effective Go](https://go.dev/doc/effective_go),
    [initialisms](https://go.dev/wiki/CodeReviewComments#initialisms) and
    [Go documentation comments](https://go.dev/doc/comment).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Review the API from a caller's package

Write the intended call first. Read it with its package qualifier. Keep
required values explicit, make optional policies discoverable and separate
construction from operations. Avoid introducing a public configuration type
solely to forward private implementation details.

- Match established initialisms (`URL`, `HTTP`, `ID`, `FS`). For runtime
  string conversion use `utils/strings/casing` helpers such as `ToSnakeCase`
  and `ToPascalCase`. Never change a wire key just to match a Go identifier.
- Choose pointer receivers for mutable state, locks and identity-bearing
  objects. Copy a configuration deliberately when applying per-call options;
  a shallow copy still shares maps and slices.
- Put package guidance in `doc.go` and start exported comments with the
  identifier. Explain useful defaults, nil handling, concurrent use, ownership
  and error inspection. Use British English in prose, preserving identifiers.
- When replacing a public API, identify existing consumers, explain the
  compatibility strategy and test an old call alongside the preferred one.

Check `go doc .` in the owning module. Use external `Example` functions for
compilable examples and `// Output:` only when the output is deterministic.

References: [Effective Go](https://go.dev/doc/effective_go),
[initialisms](https://go.dev/wiki/CodeReviewComments#initialisms) and
[Go documentation comments](https://go.dev/doc/comment).
