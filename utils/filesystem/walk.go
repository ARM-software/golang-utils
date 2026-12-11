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

// WalkOptions configures a filesystem walk. The zero value does not follow
// symbolic links and applies no exclusions or limits.
type WalkOptions struct {
	FollowSymlinks    bool
	ExclusionPatterns []string
	Limits            ILimits
}

// WalkOption configures a call to [FS.WalkWithOptions].
type WalkOption func(*WalkOptions)

// WithWalkOptions applies non-nil options in order, starting with [NoLimits].
func WithWalkOptions(options ...WalkOption) WalkOptions {
	config := WalkOptions{Limits: NoLimits()}
	collection.ForEach(options, func(option WalkOption) {
		if option != nil {
			option(&config)
		}
	})
	return config
}

// FollowSymlinks enables following symbolic links at the root and within the
// tree. The callback receives the link path and the target's file info.
// Unresolvable targets and links back to an ancestor are skipped. Separate
// links to the same target may both be visited.
func FollowSymlinks() WalkOption {
	return func(options *WalkOptions) {
		options.FollowSymlinks = true
	}
}

// WithExclusionPattern adds regular expressions for excluding the root or child
// entry names. Matching uses the link path or entry name, not the target path.
// Multiple calls add to the existing list of patterns.
func WithExclusionPattern(patterns ...string) WalkOption {
	return func(options *WalkOptions) {
		options.ExclusionPatterns = append(options.ExclusionPatterns, patterns...)
	}
}

// WithLimits sets optional depth, file count and recursion limits. Nil limits
// or limits whose Apply method returns false leave the walk unrestricted.
// The root is at depth zero. Entries at the maximum depth are visited, but
// their children are not. A negative depth allows unlimited descent;
// disabling recursion caps descent at the root's immediate children.
// The walk returns [commonerrors.ErrTooLarge] before visiting a non-directory
// entry that would exceed the file count. Size limits do not apply to walks.
func WithLimits(limits ILimits) WalkOption {
	return func(options *WalkOptions) {
		options.Limits = limits
	}
}

// Walk visits root and its descendants on this filesystem. The callback receives
// a path using this filesystem's separator and an [os.FileInfo], rather than
// the directory entry used by [filepath.WalkDir] and [io/fs.WalkDir].
// filepath.WalkDir uses the host filesystem, while io/fs.WalkDir uses paths
// separated by slashes. Both visit entries in lexical order; Walk uses the
// filesystem's listing order.
//
// Walk reports symbolic links as entries without following them, including
// when root is a link. In contrast, io/fs.WalkDir follows a linked root.
// Use [VFS.WalkWithOptions] with [FollowSymlinks] to opt in to following links.
func (fs *VFS) Walk(root string, fn filepath.WalkFunc) error {
	return fs.WalkWithContext(context.Background(), root, fn)
}

// WalkWithContext behaves like [VFS.Walk] and checks ctx before visiting each entry.
func (fs *VFS) WalkWithContext(ctx context.Context, root string, fn filepath.WalkFunc) error {
	return fs.WalkWithOptions(ctx, root, fn)
}

// WalkWithContextAndExclusionPatterns behaves like [VFS.WalkWithContext] and
// skips the root or child entries that match the supplied regular expressions.
func (fs *VFS) WalkWithContextAndExclusionPatterns(ctx context.Context, root string, fn filepath.WalkFunc, exclusionPatterns ...string) error {
	return fs.WalkWithOptions(ctx, root, fn, WithExclusionPattern(exclusionPatterns...))
}

// WalkWithOptions behaves like [VFS.WalkWithContext], with optional symbolic
// link traversal, exclusions and limits. Options are applied in the order supplied.
// Returning [filepath.SkipDir] from fn prunes a directory or skips the remaining
// entries in the containing directory when returned for a file. Unlike the
// standard WalkDir functions, this method returns [filepath.SkipAll] as an error.
func (fs *VFS) WalkWithOptions(ctx context.Context, root string, fn filepath.WalkFunc, options ...WalkOption) error {
	if err := fs.checkWhetherUnderlyingResourceIsClosed(); err != nil {
		return err
	}
	if fn == nil {
		return commonerrors.UndefinedVariable("walk function")
	}
	config := WithWalkOptions(options...)
	root = FilePathJoin(fs, root, string(fs.PathSeparator()))
	exclusions, err := NewExclusionRegexList(fs.PathSeparator(), config.ExclusionPatterns...)
	if err != nil || IsPathExcluded(root, exclusions...) {
		return err
	}
	walk := &filesystemWalk{fs: fs, visit: fn, followSymlinks: config.FollowSymlinks, exclusions: exclusions, maxDepth: -1}
	if limits := config.Limits; !reflection.IsNilInterface(limits) && limits.Apply() {
		walk.limits = limits
		walk.maxDepth = limits.GetMaxDepth()
		if !limits.ApplyRecursively() && (walk.maxDepth < 0 || walk.maxDepth > 1) {
			walk.maxDepth = 1
		}
	}
	return commonerrors.Ignore(ConvertFileSystemError(walk.walk(ctx, root, 0, nil)), filepath.SkipDir)
}

type filesystemWalk struct {
	fs             *VFS
	visit          filepath.WalkFunc
	followSymlinks bool
	exclusions     []*regexp.Regexp
	limits         ILimits
	maxDepth       int64
	fileCount      int64
}

func (walk *filesystemWalk) walk(ctx context.Context, path string, depth int64, ancestors []os.FileInfo) error {
	if err := parallelisation.DetermineContextError(ctx); err != nil {
		return err
	}
	info, err := walk.fs.Lstat(path)
	followingLink := err == nil && walk.followSymlinks && IsSymLink(info)
	if followingLink {
		info, err = walk.fs.Stat(path)
	}
	if closedErr := walk.fs.checkWhetherUnderlyingResourceIsClosed(); closedErr != nil {
		return closedErr
	}
	if err != nil {
		if followingLink {
			return nil
		}
		return commonerrors.Ignore(walk.visit(path, info, err), filepath.SkipDir)
	}
	isDirectory := IsDirectory(info)
	if walk.followSymlinks && isDirectory {
		if slices.ContainsFunc(ancestors, func(ancestor os.FileInfo) bool { return SameFile(ancestor, info) }) {
			return nil
		}
		ancestors = append(ancestors, info)
	}
	if !isDirectory && walk.limits != nil {
		if limit := walk.limits.GetMaxFileCount(); walk.fileCount >= limit {
			return commonerrors.Newf(commonerrors.ErrTooLarge, "number of files exceeds the limit of %d", limit)
		}
		walk.fileCount++
	}
	err = walk.visit(path, info, nil)
	if !isDirectory {
		return err
	}
	if err != nil {
		return commonerrors.Ignore(err, filepath.SkipDir)
	}
	if walk.maxDepth >= 0 && depth >= walk.maxDepth {
		return nil
	}
	items, err := walk.fs.Ls(path)
	if err != nil {
		if closedErr := walk.fs.checkWhetherUnderlyingResourceIsClosed(); closedErr != nil {
			return closedErr
		}
		return commonerrors.Ignore(walk.visit(path, info, err), filepath.SkipDir)
	}
	children, err := ExcludeFiles(items, walk.exclusions)
	if err != nil {
		return commonerrors.Ignore(walk.visit(path, info, err), filepath.SkipDir)
	}
	err = collection.EachSlice(children, func(child string) error {
		return walk.walk(ctx, FilePathJoin(walk.fs, path, child), depth+1, ancestors)
	})
	return commonerrors.Ignore(err, filepath.SkipDir)
}
