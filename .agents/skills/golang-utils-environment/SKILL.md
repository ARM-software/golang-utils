---
name: golang-utils-environment
description: Read and expand environment variables, handle optional dotenv files and build isolated child environments using utils/environment.
metadata:
  scope: repo
  references: >-
    [environment implementation](https://github.com/ARM-software/golang-utils/blob/master/utils/environment/current.go)
    and [godotenv](https://github.com/joho/godotenv).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Separate lookup from expansion

Create `environment.NewCurrentEnvironment()` at the application boundary.
Accept `environment.IEnvironment` in code that needs the current user,
filesystem or variable lookup. Use `GetEnvironmentVariable` for literal
input and `GetExpandedEnvironmentVariable` only when references should be
interpreted. Check the error before calling `GetValue`.

`GetEnvironmentVariables` calls `godotenv.Load` only when filenames are
supplied. This can change the process environment and loading errors are
ignored. Validate mandatory configuration files separately. Use
`config.LoadUsing` for structured configuration instead of scattering
lookups throughout a package.

For a child process build values explicitly:

```go
vars := environment.ParseEnvironmentVariables("REGION=west", "MODE=test")
expanded := environment.ExpandEnvironmentVariables(false, vars...)
```

Decide whether to inherit other variables. Do not log the complete
environment. Test unset, present-but-empty, embedded `=` and expansion
cases. Use `t.Setenv` only in non-parallel tests; inject an environment
double for concurrent tests.

References: [environment implementation](https://github.com/ARM-software/golang-utils/blob/master/utils/environment/current.go)
and [godotenv](https://github.com/joho/godotenv).
