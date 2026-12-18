---
name: golang-utils-subprocess
description: Execute, cancel, wait for or supervise child processes with utils/subprocess, command and supervisor, including environment and I/O ownership.
metadata:
  scope: repo
  references: >-
    [subprocess](https://github.com/ARM-software/golang-utils/tree/master/utils/subprocess)
    and [Go process execution](https://pkg.go.dev/os/exec).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Decide who waits for the child

Use `subprocess.Output` for small captured output and `Execute` for a
foreground operation. For a long-running process use `Start` and assign
one owner to `Wait(ctx)`. If setup needs custom streams, environment or
directory, choose the corresponding constructor before starting the child.

```go
out, err := subprocess.Output(ctx, loggers, executable, "--version")
```

Pass the executable and arguments separately. Avoid shell interpolation and
do not expose secrets in command logs. Set the child's directory and
environment explicitly rather than changing those of the whole test process.
For large output arrange consumers for both streams before waiting.

Use `supervisor.NewSupervisor` for restartable processes. Its factory must
create a fresh command for each run. Specify a restart delay, an attempt
policy and halting errors. On shutdown stop scheduling restarts, cancel
the child, wait for termination, then release output resources.

Test with a local helper process that can exit successfully, exit non-zero,
write both streams or block until cancelled. Verify cleanup on startup failure
and cancellation during the restart delay.

References: [subprocess](https://github.com/ARM-software/golang-utils/tree/master/utils/subprocess)
and [Go process execution](https://pkg.go.dev/os/exec).
