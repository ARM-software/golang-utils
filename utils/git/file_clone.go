// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package git

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/format/packfile"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/protocol/packp"
	"github.com/go-git/go-git/v5/plumbing/protocol/packp/capability"
	"github.com/go-git/go-git/v5/plumbing/protocol/packp/sideband"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/client"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/filesystem"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
)

const fileCloneBlobBatchSize = 256

func cloneMatchingFiles(ctx context.Context, directory string, cfg ICloneConfig, options CloneOptions) (repo *git.Repository, err error) {
	if err = parallelisation.DetermineContextError(ctx); err != nil {
		return
	}

	depth := cfg.GetDepth()
	if depth < 0 {
		err = commonerrors.New(commonerrors.ErrInvalid, "clone depth must be non-negative")
		return
	}

	remote, err := openFileCloneRemote(ctx, cfg, options.Progress)
	if err != nil {
		return
	}
	defer func() { _ = remote.session.Close() }()

	hash, err := remote.branch(cfg.GetReference())
	if err != nil {
		return
	}

	// Reserve the destination exclusively so failure cleanup only removes directories we created.
	if err = filesystem.MkDirExclusive(directory, 0o700); err != nil {
		return
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, filesystem.Rm(directory))
		}
	}()

	repo, err = git.PlainInit(directory, false)
	if err != nil {
		return
	}

	if err = remote.fetchTrees(ctx, repo, hash, max(1, depth)); err != nil {
		err = commonerrors.DescribeCircumstance(err, "fetch branch commit and trees")
		return
	}

	commit, err := repo.CommitObject(hash)
	if err != nil {
		return
	}

	files, blobs, err := collectMatchingFiles(ctx, commit, options.matchesPath)
	if err != nil {
		return
	}

	if err = remote.fetchBlobs(ctx, repo, blobs); err != nil {
		err = commonerrors.DescribeCircumstance(err, "fetch selected file contents")
		return
	}

	if err = checkoutFiles(ctx, repo, hash, files); err != nil {
		err = commonerrors.DescribeCircumstance(err, "check out selected files")
		return
	}

	return
}

type fileCloneRemote struct {
	session    transport.UploadPackSession
	advertised *packp.AdvRefs
	progress   io.Writer
}

func openFileCloneRemote(ctx context.Context, cfg ICloneConfig, progress io.Writer) (remote *fileCloneRemote, err error) {
	url := cfg.GetURL()
	if strings.TrimSpace(url) == "" {
		err = commonerrors.UndefinedVariable("Git repository URL")
		return
	}

	endpoint, err := transport.NewEndpoint(url)
	if err != nil {
		return
	}

	transportClient, err := client.NewClient(endpoint)
	if err != nil {
		return
	}

	auth, err := cfg.ResolveAuth()
	if err != nil {
		return
	}

	session, err := transportClient.NewUploadPackSession(endpoint, auth)
	if err != nil {
		return
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, session.Close())
		}
	}()

	advertised, err := session.AdvertisedReferencesContext(ctx)
	if err != nil {
		return
	}

	if !advertised.Capabilities.Supports(capability.Filter) || !advertised.Capabilities.Supports(capability.Shallow) {
		err = commonerrors.New(commonerrors.ErrUnsupported, "remote must support filtered and shallow fetches")
		return
	}

	remote = &fileCloneRemote{session: session, advertised: advertised, progress: progress}
	return
}

func (r *fileCloneRemote) branch(ref string) (hash plumbing.Hash, err error) {
	if ref == "" || ref == string(plumbing.HEAD) {
		if r.advertised.Head == nil {
			err = commonerrors.New(commonerrors.ErrNotFound, "remote HEAD is not advertised")
			return
		}
		return *r.advertised.Head, nil
	}

	branch, err := parseBranchReference(ref)
	if err != nil {
		return
	}

	hash, found := r.advertised.References[string(branch)]
	if !found {
		err = commonerrors.Newf(commonerrors.ErrNotFound, "branch %q is not advertised", ref)
	}
	return
}

func parseBranchReference(ref string) (branch plumbing.ReferenceName, err error) {
	branch = plumbing.ReferenceName(ref)
	if !strings.HasPrefix(ref, refPrefix) && !plumbing.IsHash(ref) {
		branch = plumbing.NewBranchReferenceName(ref)
	}

	if err = branch.Validate(); err != nil || !branch.IsBranch() {
		err = commonerrors.Newf(commonerrors.ErrInvalid, "expected a branch reference, got %q", ref)
	}
	return
}

