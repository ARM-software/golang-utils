---
name: golang-utils-modules
description: Add or split a golang-utils module, choose a package boundary, reuse sibling helpers and diagnose workspace-only builds or ambiguous imports.
metadata:
  scope: repo
  references: >-
    [repository module guide](https://github.com/ARM-software/golang-utils/blob/master/guides/go-modules.md),
    [module layout](https://go.dev/doc/modules/layout) and
    [Go workspaces](https://go.dev/ref/mod#workspaces).
---

# Choose the owning module

For a new module, follow `golang-utils-new-module` for setup and the
companion skill that explains when callers should use it.

1. Find the nearest `go.mod` above the code. Search `utils/` for an existing
   contract, implementation and tests before adding an abstraction. Put a
   reusable extension in the module that owns the behaviour.
2. Use a package for related functionality with the same dependencies. Give
   optional integrations their own modules when they pull in substantial
   dependencies. For example, `utils/filesystem/filesystemtest` imports
   `utils/filesystem`; the filesystem does not depend on the fixture module.
   Check for cycles including test imports.
3. For a new module match the directory to the module path, follow the
   neighbouring Go version, add a package or `doc.go`, and add its relative
   directory to `go.work`. Verify coverage in `.github/dependabot.yml` and
   `actions/detect-go-modules/action.yml` rather than maintaining a second list.
4. In each consumer, require a release version of each sibling and add a
   relative `replace` for local development. Replacements in dependencies do
   not propagate. Check the independent build before assuming a workspace
   success proves the published module is usable.

From the changed module, run `go mod tidy` and `go test -tags integration ./...`
with `GOWORK=off`. Re-enable the workspace to test affected consumers. A root
`go test ./...` does not traverse nested module boundaries. For ambiguous
imports check the old umbrella version and the split module before deleting
requirements.

References: [repository module guide](https://github.com/ARM-software/golang-utils/blob/master/guides/go-modules.md),
[module layout](https://go.dev/doc/modules/layout) and
[Go workspaces](https://go.dev/ref/mod#workspaces).
