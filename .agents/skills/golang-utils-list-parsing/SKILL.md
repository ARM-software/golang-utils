---
name: golang-utils-list-parsing
description: Parse delimited strings, lists and key-value pairs using utils/collection and choose blank-line, separator and output-order behaviour.
metadata:
  scope: repo
  references: >-
    [list parsing](https://github.com/ARM-software/golang-utils/blob/master/utils/collection/parseLists.go)
    and [encoding/csv](https://pkg.go.dev/encoding/csv).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Preserve the input grammar

For simple comma-separated values use `collection.ParseCommaSeparatedList`.
Use `ParseListWithCleanup` for another delimiter or
`ParseListWithCleanupKeepBlankLines` when positions matter. If quotes or
embedded newlines are significant, use a format-aware parser such as
`encoding/csv` instead of splitting a string.

Distinguish alternating keys and values from a list of pairs. A value may
contain the separator itself. For example, preserve the port in this value:

```go
values, err := collection.ConvertListOfPairsToMapWithOptions(
    []string{"endpoint:localhost:8080"},
    collection.WithPairSeparator(":"),
    collection.WithPairSplitMode(collection.SplitFirstMatch),
)
```

The default `SplitAllMatch` expects exactly two non-empty parts. Check errors
before consuming the result. Test malformed entries, repeated keys, blank
items and whitespace. If duplicate keys are forbidden, detect them before
conversion to a map loses the information. Use an ordered conversion helper
such as `ConvertMapToOrderedSlice` for stable diagnostic output.

References: [list parsing](https://github.com/ARM-software/golang-utils/blob/master/utils/collection/parseLists.go)
and [encoding/csv](https://pkg.go.dev/encoding/csv).
