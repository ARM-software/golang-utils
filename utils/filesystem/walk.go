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

// Walk visits root and its descendants on this filesystem. The callback receives
// a path using this filesystem's separator and an [os.FileInfo], rather than
// the directory entry used by [filepath.WalkDir] and [io/fs.WalkDir].
// filepath.WalkDir uses the host filesystem, while io/fs.WalkDir uses paths
// separated by slashes. Both visit entries in lexical order; Walk uses the
// filesystem's listing order.
//
// Walk reports symbolic links as entries without following them, including
// when root is a link. In contrast, io/fs.WalkDir follows a linked root.
// Use [WalkFollowingSymlinks] to opt in to following links.
func (fs *VFS) Walk(root string, fn filepath.WalkFunc) error {
	return fs.WalkWithContext(context.Background(), root, fn)
}

// WalkWithContext behaves like [VFS.Walk] and checks ctx before visiting each entry.
func (fs *VFS) WalkWithContext(ctx context.Context, root string, fn filepath.WalkFunc) error {
	return fs.WalkWithContextAndExclusionPatterns(ctx, root, fn)
}

// WalkWithContextAndExclusionPatterns behaves like [VFS.WalkWithContext] and
// skips the root or child entries that match the supplied regular expressions.
// Returning [filepath.SkipDir] from fn prunes a directory or skips the remaining
// entries in the containing directory when returned for a file. Unlike the
// standard WalkDir functions, this method returns [filepath.SkipAll] as an error.
func (fs *VFS) WalkWithContextAndExclusionPatterns(ctx context.Context, root string, fn filepath.WalkFunc, exclusionPatterns ...string) error {
	if err := fs.checkWhetherUnderlyingResourceIsClosed(); err != nil {
		return err
	}
	return walkWithExclusions(ctx, fs, root, fn, false, exclusionPatterns)
}

// WalkFollowingSymlinks walks files and directories using the same exclusion
// patterns and filepath.SkipDir behaviour as WalkWithContextAndExclusionPatterns.
// It also follows symbolic links at root and within the tree. For a link,
// fn receives the link path and the target's file info. Exclusions match
// the link path or entry name, not the target path.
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
