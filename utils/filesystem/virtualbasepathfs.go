// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package filesystem

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/spf13/afero"
)

// virtualBasePathFs handles backends whose paths cannot be joined with the
// host's filepath.Join, such as embedded filesystems on Windows.
type virtualBasePathFs struct {
	source  FS
	backend afero.Fs
	base    string
}

func (v *virtualBasePathFs) Name() string { return BasePathFS.String() }

func (v *virtualBasePathFs) rootPath(name string) (string, error) {
	// Check the virtual path and reject host-specific escapes such as drive
	// names or mixed separators before passing a path to the backend.
	relative := path.Clean(FilePathToSlash(v.source, name))
	if !fs.ValidPath(relative) || !filepath.IsLocal(relative) {
		return "", os.ErrNotExist
	}
	return FilePathJoin(v.source, v.base, FilePathFromSlash(v.source, relative)), nil
}

func (v *virtualBasePathFs) open(op, name string, fn func(string) (afero.File, error)) (afero.File, error) {
	_, file, err := pathResultOp(v, op, name, fn)
	if err != nil {
		return nil, err
	}
	return &basePathFile{File: file, name: FilePathClean(v.source, name)}, nil
}

func (v *virtualBasePathFs) Create(name string) (afero.File, error) {
	return v.open("create", name, v.backend.Create)
}

func (v *virtualBasePathFs) Open(name string) (afero.File, error) {
	return v.open("open", name, v.backend.Open)
}

func (v *virtualBasePathFs) OpenFile(name string, flag int, perm os.FileMode) (afero.File, error) {
	return v.open("open", name, func(p string) (afero.File, error) {
		return v.backend.OpenFile(p, flag, perm)
	})
}

func (v *virtualBasePathFs) Stat(name string) (os.FileInfo, error) {
	_, info, err := pathResultOp(v, "stat", name, v.backend.Stat)
	return info, err
}

func (v *virtualBasePathFs) Mkdir(name string, perm os.FileMode) error {
	return pathErrorOp(v, "mkdir", name, func(p string) error { return v.backend.Mkdir(p, perm) })
}

func (v *virtualBasePathFs) MkdirAll(name string, perm os.FileMode) error {
	return pathErrorOp(v, "mkdir", name, func(p string) error { return v.backend.MkdirAll(p, perm) })
}

func (v *virtualBasePathFs) Remove(name string) error {
	return pathErrorOp(v, "remove", name, v.backend.Remove)
}

func (v *virtualBasePathFs) RemoveAll(name string) error {
	return pathErrorOp(v, "remove_all", name, v.backend.RemoveAll)
}

func (v *virtualBasePathFs) Rename(oldname, newname string) error {
	return linkErrorOp(v, "rename", oldname, newname, v.backend.Rename)
}

func (v *virtualBasePathFs) Chmod(name string, mode os.FileMode) error {
	return pathErrorOp(v, "chmod", name, func(p string) error { return v.backend.Chmod(p, mode) })
}

func (v *virtualBasePathFs) Chown(name string, uid, gid int) error {
	return pathErrorOp(v, "chown", name, func(p string) error { return v.backend.Chown(p, uid, gid) })
}

func (v *virtualBasePathFs) Chtimes(name string, atime, mtime time.Time) error {
	return pathErrorOp(v, "chtimes", name, func(p string) error { return v.backend.Chtimes(p, atime, mtime) })
}
