// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/go-faker/faker/v4"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/platform"
	"github.com/ARM-software/golang-utils/utils/reflection"
)

// GeneralPurposeTestFileSystemTypes lists the backends used by tests that
// require the usual writable filesystem operations, without view-specific restrictions.
var GeneralPurposeTestFileSystemTypes = []FilesystemType{StandardFS, InMemoryFS, OsBasePathFS}

// GenerateTestFileTree creates two directory levels under testDir and returns the
// paths of the generated entries. Each parent has one to ten children, excluding
// optional links. basePath anchors link targets. fileModTime and fileAccessTime
// set the modification and access times of the generated entries.
// Use [GenerateTestFileTreeWithOptions] to bound the size of the fixture.
func GenerateTestFileTree(t *testing.T, fs FS, testDir, basePath string, withLinks bool, fileModTime time.Time, fileAccessTime time.Time) []string {
	t.Helper()
	return GenerateTestFileTreeWithOptions(t, fs, testDir, basePath, withLinks, fileModTime, fileAccessTime)
}

// GenerateTestFileTreeWithOptions returns the paths in a random tree under testDir.
// Each of the two directory levels and each leaf's file count are sampled independently.
// Counts default to 1 to 10 inclusive. Later options override earlier ones.
// Optional symbolic links are additional entries relative to basePath.
func GenerateTestFileTreeWithOptions(t *testing.T, fs FS, testDir, basePath string, withLinks bool, fileModTime, fileAccessTime time.Time, options ...TestFileTreeOption) []string {
	t.Helper()
	cfg := testFileTreeOptions{directories: treeRange{1, 10}, files: treeRange{1, 10}}
	for _, option := range options {
		require.NotNil(t, option)
		option(&cfg)
	}
	for _, bounds := range []treeRange{cfg.directories, cfg.files} {
		require.Positive(t, bounds.min)
		require.GreaterOrEqual(t, bounds.max, bounds.min)
	}
	err := fs.MkDir(testDir)
	require.NoError(t, err)

	var sLinks []string
	for i := range cfg.directories.sample(t) {
		c := fmt.Sprint("test", i+1)
		path := FilePathJoin(fs, testDir, c)

		err := fs.MkDir(path)
		require.NoError(t, err)

		for j := range cfg.directories.sample(t) {
			c := fmt.Sprint("test", j+1)
			path := FilePathJoin(fs, path, c)

			err := fs.MkDir(path)
			require.NoError(t, err)

			if withLinks {
				if len(sLinks) > 0 {
					c1 := fmt.Sprint("link", j+1)
					c2 := FilePathJoin(fs, path, c1)
					err = fs.Symlink(sLinks[0], c2)
					require.NoError(t, err)
					if len(sLinks) > 1 {
						sLinks = sLinks[1:]
					} else {
						sLinks = nil
					}
				}
			}
			for k := range cfg.files.sample(t) {
				c := fmt.Sprint("test", k+1, ".txt")
				finalPath := FilePathJoin(fs, path, c)

				// pick a couple of files to make symlinks (1 in 10)
				r, err := faker.RandomInt(1, 10, 1)
				require.NoError(t, err)
				if r[0] == 4 {
					fPath := FilePathJoin(fs, basePath, path, c)
					sLinks = append(sLinks, fPath)
				}

				s := fmt.Sprint("file ", i+1, j+1, k+1)
				err = fs.WriteFile(finalPath, []byte(s), 0755)
				require.NoError(t, err)
			}
		}
	}
	var tree []string
	err = fs.ListDirTree(testDir, &tree)
	require.NoError(t, err)

	// unifying timestamps
	err = collection.ForAll(tree, func(path string) error {
		return fs.Chtimes(path, fileAccessTime, fileModTime)
	})
	require.NoError(t, err)

	return tree
}

func NewTestFilesystem(t *testing.T, pathSeparator rune) FS {
	t.Helper()
	return NewVirtualFileSystemWithPathSeparator(afero.NewMemMapFs(), InMemoryFS, IdentityPathConverterFunc, pathSeparator)
}

