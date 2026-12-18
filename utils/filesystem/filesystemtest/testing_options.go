// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package filesystemtest

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/filesystem/internal/testtree"
)

func treeOptions(t *testing.T, options []TestFileTreeOption) testtree.Bounds {
	t.Helper()
	cfg := testtree.DefaultBounds()
	collection.ForEach(options, func(option TestFileTreeOption) {
		require.NotNil(t, option)
		option(&cfg)
	})
	collection.ForEachValues(func(bounds testtree.Range) {
		require.Positive(t, bounds.Min)
		require.GreaterOrEqual(t, bounds.Max, bounds.Min)
	}, cfg.Directories, cfg.Files)
	return cfg
}

// TestFileTreeOption configures [GenerateTestFileTree].
type TestFileTreeOption func(*testtree.Bounds)

// WithTestTreeDirectoryRange sets the inclusive number of child directories
// per parent at both directory levels. The bounds must satisfy 1 <= lower <= upper.
func WithTestTreeDirectoryRange(lower, upper int) TestFileTreeOption {
	return func(o *testtree.Bounds) { o.Directories = testtree.Range{Min: lower, Max: upper} }
}

// WithTestTreeFileRange sets the inclusive number of regular files in each
// leaf directory. The bounds must satisfy 1 <= lower <= upper.
func WithTestTreeFileRange(lower, upper int) TestFileTreeOption {
	return func(o *testtree.Bounds) { o.Files = testtree.Range{Min: lower, Max: upper} }
}
