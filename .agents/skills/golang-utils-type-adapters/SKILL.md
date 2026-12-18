---
name: golang-utils-type-adapters
description: Adapt generated and external models to typed Go structs using utils/field, reflection and safecast without losing optional values or numeric precision.
metadata:
  scope: repo
  references: >-
    [optional fields](https://github.com/ARM-software/golang-utils/tree/master/utils/field),
    [reflection](https://github.com/ARM-software/golang-utils/tree/master/utils/reflection)
    and [safe conversions](https://github.com/ARM-software/golang-utils/tree/master/utils/safecast).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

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
