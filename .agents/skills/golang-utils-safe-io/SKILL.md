---
name: golang-utils-safe-io
description: Choose safeio readers, writers and copy helpers for cancellable streams, enforce size limits and handle empty input or short reads.
metadata:
  scope: repo
  references: >-
    [safeio](https://github.com/ARM-software/golang-utils/tree/master/utils/safeio)
    and [Go reader semantics](https://pkg.go.dev/io#Reader).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Choose the stream contract

| Requirement | Helper in `utils/safeio` |
| --- | --- |
| Check cancellation before each read or write | `NewContextualReader`, `ContextualWriter` |
| Copy until EOF without buffering the whole stream | `CopyDataWithContext` |
| Copy a specified byte count | `CopyNWithContext` |
| Interrupt a blocked read when closing the source is permitted | `SafeCopyDataWithContext` |
| Read a known small input or bounded prefix | `ReadAll`, `ReadAtMost` |

`NewContextualReadCloser` registers a cancellation callback. Its wrapper's
normal `Close` stops that callback; arrange normal closure of the original
source too. Check whether the source permits concurrent close and read.
Do not grant cancellation the right to close a borrowed stream by accident.

`ReadAtMost(ctx, src, max, capacity)` limits bytes returned. A prefix of
length `max` does not establish EOF. To reject oversize input, validate a
non-negative limit, safely probe one additional byte and reject overflow.
Avoid allocating the entire configured limit up front. For an unbounded
integer limit avoid overflowing `max+1`.

`ReadAll` reports `commonerrors.ErrEmpty` for zero bytes. Decide whether
empty content is valid. Test zero, exactly the limit, one extra byte, a
reader returning data and an error together, cancellation and close failure.

References: [safeio](https://github.com/ARM-software/golang-utils/tree/master/utils/safeio)
and [Go reader semantics](https://pkg.go.dev/io#Reader).
