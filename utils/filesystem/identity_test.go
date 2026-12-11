// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package filesystem

import (
	"context"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSameFile(t *testing.T) {
	for _, fsType := range GeneralPurposeTestFileSystemTypes {
		t.Run(fsType.String(), func(t *testing.T) {
			fs := NewTestFs(t, fsType)
			base := createWalkUpTestRoot(t, fs, "file-identity")
			path := FilePathJoin(fs, base, "file")
			otherPath := FilePathJoin(fs, base, "other")
			require.NoError(t, fs.WriteFile(path, []byte("same contents"), 0o644))
			require.NoError(t, fs.WriteFile(otherPath, []byte("same contents"), 0o644))
			first, err := fs.GenericOpen(path)
			require.NoError(t, err)
			defer func() { require.NoError(t, first.Close()) }()
			second, err := fs.GenericOpen(path)
			require.NoError(t, err)
			defer func() { require.NoError(t, second.Close()) }()

			info, err := fs.Stat(path)
			require.NoError(t, err)
			other, err := fs.Stat(otherPath)
			require.NoError(t, err)
			assert.True(t, SameFile(first, second))
			assert.True(t, SameFile(first, info))
			assert.True(t, SameFile(info, second))
			assert.False(t, SameFile(first, other))
			assert.False(t, SameFile(info, nil))
		})
	}
}

func TestFilesystemEqual(t *testing.T) {
	standard := NewStandardFileSystem()
	assert.True(t, standard.Equal(NewStandardFileSystem()))
	assert.False(t, standard.Equal(nil))

	backend := afero.NewMemMapFs()
	memory := NewVirtualFileSystem(backend, InMemoryFS, IdentityPathConverterFunc)
	sharedMemory := NewVirtualFileSystem(backend, InMemoryFS, IdentityPathConverterFunc)
	assert.True(t, memory.Equal(memory)) //nolint:gocritic // Exercise equality with the same filesystem handle.
	assert.True(t, memory.Equal(sharedMemory))
	assert.False(t, memory.Equal(NewInMemoryFileSystem()))
	assert.False(t, standard.Equal(memory))

	root := t.TempDir()
	first, err := NewOsBasePathFs(root)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, first.Close()) })
	sameRoot, err := NewOsBasePathFs(root)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sameRoot.Close()) })
	differentRoot, err := NewOsBasePathFs(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, differentRoot.Close()) })

	assert.True(t, first.Equal(sameRoot))
	assert.False(t, first.Equal(differentRoot))
	assert.False(t, first.Equal(standard))
}

func TestTransferBetweenEquivalentFilesystems(t *testing.T) {
	for name, transfer := range map[string]func(context.Context, FS, string, FS, string) error{
		"copy": CopyBetweenFS,
		"move": MoveBetweenFS,
	} {
		t.Run(name, func(t *testing.T) {
			source := NewStandardFileSystem()
			destination := NewStandardFileSystem()
			path := FilePathJoin(source, t.TempDir(), "file")
			content := []byte("original contents")
			require.NoError(t, source.WriteFile(path, content, 0o644))

			require.NoError(t, transfer(t.Context(), source, path, destination, path))
			actual, err := source.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, content, actual)
		})
	}
}
