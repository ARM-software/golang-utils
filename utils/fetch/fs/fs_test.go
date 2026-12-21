// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package fs_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	"github.com/ARM-software/golang-utils/utils/fetch"
	fetchfs "github.com/ARM-software/golang-utils/utils/fetch/fs"
	"github.com/ARM-software/golang-utils/utils/field"
	"github.com/ARM-software/golang-utils/utils/filesystem"
	"github.com/ARM-software/golang-utils/utils/filesystem/filesystemtest"
)

func ExampleNew() {
	root := filesystem.NewInMemoryFileSystem()
	if err := root.WriteFile("note.txt", []byte("hello"), 0600); err != nil {
		fmt.Println(err)
		return
	}
	files, err := fetchfs.New(root, fetch.WithMaxBytes(5))
	if err != nil {
		fmt.Println(err)
		return
	}
	data, source, err := fetch.FetchBytes(context.Background(), files, fetch.File("note.txt"))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%s: %s\n", source.Path, data)
	// Output: note.txt: hello
}

func TestFile(t *testing.T) {
	root := filesystemtest.NewTestFs(t, filesystem.InMemoryFS)
	filesystemtest.GenerateTestFile(t, root, "file", 3, 1)
	f, err := fetchfs.New(root, fetch.WithMaxBytes(2))
	require.NoError(t, err)
	req := fetch.File("file")
	data, src, err := fetch.FetchBytes(t.Context(), f, req, fetch.WithMaxBytes(3))
	require.NoError(t, err)
	require.NotNil(t, src)
	assert.Equal(t, make([]byte, 3), data)
	assert.Equal(t, "file", src.Path)
	_, _, err = fetch.FetchBytes(t.Context(), f, req)
	errortest.AssertError(t, err, fetch.ErrTooLarge)
	errortest.AssertError(t, err, commonerrors.ErrTooLarge)
	_, err = f.Fetch(t.Context(), req, fetch.Option(func(*int) error { return nil }))
	errortest.AssertError(t, err, fetch.ErrUnsupportedOption)
	errortest.AssertError(t, err, commonerrors.ErrUnsupported)
	collection.ForEachValues[fetch.IRequest](func(bad fetch.IRequest) {
		_, err := f.Fetch(t.Context(), bad)
		assert.Error(t, err)
	}, nil, fetch.URL("https://example.org"), fetch.File("missing"), fetch.File(""),
		fetch.File("."), fetch.File("../file"), fetch.File("/file"), fetch.File(`..\file`))
}

func TestNilFilesystem(t *testing.T) {
	var root *filesystem.VFS
	_, err := fetchfs.New(root)
	errortest.AssertError(t, err, commonerrors.ErrUndefined)
}

func TestCancelledFetch(t *testing.T) {
	f, err := fetchfs.New(filesystemtest.NewTestFs(t, filesystem.InMemoryFS))
	require.NoError(t, err)
	ctx, cancel := context.WithCancelCause(t.Context())
	cancel(commonerrors.ErrInterrupted)
	_, err = f.Fetch(ctx, fetch.File("missing"))
	errortest.AssertError(t, err, commonerrors.ErrInterrupted)
}

type opaque struct{ filesystem.FS }

func TestPolicyUnavailable(t *testing.T) {
	f, err := fetchfs.New(opaque{filesystemtest.NewTestOSFilesystem(t)})
	require.NoError(t, err)
	_, err = f.Fetch(t.Context(), fetch.File("file"), fetchfs.WithSymlinks(false))
	errortest.AssertError(t, err, fetchfs.ErrPolicy)
}

func TestSymlinks(t *testing.T) {
	host := filesystemtest.NewTestOSFilesystem(t)
	dir := t.TempDir()
	root, err := filesystem.NewOsBasePathFs(dir)
	require.NoError(t, err)
	defer root.Close()
	require.NoError(t, host.WriteFile(filepath.Join(dir, "file"), []byte("ok"), 0600))
	outside := filepath.Join(t.TempDir(), "secret")
	require.NoError(t, host.WriteFile(outside, []byte("secret"), 0600))
	f, err := fetchfs.New(root)
	require.NoError(t, err)
	data, _, err := fetch.FetchBytes(t.Context(), f, fetch.File("file"))
	require.NoError(t, err)
	assert.Equal(t, "ok", string(data))
	for _, tc := range []struct {
		name, target string
		follow       *bool
		ok           bool
	}{
		{"default", "file", nil, false},
		{"disabled", "file", field.ToOptionalBool(false), false},
		{"enabled", "file", field.ToOptionalBool(true), true},
		{"escape", outside, field.ToOptionalBool(true), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := host.Symlink(tc.target, filepath.Join(dir, tc.name)); err != nil {
				t.Skipf("cannot create %s symlink: %v", tc.name, err)
			}
			var opts []fetch.FetchOption
			if tc.follow != nil {
				opts = append(opts, fetchfs.WithSymlinks(*tc.follow))
			}
			data, src, err := fetch.FetchBytes(t.Context(), f, fetch.File(tc.name), opts...)
			if !tc.ok {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, src)
			assert.Equal(t, "ok", string(data))
			assert.Equal(t, tc.name, src.Path)
		})
	}
}