func (r *fileCloneRemote) fetchTrees(ctx context.Context, repo *git.Repository, hash plumbing.Hash, depth int) (err error) {
	request := packp.NewUploadPackRequest()
	request.Wants = []plumbing.Hash{hash}
	request.Depth = packp.DepthCommits(depth)
	request.Filter = packp.FilterBlobNone()
	if err = request.Capabilities.Set(capability.Shallow); err != nil {
		return
	}
	if err = request.Capabilities.Set(capability.Filter); err != nil {
		return
	}

	return r.fetchPack(ctx, repo, request)
}

func (r *fileCloneRemote) fetchBlobs(ctx context.Context, repo *git.Repository, hashes []plumbing.Hash) (err error) {
	for batch := range slices.Chunk(hashes, fileCloneBlobBatchSize) {
		request := packp.NewUploadPackRequest()
		request.Wants = batch
		if err = r.fetchPack(ctx, repo, request); err != nil {
			return
		}
	}
	return
}

func (r *fileCloneRemote) fetchPack(ctx context.Context, repo *git.Repository, request *packp.UploadPackRequest) (err error) {
	if err = parallelisation.DetermineContextError(ctx); err != nil {
		return
	}

	mode, wireCapability := r.progressMode()
	if wireCapability != "" {
		if err = request.Capabilities.Set(wireCapability); err != nil {
			return
		}
	}

	pack, err := r.session.UploadPack(ctx, request)
	if err != nil {
		return
	}
	defer func() { err = errors.Join(err, pack.Close()) }()

	var stream io.Reader = pack
	if wireCapability != "" {
		demux := sideband.NewDemuxer(mode, pack)
		demux.Progress = r.progress
		stream = demux
	}
	if err = packfile.UpdateObjectStorage(repo.Storer, stream); err != nil {
		return
	}
	if len(pack.Shallows) > 0 {
		err = repo.Storer.SetShallow(pack.Shallows)
	}
	return
}

func (r *fileCloneRemote) progressMode() (mode sideband.Type, wireCapability capability.Capability) {
	if r.progress == nil {
		return
	}
	if r.advertised.Capabilities.Supports(capability.Sideband64k) {
		return sideband.Sideband64k, capability.Sideband64k
	}
	if r.advertised.Capabilities.Supports(capability.Sideband) {
		return sideband.Sideband, capability.Sideband
	}
	return
}

func collectMatchingFiles(ctx context.Context, commit *object.Commit, include func(string) bool) (files []string, hashes []plumbing.Hash, err error) {
	tree, err := commit.Tree()
	if err != nil {
		return
	}

	walker := object.NewTreeWalker(tree, true, nil)
	defer walker.Close()
	seen := mapset.NewThreadUnsafeSet[plumbing.Hash]()

	for {
		if err = parallelisation.DetermineContextError(ctx); err != nil {
			return
		}

		name, entry, subErr := walker.Next()
		if errors.Is(subErr, io.EOF) && name == "" {
			break
		}
		if subErr != nil {
			err = commonerrors.DescribeCircumstancef(subErr, "read Git tree entry %q", name)
			return
		}
		if entry.Mode == filemode.Dir || !include(name) {
			continue
		}
		if !entry.Mode.IsRegular() && entry.Mode != filemode.Executable {
			err = commonerrors.Newf(commonerrors.ErrUnsupported, "selected path %q is not a regular file", name)
			return
		}

		files = append(files, name)
		if seen.Add(entry.Hash) {
			hashes = append(hashes, entry.Hash)
		}
	}

	if len(files) == 0 {
		err = commonerrors.New(commonerrors.ErrNotFound, "no files matched the path filter")
	}
	return
}

func checkoutFiles(ctx context.Context, repo *git.Repository, commit plumbing.Hash, files []string) (err error) {
	if err = parallelisation.DetermineContextError(ctx); err != nil {
		return
	}

	if err = repo.Storer.SetReference(plumbing.NewHashReference(plumbing.HEAD, commit)); err != nil {
		return
	}

	worktree, err := repo.Worktree()
	if err != nil {
		return
	}

	if err = worktree.Reset(&git.ResetOptions{Commit: commit, Mode: git.HardReset, Files: files}); err != nil {
		return
	}
	if err = parallelisation.DetermineContextError(ctx); err != nil {
		return
	}

	// Keep the full index so omitted files do not appear as staged deletions.
	if err = worktree.Reset(&git.ResetOptions{Commit: commit, Mode: git.MixedReset}); err != nil {
		return
	}
	return markOmittedFiles(repo, files)
}

func markOmittedFiles(repo *git.Repository, files []string) (err error) {
	idx, err := repo.Storer.Index()
	if err != nil {
		return
	}

	selected := mapset.NewThreadUnsafeSet(files...)

	// SkipWorktree is stored in the extended flags added to index version 3.
	idx.Version = max(idx.Version, 3)
	for _, entry := range idx.Entries {
		entry.SkipWorktree = !selected.Contains(entry.Name)
	}
	return repo.Storer.SetIndex(idx)
}
