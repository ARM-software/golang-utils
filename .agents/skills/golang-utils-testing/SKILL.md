---
name: golang-utils-testing
description: Test Go APIs and portability across operating systems and architectures using local fixtures, GoMock, testify, errortest and the CI platform matrix.
metadata:
  scope: repo
  references: >-
    [CI platform matrix](https://github.com/ARM-software/golang-utils/blob/master/.github/workflows/ci.yml),
    [testing](https://pkg.go.dev/testing),
    [httptest](https://pkg.go.dev/net/http/httptest) and
    [errortest](https://github.com/ARM-software/golang-utils/tree/master/utils/commonerrors/errortest).
---

# Test the public contract

Choose a behaviour that could regress. Use an external `_test` package when
the public API suffices. Give table cases meaningful names and report the
inputs that distinguish a failure without printing secrets.

| Boundary | Fixture or assertion |
| --- | --- |
| Files and paths | `filesystemtest.NewTestFs`, `filesystemtest.GenerateTestFile`, a rooted temporary directory for symlinks |
| HTTP | `httptest.NewServer` or `NewTLSServer` and its own client |
| Revision history | A local repository in `t.TempDir()` with explicit author information |
| Interface | The module's `mocks` package and `gomock.NewController(t)` |
| Classified errors | `errortest.RequireError` for one of several classes; separate assertions for each required identity |

Use `t.Helper()` for fixture failures and `t.Cleanup` for owned resources.
Use `require` for prerequisites and `assert` for independent observations.
Report goroutine failures to the test goroutine before calling fatal assertions.
Coordinate concurrent operations with channels; avoid elapsed-time guesses.
Isolate platform-dependent cases and record the reason for any skip.

From each changed module, with `GOWORK=off`, run
`go test -tags integration -count=1 ./...`. Check the suite's fixture
requirements before enabling integration tests. Run `go test -race ./...`
where supported for shared state. Report exact commands, failures and skips.

## Test portability on the target platforms

For modules that depend on OS or architecture behaviour, check the
`verify-platform-specific-go-modules` matrix in `.github/workflows/ci.yml`.
Module discovery alone does not add native platform coverage.

- For random filesystem fixtures, use `filesystemtest.GenerateTestFileTree`
  with `WithTestTreeDirectoryRange` and `WithTestTreeFileRange` to bound I/O.
  Keep enough entries for the paths under test. See `generateFixtureTree`
  in `utils/filesystem/fixture_test.go` for the Windows limits. Follow
  `golang-utils-test-helpers` when adding shared fixtures.
- For paths, symlinks, permissions or process handling, follow the
  `utils/filesystem` entries and run the same contract tests on Linux,
  macOS and Windows. Cross-compilation alone cannot verify runtime behaviour.
- For word-size assumptions, follow `utils/safecast` and exercise boundary
  values on `linux/386` as well as a 64-bit target. Disable the race detector
  on unsupported targets such as `linux/386`.
- If a required target is missing, add a matrix entry with the module path,
  a compatible runner, a unique artefact prefix and a distinct report name.
  Check each report for failures and unexpected skips.

References: [CI platform matrix](https://github.com/ARM-software/golang-utils/blob/master/.github/workflows/ci.yml),
[testing](https://pkg.go.dev/testing),
[httptest](https://pkg.go.dev/net/http/httptest) and
[errortest](https://github.com/ARM-software/golang-utils/tree/master/utils/commonerrors/errortest).
