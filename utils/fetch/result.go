// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package fetch

import (
	"io"
)

// Source describes the resolved file. URLs omit credentials, queries and fragments.
type Source struct{ Path, URL, Repository, Commit string }

// Result transfers ownership of Content to the caller. Read through EOF to
// verify size and digest, then close even if a read failed. Closing does not verify.
type Result struct {
	Content io.ReadCloser
	Source  *Source
}
