<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# Keeping implementation dependencies out of public Go APIs

Before exporting a type or function, ask: **If we replaced this dependency
tomorrow, would callers have to change their code, mocks or imports?**
If so, decide whether supporting that dependency is part of the package's
purpose or just how the package works today.

## Choose a contract the caller needs

| Caller needs | Prefer |
| --- | --- |
| Read bytes or traverse files | A standard contract such as `io.Reader` or `io/fs.FS` |
| Supply a few operations | A narrow interface defined by the consuming package |
| Pass configuration or receive results | Package-owned options or values, converted at the point of use |
| Interoperate with a particular SDK | An explicit adapter package, or a separate module if the dependency should be optional |

Use the simplest contract that preserves the required behaviour. For example,
`io.Reader` alone is insufficient if the caller must close the resource.
Document ownership, cancellation and which errors callers can inspect.

Suppose a new API needs to open a stream for reading. Returning `backend.File`
would require every implementation to use that exact return type. If callers
only need to read and close the stream, the contract could be:

```go
type Opener interface {
    Open(name string) (io.ReadCloser, error)
}
```

Give the adapter that exact signature and delegate to the backend inside it.
A backend method returning `backend.File` does **not** implement `Opener`
automatically, even if its result implements `io.ReadCloser`. Go requires
[identical method signatures](https://go.dev/ref/spec#Type_identity).
This is a design choice for a new API, not a compatible edit to a published one.

## Check for indirect exposure

Review `go doc -all .` in the owning package alongside the source diff.
Look beyond direct parameters and results:

- Follow embedded types and interfaces. They can expose backend methods
  through a package-owned type, even when its name looks independent.
- Check exported fields, aliases, callbacks, generic constraints and options.
  An option accepting `backend.Config` still binds callers to that backend.
- Check whether callers must import a dependency to classify an error.
  Prefer a stable package error contract and preserve documented identities.
- If exposing a dependency is intentional, document which versions callers
  must use and why the integration requires that type.

## When a dependency type is already public

`filesystem.FS.Open` originally returned `doublestar/v3.File` because v3's
`GlobOS` required that signature. Globbing now uses v4 through an `io/fs`
adapter. Changing `Open` to return `filesystem.File` would still break
external implementations, even though the new globber no longer calls it.

The [filesystem migration guide](migrations/filesystem-glob.md) shows the
compatibility approach:

1. Direct new callers to `GenericOpen`, which already supplies the required
   operation. Prefer an existing method over adding a requirement to `FS`.
2. Keep the old signature. `type LegacyDoubleStarFile = doublestarv3.File`
   preserves type identity. Omitting `=` creates a distinct type.
3. Document the reason for the alias and the preferred replacement with
   `Deprecated:` comments. **The alias still requires v3.** It preserves an
   existing contract; it does not isolate a new API from a dependency.
4. Check both sides of the contract. Compile an implementation with the
   original signature against the current interface, and compile a current
   implementation against the old caller's interface. Exercise the behaviour
   through both entry points and regenerate affected mocks.

See [the glob compatibility tests](../utils/filesystem/glob_test.go). Run
the owning module's tests with `GOWORK=off` and test affected consumers in
the workspace. A successful build of the new implementation alone cannot
prove that an external implementation still compiles.
