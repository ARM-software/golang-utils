// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package git

import (
	"context"
	"io"
	"io/fs"
	"net/url"
	"path/filepath"
	"strings"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/storage/memory"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
	"github.com/ARM-software/golang-utils/utils/reflection"
	"github.com/ARM-software/golang-utils/utils/validation"
)

func (c GitActionConfig) openRevisionRepository(ctx context.Context) (*gogit.Repository, error) {
	name := c.URL
	basic := c.Auth.Username != "" || c.Auth.Password != ""
	ssh := c.SSH.isConfigured()
	if !strings.Contains(name, "://") {
		if basic || ssh || strings.ContainsAny(strings.TrimPrefix(name, filepath.VolumeName(name)), ":?#@") {
			return nil, commonerrors.New(commonerrors.ErrInvalid, "expected a local repository path without authentication")
		}
		repo, err := gogit.PlainOpen(name)
		if err != nil {
			return nil, commonerrors.WrapError(commonerrors.ErrNotFound, err, "cannot open local Git repository")
		}
		return repo, nil
	}
	u, err := url.Parse(name)
	if err != nil || reflection.IsEmpty(u.Hostname()) || u.User != nil || strings.ContainsAny(name, "?#") {
		return nil, commonerrors.New(commonerrors.ErrInvalid, "expected HTTP(S) or SSH repository URL without credentials, query or fragment")
	}
	if u.Scheme != "https" && u.Scheme != "http" && u.Scheme != "ssh" {
		return nil, commonerrors.New(commonerrors.ErrUnsupported, "Git transport")
	}
	if port := u.Port(); reflection.IsNotEmpty(port) && validation.IsPort.Validate(port) != nil {
		return nil, commonerrors.New(commonerrors.ErrInvalid, "Git repository port")
	}
	if basic && u.Scheme != "https" || ssh && u.Scheme != "ssh" {
		return nil, commonerrors.New(commonerrors.ErrInvalid, "authentication does not match Git transport")
	}
	auth, err := c.ResolveAuth()
	if err != nil {
		return nil, commonerrors.New(commonerrors.ErrUnauthorised, "cannot initialise Git authentication")
	}
	repo, err := gogit.CloneContext(ctx, memory.NewStorage(), nil, &gogit.CloneOptions{URL: name, Auth: auth, NoCheckout: true, Tags: gogit.AllTags})
	if err != nil {
		if ctxErr := parallelisation.DetermineContextError(ctx); ctxErr != nil {
			return nil, ctxErr
		}
		return nil, commonerrors.Newf(commonerrors.ErrUnavailable, "cannot clone Git repository on %s", u.Hostname())
	}
	return repo, nil
}

// OpenRevisionFile opens a regular file at Reference and returns its commit ID.
// The caller must close the reader. URL may be a local directory or a remote
// HTTP(S) or SSH URL. Remote repositories are cloned in memory without checkout.
// Only URL, Reference, Auth and SSH are used. Full commit IDs take precedence
// over named references.
func (c GitActionConfig) OpenRevisionFile(ctx context.Context, path string) (io.ReadCloser, string, error) {
	if err := parallelisation.DetermineContextError(ctx); err != nil {
		return nil, "", err
	}
	if reflection.IsEmpty(c.URL) || !fs.ValidPath(path) || path == "." || strings.ContainsAny(path, "\\:\x00") {
		return nil, "", commonerrors.New(commonerrors.ErrInvalid, "expected a repository and relative file path")
	}
	revision := c.Reference
	if reflection.IsEmpty(revision) || plumbing.NewBranchReferenceName(revision).Validate() != nil {
		return nil, "", commonerrors.New(commonerrors.ErrInvalid, "Git revision")
	}
	repo, err := c.openRevisionRepository(ctx)
	if err != nil {
		return nil, "", err
	}
	if !plumbing.IsHash(revision) {
		revision, err = (&CloneObject{repo: repo}).ResolveReference(ctx, revision)
		if err != nil {
			if ctxErr := parallelisation.DetermineContextError(ctx); ctxErr != nil {
				return nil, "", ctxErr
			}
			return nil, "", commonerrors.DescribeCircumstancef(err, "cannot resolve Git revision for %s", path)
		}
	}
	commit, err := repo.CommitObject(plumbing.NewHash(revision))
	if err != nil {
		return nil, "", commonerrors.WrapErrorf(commonerrors.ErrNotFound, err, "missing Git commit for %s", path)
	}
	if err = parallelisation.DetermineContextError(ctx); err != nil {
		return nil, "", err
	}
	file, err := commit.File(path)
	if err != nil {
		return nil, "", commonerrors.WrapErrorf(commonerrors.ErrNotFound, err, "no file %s at %s", path, commit.Hash)
	}
	if file.Mode != filemode.Regular && file.Mode != filemode.Executable && file.Mode != filemode.Deprecated {
		return nil, "", commonerrors.Newf(commonerrors.ErrInvalid, "not a regular file: %s at %s", path, commit.Hash)
	}
	body, err := file.Reader()
	if err != nil {
		return nil, "", commonerrors.WrapErrorf(commonerrors.ErrUnavailable, err, "cannot read Git blob %s", path)
	}
	return body, commit.Hash.String(), nil
}
