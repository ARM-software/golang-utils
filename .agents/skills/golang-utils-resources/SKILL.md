---
name: golang-utils-resources
description: Define io.Closer ownership, unwind partial initialisation and coordinate shutdown with utils/resource and parallelisation closer stores.
metadata:
  scope: repo
  references: >-
    [io.Closer](https://pkg.go.dev/io#Closer) and
    [parallelisation](https://github.com/ARM-software/golang-utils/tree/master/utils/parallelisation).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Make ownership visible

For every acquisition identify who closes the resource, including on failure.
An injected client or filesystem usually remains caller-owned. A function
returning an open reader transfers ownership on success; close it locally
if validation fails before the return.

- For a single handle, defer cleanup immediately after the successful open.
  In long loops use a small function per iteration to avoid retaining handles.
- When the API also needs a description or an explicit non-closeable case,
  inspect `resource.NewCloseableResource` and `NewNonCloseableResource`.
- For several independent handles, register them as they are acquired:

```go
owned := parallelisation.NewCloserStoreWithOptions(
    parallelisation.Sequential, parallelisation.ExecuteAll,
    parallelisation.JoinErrors, parallelisation.OnlyOnce,
)
owned.RegisterCloser(reader, writer)
```

Call `owned.Close()` on setup failure and during normal shutdown. Set the
order deliberately if one close flushes into another resource. For callbacks
use a close-function store. Stop producers before closing their destinations.
Combine operation and cleanup errors with `commonerrors.Join`.

Test repeated shutdown, partial construction and two failing closers. Check
that caller-owned dependencies remain usable afterwards.

References: [io.Closer](https://pkg.go.dev/io#Closer) and
[parallelisation](https://github.com/ARM-software/golang-utils/tree/master/utils/parallelisation).
