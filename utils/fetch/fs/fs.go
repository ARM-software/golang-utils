// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package fs

import (
	"context"
	"os"
	"strings"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/fetch"
	"github.com/ARM-software/golang-utils/utils/filesystem"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
	"github.com/ARM-software/golang-utils/utils/reflection"
)

var _ fetch.IFetcher = (*Fetcher)(nil)

// Fetcher opens regular files on a caller-owned filesystem.
type Fetcher struct {
	root     filesystem.FS
	defaults *fetch.Settings[config]
}

// New rejects links by default. Use NewOsBasePathFs for mutable OS trees.
func New(root filesystem.FS, opts ...fetch.FetchOption) (*Fetcher, error) {
	if reflection.IsNilInterface(root) {
		return nil, commonerrors.UndefinedVariable("filesystem")
	}
	s, err := fetch.NewSettings(config{}, opts...)
	if err != nil {
		return nil, err
	}
	return &Fetcher{root, s}, nil
}

// ErrPolicy indicates that the filesystem cannot enforce the requested symlink policy.
var ErrPolicy = commonerrors.New(commonerrors.ErrUnsupported, "cannot enforce symlink policy on this filesystem")

func (f *Fetcher) check(ctx context.Context, path string, follow bool) error {
	switch f.root.GetType() {
	case filesystem.InMemoryFS, filesystem.Embed:
		return nil // No symbolic links.
	case filesystem.OsBasePathFS:
		if follow {
			return nil
		}
	default:
		if follow {
			return ErrPolicy
		}
	}
	stater, ok := f.root.(filesystem.IStater)
	if !ok {
		return ErrPolicy
	}
	var prefix string
	return collection.Each(strings.SplitSeq(path, "/"), func(part string) error {
		if err := parallelisation.DetermineContextError(ctx); err != nil {
			return err
		}
		prefix = filesystem.FilePathJoin(f.root, prefix, part)
		info, inspected, err := stater.LstatIfPossible(prefix)
		// Each treats EOF as successful termination. An incomplete inspection
		// must never authorise opening the remaining path.
		if commonerrors.Any(err, commonerrors.ErrEOF) {
			return ErrPolicy
		}
		if err != nil {
			return err
		}
		if !inspected {
			return ErrPolicy
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return commonerrors.Newf(commonerrors.ErrForbidden, "symlink disallowed: %s", prefix)
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return commonerrors.New(commonerrors.ErrInvalid, "not a regular file")
		}
		return nil
	})
}

// Fetch opens a relative file after checking the symlink policy.
func (f *Fetcher) Fetch(ctx context.Context, request fetch.IRequest, opts ...fetch.FetchOption) (*fetch.Result, error) {
	if err := parallelisation.DetermineContextError(ctx); err != nil {
		return nil, err
	}
	r, err := fetch.RequestAs[*fetch.FileRequest](request)
	if err != nil {
		return nil, err
	}
	s, err := f.defaults.Apply(opts...)
	if err != nil {
		return nil, err
	}
	if err = f.check(ctx, r.Path, s.Backend.follow); err != nil {
		return nil, commonerrors.Errorf(err, "inspect %s", r.Path)
	}
	name := filesystem.FilePathFromSlash(f.root, r.Path)
	info, err := f.root.Stat(name)
	if err != nil {
		return nil, commonerrors.Errorf(err, "stat %s", r.Path)
	}
	if !info.Mode().IsRegular() {
		return nil, commonerrors.Newf(commonerrors.ErrInvalid, "%s is not a regular file", r.Path)
	}
	file, err := f.root.GenericOpen(name)
	if err != nil {
		return nil, commonerrors.Errorf(err, "open %s", r.Path)
	}
	return s.Result(ctx, file, &fetch.Source{Path: r.Path}), nil
}