func NewTestOSFilesystem(t *testing.T) FS {
	t.Helper()
	return NewVirtualFileSystemWithPathSeparator(afero.NewOsFs(), StandardFS, IdentityPathConverterFunc, platform.PathSeparator)
}

// NewTestFs returns a test filesystem of the requested type. Afero views use
// an in-memory source; the read-only view starts empty, and the regexp view
// matches all file names. Use the view constructors for custom fixtures.
func NewTestFs(t *testing.T, fsType FilesystemType) FS {
	t.Helper()

	switch fsType {
	case OsBasePathFS:
		tempDir := t.TempDir()
		currentDirectory, err := os.Getwd()
		require.NoError(t, err)
		basePath := determineTestFsBasePath(tempDir, currentDirectory)

		wrapped, err := newOsBasePathFSAdapter(basePath)
		require.NoError(t, err)

		fs := NewCloseableVirtualFileSystem(
			wrapped,
			OsBasePathFS,
			wrapped,
			fmt.Sprintf("os root `%v`", basePath),
			IdentityPathConverterFunc,
		)
		t.Cleanup(func() {
			require.NoError(t, fs.Close())
		})
		return fs
	case BasePathFS:
		const root = "root"
		source := NewInMemoryFileSystem()
		require.NoError(t, source.MkDir(root))
		fs, err := NewBasePathFs(source, root)
		require.NoError(t, err)
		return fs
	case ReadOnlyFS:
		fs, err := NewReadOnlyFs(NewInMemoryFileSystem())
		require.NoError(t, err)
		return fs
	case RegexpFS:
		fs, err := NewRegexpFs(NewInMemoryFileSystem(), regexp.MustCompile(`(?s).*`))
		require.NoError(t, err)
		return fs
	case PermissionDeniedFS:
		return NewTestPermissionDeniedFS(t)
	default:
		return NewFs(fsType)
	}
}

func determineTestFsBasePath(paths ...string) string {
	if len(paths) == 0 {
		return string(filepath.Separator)
	}

	commonPath := filepath.Clean(paths[0])
	for i := 1; i < len(paths); i++ {
		targetPath := filepath.Clean(paths[i])
		for !PathContains(commonPath, targetPath) {
			parentPath := filepath.Dir(commonPath)
			if parentPath == commonPath {
				return commonPath
			}
			commonPath = parentPath
		}
	}

	return commonPath
}

type permissionDeniedOpenFs struct {
	afero.Fs
	blocked string
}

func (fs *permissionDeniedOpenFs) Open(name string) (afero.File, error) {
	if fs.isBlocked(name) {
		return nil, &os.PathError{Op: "open", Path: name, Err: os.ErrPermission}
	}
	return fs.Fs.Open(name)
}

func (fs *permissionDeniedOpenFs) Stat(name string) (os.FileInfo, error) {
	if fs.isBlocked(name) {
		return nil, &os.PathError{Op: "stat", Path: name, Err: os.ErrPermission}
	}
	return fs.Fs.Stat(name)
}

func (fs *permissionDeniedOpenFs) isBlocked(name string) bool {
	if reflection.IsEmpty(fs.blocked) {
		return false
	}
	return name == fs.blocked || strings.HasPrefix(name, fs.blocked+"/") || strings.HasPrefix(name, fs.blocked+`\`)
}

type TestPermissionDeniedFS struct {
	FS
	wrapped *permissionDeniedOpenFs
}

// NewTestPermissionDeniedFS returns an in-memory test filesystem that can be
// configured to fail with a permission error for a chosen path and its
// descendants.
func NewTestPermissionDeniedFS(t *testing.T) *TestPermissionDeniedFS {
	t.Helper()
	wrapped := &permissionDeniedOpenFs{Fs: afero.NewMemMapFs()}
	return &TestPermissionDeniedFS{
		FS:      NewVirtualFileSystemWithPathSeparator(wrapped, InMemoryFS, IdentityPathConverterFunc, platform.PathSeparator),
		wrapped: wrapped,
	}
}

func (fs *TestPermissionDeniedFS) DenyPath(path string) {
	fs.wrapped.blocked = path
}
