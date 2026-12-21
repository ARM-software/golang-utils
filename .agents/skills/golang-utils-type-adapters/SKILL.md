---
name: golang-utils-type-adapters
description: Convert Go numeric types with utils/safecast, including lengths, byte counts and limits, and adapt generated or external models with utils/field and reflection.
metadata:
  scope: repo
  references: >-
    [optional fields](https://github.com/ARM-software/golang-utils/tree/master/utils/field),
    [reflection](https://github.com/ARM-software/golang-utils/tree/master/utils/reflection)
    and [safe conversions](https://github.com/ARM-software/golang-utils/tree/master/utils/safecast).
---

# Preserve the meaning of each field

Decode at the boundary, validate, then map to the receiving package's types.
Use a separate adapter for generated models. Inspect accessors for presence
information: a getter returning zero may hide an absent field. Keep `any`
and `map[string]any` local to genuinely open-ended input.

- `field.Optional(ptr, fallback)` supplies a default for nil. Use
  `field.ToOptional(false)` when false must remain distinguishable from
  omission. Choose `ToOptionalOrNilIfEmpty` only when zero means absent.
- Use `field.Equal` for two optional fields and `EqualValue` for a comparison
  with a concrete value. Use `reflection.IsNilInterface` for typed nil
  dependencies and `IsEmpty` for values where whitespace counts as missing.
- Prefer `utils/safecast` for integer conversions in production and test code,
  including widening conversions. Use `safecast.ToInt64(len(buf))` for byte
  counts and `safecast.ToInt(limit)` after checking that the limit fits `int`.
  Reuse the converted count when comparing and updating a remaining limit.
- `safecast.ToInt32` and other bounded helpers clamp out-of-range values.
  `RobustCast` can report an unsupported type; it does not turn clamping
  into a range error. Validate first when loss would change the contract.

```go
if n < 0 || n > math.MaxUint16 {
    return 0, commonerrors.New(commonerrors.ErrOutOfRange, "port")
}
return safecast.ToUint16(n), nil
```

For slices of models use `collection.MapWithError` when one conversion
can fail. Test nil, explicit zero, a boundary and the next value beyond it.

References: [optional fields](https://github.com/ARM-software/golang-utils/tree/master/utils/field),
[reflection](https://github.com/ARM-software/golang-utils/tree/master/utils/reflection)
and [safe conversions](https://github.com/ARM-software/golang-utils/tree/master/utils/safecast).
