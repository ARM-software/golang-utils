---
name: golang-utils-test-helpers
description: Choose reusable Go test fixtures, including mock pages and streams for pagination. Place builders and assertions in dedicated test modules and verify production dependency isolation.
metadata:
  scope: repo
  references: >-
    [Go testing](https://pkg.go.dev/testing),
    [Go module layout](https://go.dev/doc/modules/layout) and
    [filesystemtest](https://github.com/ARM-software/golang-utils/tree/master/utils/filesystem/filesystemtest).
---

# Keep test helpers out of application builds

Start with the callers. A fixture used only within one package belongs in
`*_test.go`. If several packages need it, look for a dedicated helper module
such as `utils/filesystem/filesystemtest` or `utils/commonerrors/errortest`.
Extend that module before creating another one.

For paginator tests, import `utils/collection/pagination/paginationtest`
from this repository. Use `page, count, err := paginationtest.GenerateMockCollection()`
for a finite collection. Check `err` before consuming the pages and compare
the number of items read with `count`, as in
[`TestGenerateMockCollection`](https://github.com/ARM-software/golang-utils/blob/master/utils/collection/pagination/paginationtest/testing_test.go).
Use `GenerateMockEmptyStream` to exercise an empty stream.

## Choose the dependency direction

- Put reusable test constructors, fixture options, fake data generators and
  assertions in a sibling or nested `<package>test` module with its own
  `go.mod`. Follow `golang-utils-new-module` for workspace and CI registration.
- The helper may import the production package. Production code must not
  import the helper, `testing` or assertion and fixture libraries. A file
  named `testing.go` is compiled into ordinary builds; only the `_test.go`
  suffix makes a file test-only.
- Use an external test package such as `filesystem_test` to import a helper
  that depends on the package being tested. For tests needing private state,
  keep the adapter in `*_test.go`. Avoid a reverse import to share a fixture.
- When migrating published helpers, check existing call sites and function
  types. Preserve compatibility where possible and document any differences.
  Do not forward from production to a helper that imports production.

## Design for the test author

Call `t.Helper()` before reporting failures. Register cleanup with `t.Cleanup`
for resources the helper owns. Prefer isolated filesystems, temporary
directories and local servers. Bound random workloads and expose options for
callers that need a fixed fixture shape. Use `collection.ForEach` for ordered
option application and `collection.GroupBy` for grouped assertions.

## Verify the boundary

Run `go list -deps .` in the production package without `-test`. Check for
unintended dependencies and compare with `go list -deps -test .`. A module's
`go.mod` can legitimately include imports used only in its tests; inspect
the compiled dependency graph before removing requirements. Run the tests
in the production and helper modules independently with `GOWORK=off`.

References: [Go testing](https://pkg.go.dev/testing),
[Go module layout](https://go.dev/doc/modules/layout) and
[filesystemtest](https://github.com/ARM-software/golang-utils/tree/master/utils/filesystem/filesystemtest).
