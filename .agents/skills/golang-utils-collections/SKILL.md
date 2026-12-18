---
name: golang-utils-collections
description: Choose slice, iterator and set helpers in utils/collection for transformations, lookups, grouping and duplicate handling.
metadata:
  scope: repo
  references: >-
    [collection helpers](https://github.com/ARM-software/golang-utils/tree/master/utils/collection),
    [set operations](https://github.com/ARM-software/golang-utils/blob/master/utils/collection/set.go)
    and [Go iterators](https://pkg.go.dev/iter).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Select a helper by the operation

Use `collection.Map` for one result per item and `MapWithError` for a
fallible conversion. Use `Filter` to retain matches, `ForEach` for side
effects without errors and `ForAll` for operations that can fail. Prefer
a direct loop when several exit conditions or local state make a chain
of callbacks difficult to follow.

```go
names := collection.Map(records, func(r Record) string { return r.Name })
distinct := collection.UniqueEntries(names)
missing := collection.Difference(required, distinct)
```

Use `UniqueBy` when identity comes from a field rather than the whole object.
Distinguish directional `Difference` from `SymmetricDifference`. Check the
documented ordering and duplicate behaviour before using a result for
serialisation. Sort explicitly if the output must be reproducible.

For `iter.Seq` inputs look at `MapSequence`, `FilterSequence`, `ForAllSequence`
and `Unique`. Check whether the selected helper materialises its output.
When implementing a sequence, stop when `yield` returns false. Test an empty
input, repeated keys, early termination and the first failed conversion.

References: [collection helpers](https://github.com/ARM-software/golang-utils/tree/master/utils/collection),
[set operations](https://github.com/ARM-software/golang-utils/blob/master/utils/collection/set.go)
and [Go iterators](https://pkg.go.dev/iter).
