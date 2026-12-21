// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package filesystem

import (
	"io/fs"

	"github.com/spf13/afero"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
)

type wrappedFS struct {
	filesystem FS
	root       string
}

func (w *wrappedFS) path(name string) string {
	// Only the zero value means no prefix. A directory named " " is a literal path.
	if w.root == "" {
		return name
	}
	return FilePathJoin(w.filesystem, w.root, FilePathFromSlash(w.filesystem, name))
}

func (w *wrappedFS) Open(name string) (fs.File, error) {
	return w.filesystem.GenericOpen(w.path(name))
}

func (w *wrappedFS) Stat(name string) (fs.FileInfo, error) {
	return w.filesystem.Stat(w.path(name))
}

// ConvertToIOFilesystem converts a filesystem FS to a io/fs FS
func ConvertToIOFilesystem(filesystem FS) (fs.FS, error) {
	if filesystem == nil {
		return nil, commonerrors.New(commonerrors.ErrUndefined, "missing filesystem")
	}
	return &wrappedFS{filesystem: filesystem}, nil
}

// ConvertFromIOFilesystem converts an io/fs FS into a FS
func ConvertFromIOFilesystem(filesystem fs.FS) (FS, error) {
	if filesystem == nil {
		return nil, commonerrors.New(commonerrors.ErrUndefined, "missing filesystem")
	}
	return NewVirtualFileSystem(withFilesystemTypeName(afero.FromIOFS{FS: filesystem}, Custom), Custom, IdentityPathConverterFunc), nil
}
