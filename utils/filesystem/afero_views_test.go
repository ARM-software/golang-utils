// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package filesystem

import (
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
)

func TestBasePathNonNativeSeparator(t *testing.T) {
	separator := '\\'
	if os.PathSeparator == separator {
		separator = '/'
	}
	source := NewTestFilesystem(t, separator)
	require.NoError(t, source.MkDir("workspace"))
	require.NoError(t, source.Touch("outside.txt"))
	view, err := NewBasePathFs(source, "workspace")
	require.NoError(t, err)
	assert.Equal(t, separator, view.PathSeparator())
	require.NoError(t, view.WriteFile("note.txt", []byte("inside"), 0o600))
	data, err := source.ReadFile(FilePathJoin(source, "workspace", "note.txt"))
	require.NoError(t, err)
	assert.Equal(t, "inside", string(data))

	file, err := view.GenericOpen("note.txt")
	require.NoError(t, err)
	assert.Equal(t, "note.txt", file.Name())
	require.NoError(t, file.Close())

	escape := FilePathFromSlash(view, "../outside.txt")
	_, err = view.Stat(escape)
	errortest.AssertError(t, err, commonerrors.ErrNotFound)
	backend := view.(*VFS).vfs
	assert.Error(t, backend.Rename("note.txt", escape))
	assert.Error(t, backend.Rename(escape, "note.txt"))
	assert.Error(t, backend.RemoveAll(escape))
	assert.True(t, source.Exists("outside.txt"))
	require.NoError(t, backend.Rename("note.txt", "moved.txt"))
	assert.True(t, source.Exists(FilePathJoin(source, "workspace", "moved.txt")))
}

func TestBasePathEmbeddedGlob(t *testing.T) {
	source, err := NewEmbedFileSystem(&testContent)
	require.NoError(t, err)
	view, err := NewBasePathFs(source, "testdata/embed")
	require.NoError(t, err)
	got, err := view.Glob("level1/*.txt")
	require.NoError(t, err)
	assert.Equal(t, []string{"level1/test.txt"}, got)
	assert.Error(t, view.Touch("new.txt"))
}

func TestAferoViews(t *testing.T) {
	source := NewInMemoryFileSystem()
	require.NoError(t, source.MkDir("workspace"))
	require.NoError(t, source.MkDir(FilePathJoin(source, "workspace", "nested")))
	require.NoError(t, source.Touch(FilePathJoin(source, "workspace", "note.txt")))
	require.NoError(t, source.Touch(FilePathJoin(source, "workspace", "note.bin")))
	require.NoError(t, source.Touch("outside.txt"))

	rooted, err := NewBasePathFs(source, "workspace")
	require.NoError(t, err)
	require.Equal(t, BasePathFS, rooted.GetType())
	require.True(t, rooted.Exists("note.txt"))
	require.False(t, rooted.Exists(FilePathJoin(source, "..", "outside.txt")))

	tempDir, err := rooted.TempDirInTempDir("scratch-")
	require.NoError(t, err)
	require.NoError(t, rooted.Rm(tempDir))
	tempFile, err := rooted.TempFileInTempDir("scratch-*.txt")
	require.NoError(t, err)
	require.True(t, rooted.Exists(tempFile.Name()))
	require.NoError(t, tempFile.Close())
	require.NoError(t, rooted.Rm(tempFile.Name()))

	filtered, err := NewRegexpFs(rooted, regexp.MustCompile(`\.txt$`))
	require.NoError(t, err)
	require.Equal(t, RegexpFS, filtered.GetType())
	require.False(t, filtered.Exists("note.bin"))
	entries, err := filtered.Ls(".")
	require.NoError(t, err)
	require.ElementsMatch(t, []string{"nested", "note.txt"}, entries)

	dir, err := filtered.OpenFile(".", os.O_RDONLY, 0)
	require.NoError(t, err)
	names, err := dir.Readdirnames(-1)
	require.NoError(t, err)
	require.ElementsMatch(t, entries, names)
	require.NoError(t, dir.Close())

	readOnly, err := NewReadOnlyFs(filtered)
	require.NoError(t, err)
	require.Equal(t, ReadOnlyFS, readOnly.GetType())
	require.True(t, readOnly.Exists("note.txt"))
	require.False(t, readOnly.Exists("note.bin"))
	_, err = readOnly.CreateFile("new.txt")
	require.Error(t, err)
	require.False(t, source.Exists(FilePathJoin(source, "workspace", "new.txt")))
}

func TestAferoViewsFromNewTestFs(t *testing.T) {
	for _, fsType := range []FilesystemType{BasePathFS, ReadOnlyFS, RegexpFS} {
		t.Run(fsType.String(), func(t *testing.T) {
			require.Contains(t, FileSystemTypes, fsType)
			require.True(t, fsType.IsAFilesystemType())
			parsed, err := FilesystemTypeString(fsType.String())
			require.NoError(t, err)
			require.Equal(t, fsType, parsed)
			require.Equal(t, fsType, NewTestFs(t, fsType).GetType())
		})
	}
}

func TestAferoViewSharesCloseableResource(t *testing.T) {
	source, err := NewOsBasePathFs(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, source.Close()) })

	view, err := NewReadOnlyFs(source)
	require.NoError(t, err)
	_, err = view.Stat(".")
	require.NoError(t, err)

	require.NoError(t, source.Close())
	_, err = view.Stat(".")
	require.ErrorIs(t, err, commonerrors.ErrCondition)
}
