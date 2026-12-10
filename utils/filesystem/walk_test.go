// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package filesystem

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
)

func TestWalkWithOptionsFollowsSymlinks(t *testing.T) {
	fs := NewStandardFileSystem()
	root, target := t.TempDir(), t.TempDir()
	linked := FilePathJoin(fs, root, "linked")
	linkedFile := FilePathJoin(fs, root, "linked-file")
	alias := FilePathJoin(fs, root, "alias")
	pruned := FilePathJoin(fs, root, "pruned")
	excluded := FilePathJoin(fs, target, "node_modules")
	require.NoError(t, fs.MkDirAll(excluded, 0o755))
	require.NoError(t, fs.WriteFile(FilePathJoin(fs, excluded, "hidden"), []byte("excluded"), 0o644))
	require.NoError(t, fs.WriteFile(FilePathJoin(fs, target, "visible"), []byte("included"), 0o644))
	require.NoError(t, fs.WriteFile(FilePathJoin(fs, root, "ignored"), []byte("excluded"), 0o644))
	skipIfLinksNotSupported(t, fs.Symlink(target, linked))
	require.NoError(t, fs.Symlink(FilePathJoin(fs, target, "visible"), linkedFile))
	require.NoError(t, fs.Symlink(target, alias))
	require.NoError(t, fs.Symlink(target, pruned))
	require.NoError(t, fs.Symlink(target, FilePathJoin(fs, target, "cycle")))

	var visited []string
	err := fs.WalkWithOptions(t.Context(), root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		visited = append(visited, path)
		assert.False(t, IsSymLink(info))
		if path == linkedFile {
			assert.True(t, IsRegularFile(info))
		}
		if path == pruned {
			return filepath.SkipDir
		}
		return nil
	}, FollowSymlinks(), WithExclusionPattern(`^node_modules$`), WithExclusionPattern(`^ignored$`))
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{
		root, linked, FilePathJoin(fs, linked, "visible"),
		alias, FilePathJoin(fs, alias, "visible"), linkedFile, pruned,
	}, visited)
}

func TestWalkWithOptionsStopsWhenFilesystemCloses(t *testing.T) {
	fs, err := NewOsBasePathFs(t.TempDir())
	require.NoError(t, err)
	defer func() { _ = fs.Close() }()
	require.NoError(t, fs.WriteFile("first", []byte("one"), 0o644))
	require.NoError(t, fs.WriteFile("second", []byte("two"), 0o644))

	var visits int
	err = fs.WalkWithOptions(t.Context(), ".", func(_ string, info os.FileInfo, _ error) error {
		visits++
		if IsRegularFile(info) {
			return fs.Close()
		}
		return nil
	})
	errortest.RequireError(t, err, commonerrors.ErrCondition)
	assert.Equal(t, 2, visits)
}
