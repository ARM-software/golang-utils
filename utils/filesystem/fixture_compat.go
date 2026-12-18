// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/afero"

	"github.com/ARM-software/golang-utils/utils/filesystem/internal/testtree"
	"github.com/ARM-software/golang-utils/utils/platform"
	"github.com/ARM-software/golang-utils/utils/reflection"
)

// Accept the methods used by existing callers without importing testing.
type fixtureReporter interface {
	Helper()
	Fatalf(string, ...any)
}

type fixtureOwner interface {
	fixtureReporter
	TempDir() string
	Cleanup(func())
}

func checkFixture(t fixtureReporter, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("filesystem fixture: %v", err)
	}
}

// GeneralPurposeTestFileSystemTypes lists the backends used by tests that
// require the usual writable filesystem operations, without view-specific restrictions.
var GeneralPurposeTestFileSystemTypes = []FilesystemType{StandardFS, InMemoryFS, OsBasePathFS}

// GenerateTestFileTree creates two directory levels under testDir and returns the
// paths of the generated entries. Each parent has one to ten children, excluding
// optional links. basePath anchors link targets. fileModTime and fileAccessTime
// set the modification and access times of the generated entries.
//
// Deprecated: Use filesystemtest.GenerateTestFileTree.
func GenerateTestFileTree[T fixtureReporter](t T, fs FS, testDir, basePath string, withLinks bool, fileModTime time.Time, fileAccessTime time.Time) []string {
	t.Helper()
	tree, err := testtree.Generate(fs, FilePathJoin, testDir, basePath, withLinks, fileModTime, fileAccessTime, testtree.DefaultBounds())
	checkFixture(t, err)
	return tree
}

func NewTestFilesystem[T interface{ Helper() }](t T, pathSeparator rune) FS {
	t.Helper()
	return NewVirtualFileSystemWithPathSeparator(afero.NewMemMapFs(), InMemoryFS, IdentityPathConverterFunc, pathSeparator)
}

func NewTestOSFilesystem[T interface{ Helper() }](t T) FS {
	t.Helper()
	return NewVirtualFileSystemWithPathSeparator(afero.NewOsFs(), StandardFS, IdentityPathConverterFunc, platform.PathSeparator)
}

// NewTestFs returns a test filesystem of the requested type. Afero views use
// an in-memory source; the read-only view starts empty, and the regexp view
// matches all file names. Use the view constructors for custom fixtures.
func NewTestFs[T fixtureOwner](t T, fsType FilesystemType) FS {
	t.Helper()

	switch fsType {
	case OsBasePathFS:
		tempDir := t.TempDir()
		currentDirectory, err := os.Getwd()
		checkFixture(t, err)
		basePath := determineTestFsBasePath(tempDir, currentDirectory)

		wrapped, err := newOsBasePathFSAdapter(basePath)
		checkFixture(t, err)

		fs := NewCloseableVirtualFileSystem(
			wrapped,
			OsBasePathFS,
			wrapped,
			fmt.Sprintf("os root `%v`", basePath),
			IdentityPathConverterFunc,
		)
		t.Cleanup(func() {
			checkFixture(t, fs.Close())
		})
		return fs
	case BasePathFS:
		const root = "root"
		source := NewInMemoryFileSystem()
		checkFixture(t, source.MkDir(root))
		fs, err := NewBasePathFs(source, root)
		checkFixture(t, err)
		return fs
	case ReadOnlyFS:
		fs, err := NewReadOnlyFs(NewInMemoryFileSystem())
		checkFixture(t, err)
		return fs
	case RegexpFS:
		fs, err := NewRegexpFs(NewInMemoryFileSystem(), regexp.MustCompile(`(?s).*`))
		checkFixture(t, err)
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
func NewTestPermissionDeniedFS[T interface{ Helper() }](t T) *TestPermissionDeniedFS {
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
