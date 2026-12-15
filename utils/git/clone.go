// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package git

import (
	"context"
	"io"

	"github.com/go-git/go-git/v5"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/reflection"
)

// CloneWithOptions clones a repository using cfg and the supplied options.
// With no path filter it uses the standard go-git clone behaviour, including
// the depth, tags, submodule and NoCheckout settings from cfg.
//
// WithPathFilter checks out matching regular files from one branch into a new
// directory whose parent already exists. The remote must support shallow and
// filtered fetches and allow requests for reachable blob IDs. The reference
// defaults to remote HEAD and a zero depth fetches one commit. The checkout has
// a detached HEAD at that commit, which is available through ResolveReference.
func (c *CloneObject) CloneWithOptions(ctx context.Context, directory string, cfg ICloneConfig, options CloneOptions) (err error) {
	if reflection.IsNilInterface(cfg) {
		err = commonerrors.UndefinedVariable("Git configuration")
		return
	}

	if options.pathFilter == nil {
		return c.cloneRepository(ctx, directory, cfg, options.Progress)
	}
	if *options.pathFilter == nil {
		err = commonerrors.UndefinedVariable("path filter")
		return
	}

	repo, err := cloneMatchingFiles(ctx, directory, cfg, options)
	if err == nil {
		c.repo = repo
	}
	return
}

func (c *CloneObject) cloneRepository(ctx context.Context, path string, cfg ICloneConfig, progress io.Writer) (err error) {
	recursiveSubModules := git.NoRecurseSubmodules
	if cfg.GetRecursiveSubModules() {
		recursiveSubModules = git.DefaultSubmoduleRecursionDepth
	}

	auth, err := cfg.ResolveAuth()
	if err != nil {
		return
	}

	c.repo, err = git.PlainCloneContext(ctx, path, false, &git.CloneOptions{
		NoCheckout:        cfg.GetNoCheckout(),
		URL:               cfg.GetURL(),
		Auth:              auth,
		RemoteName:        "",
		ReferenceName:     "",
		SingleBranch:      false,
		Depth:             cfg.GetDepth(),
		RecurseSubmodules: recursiveSubModules,
		Progress:          progress,
		Tags:              cfg.GetTags(),
		InsecureSkipTLS:   false,
		CABundle:          nil,
	})
	return
}
