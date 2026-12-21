// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package pagination

// Expose the conversions only to the external paginator tests.
var (
	ToDynamicPage   = toDynamicPage
	ToDynamicStream = toDynamicStream
)
