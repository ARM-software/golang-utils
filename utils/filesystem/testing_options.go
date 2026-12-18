// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package filesystem

import (
	"testing"

	"github.com/go-faker/faker/v4"
	"github.com/stretchr/testify/require"
)

type treeRange struct{ min, max int }

func (r treeRange) sample(t *testing.T) int {
	t.Helper()
	values, err := faker.RandomInt(r.min, r.max, 1)
	require.NoError(t, err)
	return values[0]
}

type testFileTreeOptions struct {
	directories, files treeRange
}

// TestFileTreeOption configures [GenerateTestFileTreeWithOptions].
type TestFileTreeOption func(*testFileTreeOptions)

// WithTestTreeDirectoryRange sets the inclusive number of child directories
// per parent at both directory levels. The bounds must satisfy 1 <= lower <= upper.
func WithTestTreeDirectoryRange(lower, upper int) TestFileTreeOption {
	return func(o *testFileTreeOptions) { o.directories = treeRange{lower, upper} }
}

// WithTestTreeFileRange sets the inclusive number of regular files in each
// leaf directory. The bounds must satisfy 1 <= lower <= upper.
func WithTestTreeFileRange(lower, upper int) TestFileTreeOption {
	return func(o *testFileTreeOptions) { o.files = treeRange{lower, upper} }
}
