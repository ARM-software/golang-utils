// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package git

import "io"

var _ ICloneConfig = (*GitActionConfig)(nil)

// CloneOptions configures progress and optional path filtering for CloneWithOptions.
type CloneOptions struct {
	// Progress receives Git sideband progress when supported by the remote.
	Progress io.Writer

	pathFilter *func(string) bool
}

// WithPathFilter includes regular files for which filter returns true.
// The filter receives slash-separated paths relative to the repository root.
func WithPathFilter(filter func(string) bool) CloneOptions {
	return CloneOptions{pathFilter: &filter}
}
