---
name: golang-utils-compatibility
description: Modernise Go APIs without breaking existing callers. Use when replacing, renaming or deprecating public APIs or reviewing proposed removals.
metadata:
  scope: repo
  references: >-
    [Java deprecation guidance](https://docs.oracle.com/en/java/javase/21/core/how-deprecate-apis.html),
    [Go compatibility](https://go.dev/doc/go1compat) and
    [Go deprecation comments](https://go.dev/doc/comment#deprecation).
---

# Modernise APIs while preserving backwards compatibility

Go has changed considerably since `golang-utils` began in 2020. New language
features, standard library additions and evolving Go idioms give us better
ways to express some operations. Let callers adopt them at their own pace.

Follow the long-standing Java distinction between recommending a replacement
and signalling an intention to remove an API. **Deprecation alone does not
mean removal is planned.** A deprecated API may remain supported indefinitely.
Do not infer a removal date from its age or from a new major version.

## Introduce a preferred API

1. Identify the benefit to callers. If only the implementation needs to
   change, modernise it behind the existing API without deprecating anything.
2. When the public shape needs to change, add the preferred entry point
   alongside the original. Preserve existing imports, signatures, interface
   method sets and documented behaviour.
3. Keep the old entry point as a wrapper when the contracts match. If defaults,
   errors or resource ownership differ, preserve the original semantics in
   the compatibility path and explain the differences to callers.
4. Add a separate `Deprecated:` paragraph to the Go documentation. Name the
   replacement and explain how to migrate. Use the preferred API in new
   examples and code.

For example, `utils/logs/file_logger.go` keeps the original constructor
available while directing new callers to the idiomatic `New` form:

```go
// CreateFileLogger creates a file logger.
//
// Deprecated: Use [NewFileLogger] instead.
func CreateFileLogger(logFile string, loggerSource string) (Loggers, error) {
    return NewFileLogger(logFile, loggerSource)
}
```

## Review compatibility from the caller's perspective

Test an existing call unchanged alongside the preferred call. Check observable
behaviour, including zero values, error identities and serialised output where
relevant. A clean search for internal callers says nothing about external use.
Treat any proposed removal as a separate breaking-change decision, not routine
cleanup. See `golang-utils-releases` for migration and release guidance.

References: [Java deprecation guidance](https://docs.oracle.com/en/java/javase/21/core/how-deprecate-apis.html),
[Go compatibility](https://go.dev/doc/go1compat) and
[Go deprecation comments](https://go.dev/doc/comment#deprecation).
