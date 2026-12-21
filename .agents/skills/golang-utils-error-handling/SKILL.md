---
name: golang-utils-error-handling
metadata:
  scope: repo
  references: >-
    [Go error inspection](https://pkg.go.dev/errors) and
    [repository error helpers](https://github.com/ARM-software/golang-utils/tree/master/utils/commonerrors).
description: Use commonerrors in golang-utils to classify, wrap, combine and test Go errors while preserving public sentinel identities, cancellation and safe diagnostics.
---

# Error handling with commonerrors

References: [Go error inspection](https://pkg.go.dev/errors) and
[repository error helpers](https://github.com/ARM-software/golang-utils/tree/master/utils/commonerrors).

## Start with the caller

Identify what the caller needs to distinguish: missing input, an absent
resource, an unsupported operation, a temporary failure or cancellation.
Check the package's existing exported errors and tests before changing a
classification. Use `github.com/ARM-software/golang-utils/utils/commonerrors`
for new errors. The implementation is in `utils/commonerrors/errors.go`.

## Choose a classification

| Situation | Helper or classification |
| --- | --- |
| Missing argument or dependency | `UndefinedParameter` or `UndefinedVariable` |
| Malformed input | `ErrInvalid` |
| Value outside a permitted range | `ErrOutOfRange` |
| Content exceeds a size limit | `ErrTooLarge` |
| Valid identifier with no matching resource | `ErrNotFound` |
| Unsupported capability or option | `ErrUnsupported` |
| Missing or rejected credentials | `ErrUnauthorised` |
| Access prohibited by policy | `ErrForbidden` |
| Failed precondition or conflicting state | `ErrCondition` or `ErrConflict` |
| Unavailable dependency | `ErrUnavailable` |
| Serialisation or deserialisation failure | `ErrMarshalling` |
| Cancellation or deadline expiry | `ErrCancelled` or `ErrTimeout` |
| Explicit interruption unrelated to context cancellation | `ErrInterrupted` |
| Unanticipated failure with no more specific class | `ErrUnexpected` |

Use `reflection.IsNilInterface` for dependencies that might hold a typed nil.
Use `reflection.IsEmpty` when whitespace-only strings should count as absent.
Check explicitly when zero, `false` or empty content is valid.

### Distinguish absent, invalid and inaccessible input

For a required relative file path, validate the argument before accessing
the filesystem. A missing argument, a malformed path and a valid path that
does not exist require different responses from the caller:

```go
func validateRelativeFilePath(root filesystem.FS, path string) error {
    if reflection.IsNilInterface(root) {
        return commonerrors.UndefinedVariable("filesystem")
    }
    if reflection.IsEmpty(path) {
        return commonerrors.UndefinedParameter("path")
    }
    if !fs.ValidPath(path) || path == "." {
        return commonerrors.New(commonerrors.ErrInvalid, "expected a relative file path")
    }
    info, err := root.Stat(filesystem.FilePathFromSlash(root, path))
    if err != nil {
        return commonerrors.DescribeCircumstancef(err, "inspect %q", path)
    }
    if !info.Mode().IsRegular() {
        return commonerrors.Newf(commonerrors.ErrInvalid, "%q is not a regular file", path)
    }
    return nil
}
```

Here `fs` is `io/fs`. `fs.ValidPath` checks syntax; it does not enforce
symlink containment. Preserve the filesystem's classification instead of
assuming every failed `Stat` means the file is missing. For raw OS errors
at the filesystem boundary, reuse `filesystem.ConvertFileSystemError`.

## Create, propagate or wrap

- For a new error, prefer `commonerrors.New` or `Newf` to `errors.New` or
  `fmt.Errorf`. Instead of `fmt.Errorf("%w: unsupported body %T", commonerrors.ErrInvalid, body)`,
  use `commonerrors.Newf(commonerrors.ErrInvalid, "unsupported body %T", body)`.
  Pass an existing cause directly to `WrapError` or `WrapErrorf` when
  mapping it to a classification, rather than formatting `err.Error()`. Include
  the operation and a safe identifier when they help locate the failure.
- Return an existing error unchanged when no additional context is useful.
  Check `err != nil` before wrapping: several helpers create an error even
  when the original error is nil.
- Use `DescribeCircumstance` or `DescribeCircumstancef` to add context to an
  existing common error. An unclassified error becomes `ErrUnexpected`.
  Use `WrapIfNotCommonError` to supply a more specific fallback.
- Use `WrapError` or `WrapErrorf` when deliberately mapping a dependency
  failure to a common classification. The target is the wrapped error;
  the original message can appear as text. Do not assume `errors.Is` or
  `errors.As` will still find the original cause.
- When the exact non-context error must remain inspectable, use it as the
  target of `commonerrors.Errorf`. If both identities are part of the API,
  test each separately.

For example, define a package sentinel only when callers need a distinction
more specific than the shared class:

```go
// ErrUnsupportedOption reports an option the selected backend cannot apply.
var ErrUnsupportedOption = commonerrors.New(commonerrors.ErrUnsupported, "unsupported option")

// In the option application loop:
if err := opt(target); err != nil {
    return commonerrors.Errorf(err, "option %d", i+1)
}
```

This lets callers recognise both `ErrUnsupportedOption` and
`commonerrors.ErrUnsupported` when the option returns that sentinel.
Treat exported sentinels as part of the public contract. Reuse the declared
value; constructing another error with the same message changes its identity.

## Preserve cancellation and cleanup failures

Use `parallelisation.DetermineContextError(ctx)` where the package exposes
common cancellation classes. `commonerrors.ConvertContextError` maps standard
context errors to common errors. If callers expect `context.Canceled` or
`context.DeadlineExceeded` through `errors.Is`, return `ctx.Err()` directly
or retain that identity alongside the common classification. Respect protocol
sentinels such as `io.EOF` at reader boundaries.

When an operation owns a stream, close it even if reading fails. Use
`commonerrors.Join` to keep independent failures visible:

```go
data, readErr := safeio.ReadAll(ctx, body)
if err := commonerrors.Join(readErr, body.Close()); err != nil {
    return nil, err
}
return data, nil
```

`safeio.ReadAll` reports `ErrEmpty` for zero bytes. If empty files are valid,
check that the stream actually reached a successful EOF before accepting one.
Check `utils/safeio/read.go` for the reader's exact contract.

## Inspect errors and protect diagnostics

Use `commonerrors.Any` and `commonerrors.None` for classification, **even
for a single sentinel**. For example, write `commonerrors.Any(err, commonerrors.ErrEmpty)`
and `commonerrors.None(err, commonerrors.ErrNotFound)`.

Reserve `errors.Is(err, cause)` for directional identity checks where the
reverse match would be wrong. `Any` checks both directions, so it cannot tell
you whether a joined error already contains a particular wrapped cause.
Use `commonerrors.Ignore` only for a known
non-fatal condition. Applying it to a joined error can discard other failures.
Avoid matching message text when a stable class exists.

Never wrap or log raw dependency errors that might expose credentials,
signed queries or tokens. Return a typed error with sanitised context instead.
For HTTP responses, reuse `utils/http/errors.MapErrorToHTTPResponseCode`;
it returns nil for status codes below 400, so handle rejected redirects and
unexpected success statuses separately.

## Verify the public contract

- Use `utils/commonerrors/errortest` for class assertions. `RequireError`
  accepts **any** listed candidate. Use separate assertions when both the
  package sentinel and its common classification must match.
- Test cancellation, combined operation and cleanup failures, and redaction
  with dummy credentials where relevant. Assert message fragments only when
  the diagnostic itself matters.
- Run `go test -tags integration ./...` with `GOWORK=off` in each affected
  module. If a new helper import crosses a module boundary, check its versioned
  requirement and local replacement in `go.mod`.

## Review checklist

- Can callers distinguish a missing argument, an absent resource and denied access?
- Does each dependency failure use the nearest existing converter?
- Can callers still detect documented sentinels and context errors after wrapping?
- Does cleanup preserve the primary failure if closing also fails?
- Are diagnostics useful without disclosing credentials or relying on error text?
