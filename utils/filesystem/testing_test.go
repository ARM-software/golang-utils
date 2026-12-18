// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package filesystem

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/platform"
)

func generateFixtureTree(t *testing.T, fs FS, dir string, modified time.Time) []string {
	t.Helper()
	var options []TestFileTreeOption
	if platform.IsWindows() {
		// Keep test2 and test3 for exclusion tests, but cap each tree at 64 files.
		options = []TestFileTreeOption{WithTestTreeDirectoryRange(3, 4), WithTestTreeFileRange(1, 4)}
	}
	return GenerateTestFileTreeWithOptions(t, fs, dir, "", false, modified, time.Now(), options...)
}

func TestGenerateTestFileTreeWithOptions(t *testing.T) {
	fs := NewTestFs(t, InMemoryFS)
	now := time.Now()
	tree := GenerateTestFileTreeWithOptions(t, fs, "tree", "", false, now, now,
		WithTestTreeDirectoryRange(2, 2), WithTestTreeFileRange(1, 4), WithTestTreeFileRange(3, 3))
	require.Len(t, tree, 2+4+12)
	for _, parent := range []string{"test1", "test2"} {
		for _, child := range []string{"test1", "test2"} {
			dir := FilePathJoin(fs, "tree", parent, child)
			require.Contains(t, tree, dir)
			for _, name := range []string{"test1.txt", "test2.txt", "test3.txt"} {
				require.Contains(t, tree, FilePathJoin(fs, dir, name))
			}
		}
	}
}

func TestRandomTreeBounds(t *testing.T) {
	fs := NewTestFs(t, InMemoryFS)
	now := time.Now()
	tree := GenerateTestFileTreeWithOptions(t, fs, "tree", "", false, now, now,
		WithTestTreeDirectoryRange(3, 4), WithTestTreeFileRange(1, 2))
	children := make(map[string]int)
	for _, path := range tree {
		children[FilePathDir(fs, path)]++
	}
	// The root and each first-level directory contain directories; leaves contain files.
	for dir, count := range children {
		if dir == "tree" || FilePathDir(fs, dir) == "tree" {
			require.GreaterOrEqual(t, count, 3, dir)
			require.LessOrEqual(t, count, 4, dir)
		} else {
			require.GreaterOrEqual(t, count, 1, dir)
			require.LessOrEqual(t, count, 2, dir)
		}
	}
	require.GreaterOrEqual(t, len(children), 1+3+9)
}
