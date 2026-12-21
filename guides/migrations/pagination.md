<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# Migrating pagination

`utils/collection/pagination` has its own module. Keep the existing Go import
path. Upgrade `collection` and `pagination` together so an older `collection`
does not also provide the `pagination` package:

```bash
go get github.com/ARM-software/golang-utils/utils/collection@latest github.com/ARM-software/golang-utils/utils/collection/pagination@latest
```

For tests, move fixture calls such as `pagination.GenerateMockPage()` to
`paginationtest.GenerateMockPage()` from `utils/collection/pagination/paginationtest`.
Import generated pagination mocks from `utils/collection/pagination/mocks`
instead of `utils/collection/mocks`. The shared `utils/mocks` path is unchanged.
Run `go mod tidy` after updating imports.
