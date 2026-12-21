// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package fs

import (
	"github.com/ARM-software/golang-utils/utils/fetch"
)

type config struct{ follow bool }

// WithSymlinks permits following links only on an OS root which enforces containment.
func WithSymlinks(follow bool) fetch.FetchOption {
	return fetch.Option(func(c *config) error { c.follow = follow; return nil })
}
