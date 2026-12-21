---
name: golang-utils-interfaces
metadata:
  scope: repo
  references: >-
    [Go method sets](https://go.dev/ref/spec#Method_sets) and
    [Effective Go: interfaces](https://go.dev/doc/effective_go#interfaces).
description: Define or review Go interfaces in ARM-software/golang-utils, generate module-local and shared GoMock mocks, and verify their module dependencies.
---

# Skill: Go interfaces and mocks in golang-utils

Use this guide when designing, implementing or reviewing an interface.
Paths and commands are relative to the `golang-utils` repository root unless
stated otherwise. The examples use the Go toolchain and the repository's
module manifests. All instructions are self-contained.

## Core rule

Start with the behaviour a caller needs. Introduce an interface when the
caller should be able to substitute an implementation, such as a filesystem,
HTTP client or environment. First check whether an existing interface already
expresses that behaviour.

For example, `environment.IEnvironment` lets a caller look up a variable
without reading the process environment directly. A test can supply a
deterministic mock without changing global state.

## Define the contract

1. Find the owning `go.mod` and inspect neighbouring interfaces. Use
   `utils/environment/interfaces.go` for a top-level module and
   `utils/collection/stack/interface.go` for a nested package.
2. Follow the package's `interface.go` or `interfaces.go` naming convention.
   Use the repository copyright and SPDX header. Write exported documentation
   in British English. Use `doc.go` for package-level guidance.
3. Prefer a small `I`-prefixed interface such as `IEnvironment`. Preserve existing
   public names. Adding a required method breaks external implementations;
   use a separate capability interface when the behaviour is optional.
4. Put `context.Context` first for cancellable operations and variadic options
   last. Use pointers for request and result structs where appropriate. Define
   nil handling, ownership, cancellation and who closes returned streams.
   Keep options and concrete dependencies outside the interface file.
5. Keep the contract independent of its implementations and generated mocks.
   In particular, the owning package must build without importing its mocks.
6. Check whether implementers need a backend import just to satisfy a method
   signature. Go requires identical return types, even when both implement the
   same interface. Use an adapter for new integrations. Before changing a
   published method, review the [public API dependency guide](https://github.com/ARM-software/golang-utils/blob/master/guides/public-api-dependencies.md).

## Enforce conformance at compile time

Choose the pattern that matches what callers need from the constructor.

**Return the interface** when the implementation is an internal choice. The
compiler checks the return expression. For example, `utils/http.NewGenericClient`
initialises the standard client before returning it inside a `GenericClient`:

```go
func NewGenericClient(rawClient *http.Client) IClient {
    if rawClient == nil {
        rawClient = &http.Client{Transport: cleanhttp.DefaultPooledTransport()}
    }
    return &GenericClient{client: rawClient}
}
```

**Return the concrete type and assert conformance** when callers use the
implementation directly. Put the assertion beside the implementation. For
example, inside `utils/environment` the check would be:

```go
var _ IEnvironment = (*currentEnv)(nil)
```

Use the receiver type that callers actually pass. A method with a pointer
receiver belongs to the method set of `*currentEnv`, not `currentEnv`. A runtime type assertion is
appropriate for an optional capability, not for a required method.

## Generate both mock packages

For `utils/environment`, the directives after the imports cover both interfaces:

```go
//go:generate go tool mockgen -destination=../mocks/mock_$GOPACKAGE.go -package=mocks github.com/ARM-software/golang-utils/utils/$GOPACKAGE IEnvironmentVariable,IEnvironment
//go:generate go tool mockgen -destination=./mocks/mock_$GOPACKAGE.go -package=mocks github.com/ARM-software/golang-utils/utils/$GOPACKAGE IEnvironmentVariable,IEnvironment
```

- `go generate` runs in the source package directory. Adjust both destinations
  for nested packages: the first targets `utils/mocks`, the second the owning
  module's `mocks` directory. Include intermediate directories in the import
  path; `$GOPACKAGE` expands to the package name only.
- Check for filename and type collisions in both destinations. When extending
  an existing mock file, append names to both comma-separated interface lists
  rather than overwriting it with a second generator.
- Declare `tool go.uber.org/mock/mockgen` and require the repository's version
  of `go.uber.org/mock` in the owning module. If generated signatures import a
  sibling module, add its versioned requirement and relative `replace` in the
  consuming `go.mod`, including `utils/mocks/go.mod` where needed. Follow
  `guides/go-modules.md` for new modules.
- Use the module-local mocks in external tests (`package environment_test`) to avoid
  import cycles. Create a mock with `mocks.NewMockIEnvironment(gomock.NewController(t))`.
  Exercise observable behaviour, including failure paths and resource ownership.

For example, supply a missing variable to a consumer under test without
modifying the process environment:

```go
env := mocks.NewMockIEnvironment(gomock.NewController(t))
env.EXPECT().GetEnvironmentVariable("REGION").Return(nil, commonerrors.ErrNotFound)
// Pass env to the consumer and check its fallback or returned error.
```

## Review checklist

- Can a caller explain why each method belongs to this contract?
- Can existing implementations still satisfy it without unrelated changes?
- Does a constructor or explicit assertion check the intended method set?
- Are both mock directives beside the interface, with matching interface lists?
- Can a consumer import the contract without importing a backend or mocks?
- Do tests check the contract through its public API, including error paths?

## Verify

From the repository root, substitute the owning module for `utils/environment`:

```sh
go -C utils/environment generate -tags integration ./...
go test ./utils/environment/... ./utils/mocks/...
```

Run `go mod tidy` and `go test -tags integration ./...` separately in each
affected module with `GOWORK=off`. Run generation again and check the diff
for unexpected changes. Include both generated files and relevant `go.mod`
and `go.sum` changes. Never edit generated mocks by hand.

References: [Go method sets](https://go.dev/ref/spec#Method_sets) and
[Effective Go: interfaces](https://go.dev/doc/effective_go#interfaces).
