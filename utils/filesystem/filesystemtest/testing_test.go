// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package filesystemtest

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/filesystem"
)

func TestGenerateTestFileTree(t *testing.T) {
	fs := NewTestFs(t, filesystem.InMemoryFS)
	now := time.Now()
	tree := GenerateTestFileTree(t, fs, "tree", "", false, now, now,
		WithTestTreeDirectoryRange(2, 2), WithTestTreeFileRange(1, 4), WithTestTreeFileRange(3, 3))
	require.Len(t, tree, 2+4+12)
	dirs := []string{"test1", "test2"}
	collection.ForEach(dirs, func(parent string) {
		collection.ForEach(dirs, func(child string) {
			dir := filesystem.FilePathJoin(fs, "tree", parent, child)
			require.Contains(t, tree, dir)
			collection.ForEachValues(func(name string) {
				require.Contains(t, tree, filesystem.FilePathJoin(fs, dir, name))
			}, "test1.txt", "test2.txt", "test3.txt")
		})
	})
}

func TestRandomTreeBounds(t *testing.T) {
	fs := NewTestFs(t, filesystem.InMemoryFS)
	now := time.Now()
	tree := GenerateTestFileTree(t, fs, "tree", "", false, now, now,
		WithTestTreeDirectoryRange(3, 4), WithTestTreeFileRange(1, 2))
	children := collection.GroupBy(tree, func(path string) string { return filesystem.FilePathDir(fs, path) })
	// The root and each first-level directory contain directories; leaves contain files.
	for dir, entries := range children {
		count := len(entries)
		if dir == "tree" || filesystem.FilePathDir(fs, dir) == "tree" {
			require.GreaterOrEqual(t, count, 3, dir)
			require.LessOrEqual(t, count, 4, dir)
		} else {
			require.GreaterOrEqual(t, count, 1, dir)
			require.LessOrEqual(t, count, 2, dir)
		}
	}
	require.GreaterOrEqual(t, len(children), 1+3+9)
}
