// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package filesystemtest

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/filesystem"
	"github.com/ARM-software/golang-utils/utils/filesystem/internal/testtree"
)

// GenerateTestFileTree generates two directory levels under dir and returns
// the paths of all created entries. Each parent has one to ten children by
// default. Optional symbolic links are additional entries anchored at base.
// Later options override earlier ones.
func GenerateTestFileTree(t *testing.T, fs filesystem.FS, dir, base string, links bool, modified, accessed time.Time, options ...TestFileTreeOption) []string {
	t.Helper()
	tree, err := testtree.Generate(fs, filesystem.FilePathJoin, dir, base, links, modified, accessed, treeOptions(t, options))
	require.NoError(t, err)
	return tree
}

// NewTestFs returns a fixture of the requested type and registers its cleanup.
func NewTestFs(t *testing.T, kind filesystem.FilesystemType) filesystem.FS {
	t.Helper()
	return filesystem.NewTestFs(t, kind)
}

// NewTestFilesystem returns an in-memory filesystem with the given separator.
func NewTestFilesystem(t *testing.T, separator rune) filesystem.FS {
	t.Helper()
	return filesystem.NewTestFilesystem(t, separator)
}

// NewTestOSFilesystem returns a filesystem backed by the host OS.
func NewTestOSFilesystem(t *testing.T) filesystem.FS {
	t.Helper()
	return filesystem.NewTestOSFilesystem(t)
}

// NewTestPermissionDeniedFS returns a fixture with configurable access failures.
func NewTestPermissionDeniedFS(t *testing.T) *filesystem.TestPermissionDeniedFS {
	t.Helper()
	return filesystem.NewTestPermissionDeniedFS(t)
}
