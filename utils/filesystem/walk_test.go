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

func TestWalkWithOptionsLimits(t *testing.T) {
	defaults := WithWalkOptions()
	require.NotNil(t, defaults.Limits)
	assert.False(t, defaults.Limits.Apply())

	fs := NewInMemoryFileSystem()
	const root = "root"
	subdirectory := FilePathJoin(fs, root, "subdirectory")
	deeper := FilePathJoin(fs, subdirectory, "deeper")
	topFile := FilePathJoin(fs, root, "top.txt")
	nestedFile := FilePathJoin(fs, subdirectory, "nested.txt")
	deepFile := FilePathJoin(fs, deeper, "deep.txt")
	require.NoError(t, fs.MkDirAll(deeper, 0o755))
	for _, path := range []string{topFile, nestedFile, deepFile} {
		require.NoError(t, fs.WriteFile(path, []byte("fixture"), 0o644))
	}
	allPaths := []string{root, topFile, subdirectory, nestedFile, deeper, deepFile}

	for _, test := range []struct {
		name    string
		options []WalkOption
		want    []string
	}{
		{"disabled limits", []WalkOption{WithLimits(NoLimits())}, allPaths},
		{"root only", []WalkOption{WithLimits(&Limits{Recursive: true})}, []string{root}},
		{"maximum depth", []WalkOption{WithLimits(&Limits{MaxDepth: 2, MaxFileCount: 2, Recursive: true})}, []string{root, topFile, subdirectory, nestedFile, deeper}},
		{"non-recursive", []WalkOption{WithLimits(&Limits{MaxDepth: -1, MaxFileCount: 1})}, []string{root, topFile, subdirectory}},
		{"exact file count", []WalkOption{WithLimits(&Limits{MaxDepth: -1, MaxFileCount: 3, Recursive: true})}, allPaths},
		{"exclusions do not count", []WalkOption{
			WithLimits(&Limits{MaxDepth: -1, MaxFileCount: 1, Recursive: true}),
			WithExclusionPattern(`^subdirectory$`),
		}, []string{root, topFile}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var visited []string
			err := fs.WalkWithOptions(t.Context(), root, func(path string, _ os.FileInfo, err error) error {
				if err == nil {
					visited = append(visited, path)
				}
				return err
			}, test.options...)
			require.NoError(t, err)
			assert.ElementsMatch(t, test.want, visited)
		})
	}

	t.Run("file count exceeded", func(t *testing.T) {
		var filesVisited int
		err := fs.WalkWithOptions(t.Context(), root, func(_ string, info os.FileInfo, err error) error {
			if IsRegularFile(info) {
				filesVisited++
			}
			return err
		}, WithLimits(&Limits{MaxDepth: -1, MaxFileCount: 1, Recursive: true}))
		errortest.RequireError(t, err, commonerrors.ErrTooLarge)
		assert.Equal(t, 1, filesVisited)
	})
}
