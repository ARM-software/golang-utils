// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package git

import (
	"context"

	"github.com/ARM-software/golang-utils/utils/fetch"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
)

var _ fetch.IFetcher = (*Fetcher)(nil)

// Fetcher reads files from Git without checking out a working tree.
type Fetcher struct{ defaults *fetch.Settings[config] }

// New defaults to anonymous access. Local repositories are opened directly.
// Remote clones use memory; the file limit does not bound repository transfer.
func New(opts ...fetch.FetchOption) (*Fetcher, error) {
	s, err := fetch.NewSettings(config{}, opts...)
	if err != nil {
		return nil, err
	}
	return &Fetcher{s}, nil
}

// Fetch opens the requested file and records the resolved commit in its source.
func (f *Fetcher) Fetch(ctx context.Context, request fetch.IRequest, opts ...fetch.FetchOption) (*fetch.Result, error) {
	if err := parallelisation.DetermineContextError(ctx); err != nil {
		return nil, err
	}
	r, err := fetch.RequestAs[*fetch.GitRequest](request)
	if err != nil {
		return nil, err
	}
	s, err := f.defaults.Apply(opts...)
	if err != nil {
		return nil, err
	}
	cfg := s.Backend.auth
	cfg.URL, cfg.Reference = r.Repository, r.Revision
	body, commit, err := cfg.OpenRevisionFile(ctx, r.Path)
	if err != nil {
		return nil, err
	}
	return s.Result(ctx, body, &fetch.Source{Repository: r.Repository, Commit: commit, Path: r.Path}), nil
}
