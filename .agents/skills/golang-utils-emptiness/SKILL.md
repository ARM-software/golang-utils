---
name: golang-utils-emptiness
description: Check whether strings, pointers or optional values are set, blank or missing. Review empty-string comparisons, whitespace handling and nil checks using reflection.IsEmpty and reflection.IsNotEmpty.
metadata:
  scope: repo
  references: >-
    [Reflection helpers](https://github.com/ARM-software/golang-utils/tree/master/utils/reflection)
    and [emptiness rules](https://github.com/ARM-software/golang-utils/blob/master/utils/value/empty.go).
---

# Check whether a value is set

Prefer `reflection.IsEmpty(value)` for missing input and
`reflection.IsNotEmpty(value)` for presence. Import
`github.com/ARM-software/golang-utils/utils/reflection`.
Use these helpers in ordinary string checks as well as validation and adapters.

```go
if reflection.IsEmpty(pattern) {
    return nil, nil
}
if reflection.IsNotEmpty(prefix) {
    name = prefix + name
}
```

## Why use the helpers?

`pattern == ""` misses whitespace-only input. For `string` and `*string`,
the helpers check for whitespace using `strings.TrimSpace` without changing
the original value. They handle nil pointers and pointers to blank strings
in one check. Pass the pointer directly: `reflection.IsEmpty(label)` also
handles a nil `*string`, whereas `label != nil && reflection.IsEmpty(*label)`
excludes nil and introduces a separate branch.

## Preserve meaningful values

- Use exact comparisons for literal tokens or when whitespace is data.
  For example, an empty path prefix can mean “no prefix”, while `" "` can
  name a directory. Treating both as absent would search the wrong directory.
- If an explicit `false`, zero or empty string differs from an omitted
  field, check the pointer or the generated `Has...` method instead.
  `IsNotEmpty` is the inverse of `IsEmpty`, not a test for field presence.
- When replacing an existing check, test empty and whitespace-only input,
  a non-blank value with significant spaces and, for pointers, nil.

References: [Reflection helpers](https://github.com/ARM-software/golang-utils/tree/master/utils/reflection)
and [emptiness rules](https://github.com/ARM-software/golang-utils/blob/master/utils/value/empty.go).
