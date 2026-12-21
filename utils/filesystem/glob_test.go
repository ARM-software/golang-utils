// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package filesystem

import (
	"os"
	"testing"

	doublestarv3 "github.com/bmatcuk/doublestar/v3"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
)

// Check both directions: existing implementations still satisfy FS, and
// callers can still pass an FS to doublestar v3's GlobOS.
type legacyGlobFS struct{ FS }

func (f legacyGlobFS) Open(name string) (doublestarv3.File, error) {
	return f.GenericOpen(name)
}

var (
	_ FS              = legacyGlobFS{}
	_ doublestarv3.OS = (FS)(nil)
)

func TestLegacyOpen(t *testing.T) {
	fs := NewInMemoryFileSystem()
	require.NoError(t, fs.MkDir("dir"))
	require.NoError(t, fs.Touch(FilePathJoin(fs, "dir", "item.txt")))

	var legacy doublestarv3.OS = fs
	dir, err := legacy.Open("dir")
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, dir.Close()) })
	entries, err := dir.Readdir(-1)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "item.txt", entries[0].Name())
}

func TestGlob(t *testing.T) {
	collection.ForEach(GeneralPurposeTestFileSystemTypes, func(kind FilesystemType) {
		t.Run(kind.String(), func(t *testing.T) {
			fs := NewTestFs(t, kind)
			root := t.TempDir()
			nested := FilePathJoin(fs, root, "sub dir")
			require.NoError(t, fs.MkDirAll(nested, 0o755))
			top := FilePathJoin(fs, root, "top.txt")
			child := FilePathJoin(fs, nested, "child.txt")
			require.NoError(t, fs.Touch(top))
			require.NoError(t, fs.Touch(child))

			for _, tc := range []struct {
				pattern string
				want    []string
			}{
				{top, []string{top}},
				{FilePathJoin(fs, root, "*.txt"), []string{top}},
				{FilePathJoin(fs, root, "**", "*.txt"), []string{top, child}},
				{FilePathJoin(fs, root, "**"), []string{top, nested, child}},
				{FilePathJoin(fs, root, "missing*"), nil},
				{"", nil},
			} {
				got, err := fs.Glob(tc.pattern)
				require.NoError(t, err, tc.pattern)
				assert.ElementsMatch(t, tc.want, got, tc.pattern)
			}
			_, err := fs.Glob(FilePathJoin(fs, root, "["))
			errortest.AssertError(t, err, commonerrors.ErrInvalid)
		})
	})
}

func TestGlobRelativeVirtualPaths(t *testing.T) {
	fs := NewInMemoryFileSystem()
	require.NoError(t, fs.MkDirAll("virtual", 0o755))
	file := FilePathJoin(fs, "virtual", "only.txt")
	require.NoError(t, fs.Touch(file))
	got, err := fs.Glob("virtual/**/*.txt")
	require.NoError(t, err)
	assert.Equal(t, []string{file}, got)
	got, err = fs.Glob("**/*.txt")
	require.NoError(t, err)
	assert.Equal(t, []string{file}, got)

	// A missing extension must not stop the search for later extensions.
	got, err = fs.FindAll("virtual", ".missing", ".txt")
	require.NoError(t, err)
	assert.Equal(t, []string{file}, got)
}

func TestGlobBlankPattern(t *testing.T) {
	// Seed the backend directly because Touch already rejects blank paths.
	backend := afero.NewMemMapFs()
	require.NoError(t, afero.WriteFile(backend, "   ", nil, 0o600))
	fs := NewVirtualFileSystem(backend, InMemoryFS, IdentityPathConverterFunc)
	got, err := fs.Glob("   ")
	require.NoError(t, err)
	assert.Empty(t, got)

	name := " report.txt"
	require.NoError(t, fs.Touch(name))
	got, err = fs.Glob(" *.txt")
	require.NoError(t, err)
	assert.Equal(t, []string{name}, got)
}

func TestGlobEmbeddedPaths(t *testing.T) {
	fs, err := NewEmbedFileSystem(&testContent)
	require.NoError(t, err)
	got, err := fs.Glob("testdata/embed/**/*.txt")
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"testdata/embed/test.txt", "testdata/embed/level1/test.txt"}, got)
}

func TestGlobDirectorySymlink(t *testing.T) {
	fs := NewStandardFileSystem()
	root, target := t.TempDir(), t.TempDir()
	link := FilePathJoin(fs, root, "link")
	require.NoError(t, fs.Touch(FilePathJoin(fs, target, "item.txt")))
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("directory symlinks unavailable: %v", err)
	}
	got, err := fs.Glob(FilePathJoin(fs, root, "**", "*.txt"))
	require.NoError(t, err)
	assert.Equal(t, []string{FilePathJoin(fs, link, "item.txt")}, got)

	dangling := FilePathJoin(fs, root, "dangling")
	require.NoError(t, os.Symlink(FilePathJoin(fs, target, "missing"), dangling))
	got, err = fs.Glob(dangling)
	require.NoError(t, err)
	assert.Equal(t, []string{dangling}, got)
}
