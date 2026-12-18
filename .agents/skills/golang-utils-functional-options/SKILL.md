---
name: golang-utils-functional-options
metadata:
  scope: repo
  references: >-
    [functional options](https://golang.cafe/blog/golang-functional-options-pattern)
    and [execution group options](https://github.com/ARM-software/golang-utils/blob/master/utils/parallelisation/group.go).
description: Design, implement or review functional options in golang-utils, including defaults, reusable option groups, validation and concurrent per-call overrides.
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Functional options in golang-utils

References: [functional options](https://golang.cafe/blog/golang-functional-options-pattern)
and [execution group options](https://github.com/ARM-software/golang-utils/blob/master/utils/parallelisation/group.go).

## Choose what belongs in an option

Start with a call that uses the defaults. Keep required inputs such as a
filesystem, client, context or file path explicit. Use options for independent
behaviours that callers can combine, such as concurrency, retries or download
limits. Keep plain data in a struct when callers need to inspect or serialise it.

For example, `utils/parallelisation/group.go` makes each policy visible:

```go
group := parallelisation.NewContextualGroup(
    parallelisation.ExecuteAll,
    parallelisation.Parallel,
    parallelisation.Workers(4),
    parallelisation.JoinErrors,
)
```

## Follow the owning package's pattern

1. Read its constructors, options and tests. Put new option definitions in
   `options.go` where practical. Keep the variadic option parameter last.
2. Use a named function type. `parallelisation.StoreOption` takes and returns
   `*StoreOptions`. For fallible settings, use a function that returns an error
   and apply it to a private copy. Preserve existing public method signatures.
3. Name fixed choices after the behaviour. Use a small factory for a value,
   such as `Workers(n)` or `WithMaxBytes(n)`. Capture immutable values; copy
   caller-owned slices and maps when retaining them.
4. Define defaults in one place. Resolve constructor options before starting
   work. For a shared instance, resolve each call against a fresh copy of the
   constructor defaults before opening files or making requests.
5. Document precedence. Ordered overrides must distinguish an omitted option
   from explicit `false`, zero or a cleared value. Use a domain-specific merge
   only if combining values is intentional. For reusable groups, follow
   `utils/retry/options.go`: apply the group in order at its position in the list.
6. Report invalid values and unsupported options with `commonerrors`. Do not
   publish partially applied settings or include credentials in diagnostics.

## Example: a reusable retry policy

`utils/retry/options.go` lets callers group a delay and an attempt limit.
The final option below changes the number of attempts for one policy:

```go
profile := retry.WithOptions(retry.WithAttempts(3), retry.WithFixedBackoff(time.Second))
policy := retry.WithOptions(profile, retry.WithAttempts(2))(nil)
```

The group creates defaults when passed nil. Passing a non-nil policy updates
that policy, so do not pass a shared instance for a per-call override. For
an example that fills in defaults after each option, see
`utils/serialisation/frontmatter/options.go`.

## Review and verify

- Does a call without options work? Do explicit zero and false override defaults?
- Is a group equivalent to writing its options inline, including repeated values?
- Does a failed override leave the next call unaffected? Can different goroutines
  safely share the same instance and option group?
- Can an external module define its own option without changing a shared interface?
  Does the wrong backend reject it before performing I/O?

Test observable behaviour through the public API. From each affected module
run `go test -tags integration ./...` with `GOWORK=off`. Run `go test -race ./...`
for shared state and concurrent overrides on a supported platform.
