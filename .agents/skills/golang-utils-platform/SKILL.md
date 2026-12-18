---
name: golang-utils-platform
description: Implement portable Go behaviour for OS differences, user lookup, home directories, privilege checks and environment expansion with utils/platform.
metadata:
  scope: repo
  references: >-
    [platform helpers](https://github.com/ARM-software/golang-utils/tree/master/utils/platform)
    and [Go build constraints](https://pkg.go.dev/go/build#hdr-Build_Constraints).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Isolate host-specific behaviour

Determine whether the behaviour belongs to the host or the supplied
filesystem. Use `platform.PathListSeparator` for a host search path;
`filesystem.FilePathJoin` follows a supplied filesystem. A slash-separated
archive or URL path does not inherit the host's separator.

Use `platform.GetCurrentUser`, `GetUser` and `GetHomeDirectory` rather than
constructing home paths from account names. Plan for service accounts and
missing user databases. Prefer `ExpandParameter` or the explicit Unix or
Windows variant when the input format specifies expansion syntax.

Keep OS-specific calls behind the existing package boundary and follow the
neighbouring build constraints. Check the actual operation's error instead
of assuming an administrator check guarantees access. Do not elevate merely
to make a failing test pass.

Exercise both separator styles, spaces, drive roots and non-ASCII names.
Use native runners for OS behaviour. Cross-compiling with `go test -c`
checks compilation only; place the binary outside the source tree.

References: [platform helpers](https://github.com/ARM-software/golang-utils/tree/master/utils/platform)
and [Go build constraints](https://pkg.go.dev/go/build#hdr-Build_Constraints).
