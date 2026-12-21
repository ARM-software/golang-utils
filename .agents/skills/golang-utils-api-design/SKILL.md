---
name: golang-utils-api-design
description: Design or review exported Go APIs, avoid exposing third-party implementation types, and check naming, receivers, documentation and examples.
metadata:
  scope: repo
  references: >-
    [Effective Go](https://go.dev/doc/effective_go),
    [initialisms](https://go.dev/wiki/CodeReviewComments#initialisms) and
    [Go documentation comments](https://go.dev/doc/comment).
---

# Review the API from a caller's package

Write the intended call first. Read it with its package qualifier. Keep
required values explicit, make optional policies discoverable and separate
construction from operations. Avoid introducing a public configuration type
solely to forward private implementation details.

- Match established initialisms (`URL`, `HTTP`, `ID`, `FS`). For runtime
  string conversion use `utils/strings/casing` helpers such as `ToSnakeCase`
  and `ToPascalCase`. Never change a wire key just to match a Go identifier.
- For a new closed set of choices, use a typed `iota` enum with `go tool enumer`
  rather than string constants. Follow `golang-utils-generation` for stable
  external names and zero-value handling. Keep open-ended names as strings
  and preserve existing public types.
- Choose pointer receivers for mutable state, locks and identity-bearing
  objects. Copy a configuration deliberately when applying per-call options;
  a shallow copy still shares maps and slices.
- Put package guidance in `doc.go` and start exported comments with the
  identifier. Explain useful defaults, nil handling, concurrent use, ownership
  and error inspection. Use British English in prose, preserving identifiers.
- When replacing a public API, identify existing consumers, explain the
  compatibility strategy and test an old call alongside the preferred one.

## Keep implementation dependencies private

Ask whether replacing a library would force callers to edit their imports,
implementations or mocks. Prefer standard contracts or narrow package-owned
types. Convert to vendor types inside an adapter. Check embedded methods,
fields, callbacks, options, constraints and error identities as well as
direct parameters and results.

An alias preserves type identity **and** the dependency. Use it to preserve
an existing signature, not to hide a dependency in a new API. See the
[public API dependency guide](https://github.com/ARM-software/golang-utils/blob/master/guides/public-api-dependencies.md)
for the `FS.Open` example and compatibility checks.

Check `go doc -all .` in the owning module. Use external `Example` functions for
compilable examples and `// Output:` only when the output is deterministic.

References: [Effective Go](https://go.dev/doc/effective_go),
[initialisms](https://go.dev/wiki/CodeReviewComments#initialisms) and
[Go documentation comments](https://go.dev/doc/comment).
