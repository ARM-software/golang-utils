// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package filesystem

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/filesystem/internal/testtree"
	"github.com/ARM-software/golang-utils/utils/platform"
)

// In-package tests cannot import filesystemtest because it imports filesystem.
func generateFixtureTree(t *testing.T, fs FS, dir string, modified time.Time) []string {
	t.Helper()
	bounds := testtree.DefaultBounds()
	if platform.IsWindows() {
		// Keep test2 and test3 for exclusion tests, but cap each tree at 64 files.
		bounds.Directories = testtree.Range{Min: 3, Max: 4}
		bounds.Files = testtree.Range{Min: 1, Max: 4}
	}
	tree, err := testtree.Generate(fs, FilePathJoin, dir, "", false, modified, time.Now(), bounds)
	require.NoError(t, err)
	return tree
}
