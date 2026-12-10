// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package filesystem

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
	"github.com/ARM-software/golang-utils/utils/reflection"
)

// Walk visits the files and directories under root without following symbolic links.
func (fs *VFS) Walk(root string, fn filepath.WalkFunc) error {
	return fs.WalkWithContext(context.Background(), root, fn)
}

func (fs *VFS) WalkWithContext(ctx context.Context, root string, fn filepath.WalkFunc) error {
	return fs.WalkWithContextAndExclusionPatterns(ctx, root, fn)
}

func (fs *VFS) WalkWithContextAndExclusionPatterns(ctx context.Context, root string, fn filepath.WalkFunc, exclusionPatterns ...string) error {
	if err := fs.checkWhetherUnderlyingResourceIsClosed(); err != nil {
		return err
	}
	return walkWithExclusions(ctx, fs, root, fn, false, exclusionPatterns)
}

// WalkFollowingSymlinks walks files and directories using the same exclusion
// patterns and filepath.SkipDir behaviour as WalkWithContextAndExclusionPatterns.
// For a symbolic link, fn receives the link path and the target's file info.
// Links whose targets cannot be resolved and directories already visited on
// the current ancestry path are skipped. Separate links to the same directory
// may both be visited.
func WalkFollowingSymlinks(ctx context.Context, fs FS, root string, fn filepath.WalkFunc, exclusionPatterns ...string) error {
	return walkWithExclusions(ctx, fs, root, fn, true, exclusionPatterns)
}

func walkWithExclusions(ctx context.Context, fs FS, root string, fn filepath.WalkFunc, followSymlinks bool, patterns []string) error {
	if reflection.IsNilInterface(fs) {
		return commonerrors.UndefinedVariable("filesystem")
	}
	if fn == nil {
		return commonerrors.UndefinedVariable("walk function")
	}
	root = FilePathJoin(fs, root, string(fs.PathSeparator()))
	exclusions, err := NewExclusionRegexList(fs.PathSeparator(), patterns...)
	if err != nil || IsPathExcluded(root, exclusions...) {
		return err
	}
	walk := filesystemWalk{fs: fs, visit: fn, followSymlinks: followSymlinks, exclusions: exclusions}
	return commonerrors.Ignore(ConvertFileSystemError(walk.walk(ctx, root, nil)), filepath.SkipDir)
}

type filesystemWalk struct {
	fs             FS
	visit          filepath.WalkFunc
	followSymlinks bool
	exclusions     []*regexp.Regexp
}

func (walk filesystemWalk) walk(ctx context.Context, path string, ancestors []os.FileInfo) error {
	if err := parallelisation.DetermineContextError(ctx); err != nil {
		return err
	}
	info, err := walk.fs.Lstat(path)
	if err != nil {
		return commonerrors.Ignore(walk.visit(path, info, err), filepath.SkipDir)
	}
	if walk.followSymlinks && IsSymLink(info) {
		info, err = walk.fs.Stat(path)
		if err != nil {
			return nil
		}
	}
	if walk.followSymlinks && IsDirectory(info) {
		if slices.ContainsFunc(ancestors, func(ancestor os.FileInfo) bool { return os.SameFile(ancestor, info) }) {
			return nil
		}
		ancestors = append(ancestors, info)
	}
	err = walk.visit(path, info, nil)
	if !IsDirectory(info) {
		return err
	}
	if err != nil {
		return commonerrors.Ignore(err, filepath.SkipDir)
	}
	items, err := walk.fs.Ls(path)
	if err != nil {
		return commonerrors.Ignore(walk.visit(path, info, err), filepath.SkipDir)
	}
	children, err := ExcludeFiles(items, walk.exclusions)
	if err != nil {
		return commonerrors.Ignore(walk.visit(path, info, err), filepath.SkipDir)
	}
	err = collection.EachSlice(children, func(child string) error {
		return walk.walk(ctx, FilePathJoin(walk.fs, path, child), ancestors)
	})
	return commonerrors.Ignore(err, filepath.SkipDir)
}
