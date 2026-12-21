// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package git_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	"github.com/ARM-software/golang-utils/utils/fetch"
	fetchgit "github.com/ARM-software/golang-utils/utils/fetch/git"
)

func TestPinnedRevision(t *testing.T) {
	dir := t.TempDir()
	const path = "models/file"
	require.NoError(t, os.Mkdir(filepath.Join(dir, "models"), 0700))
	repo, err := gogit.PlainInit(dir, false)
	require.NoError(t, err)
	tree, err := repo.Worktree()
	require.NoError(t, err)
	author := &object.Signature{Name: "Test", Email: "test@example.org", When: time.Now()}
	commit := func(value string) plumbing.Hash {
		t.Helper()
		require.NoError(t, os.WriteFile(filepath.Join(dir, path), []byte(value), 0600))
		_, err := tree.Add(path)
		require.NoError(t, err)
		h, err := tree.Commit(value, &gogit.CommitOptions{Author: author})
		require.NoError(t, err)
		return h
	}
	first := commit("first")
	head, err := repo.Head()
	require.NoError(t, err)
	_, err = repo.CreateTag("release", first, &gogit.CreateTagOptions{Tagger: author, Message: "release"})
	require.NoError(t, err)
	f, err := fetchgit.New()
	require.NoError(t, err)
	check := func(ref, value string, h plumbing.Hash) string {
		t.Helper()
		data, src, err := fetch.FetchBytes(t.Context(), f, fetch.Git(dir, ref, path))
		require.NoError(t, err)
		require.NotNil(t, src)
		assert.Equal(t, value, string(data))
		assert.Equal(t, h.String(), src.Commit)
		assert.Equal(t, path, src.Path)
		assert.Equal(t, dir, src.Repository)
		return src.Commit
	}
	pinned := check(head.Name().Short(), "first", first)
	check("release", "first", first)
	second := commit("second")
	require.NoError(t, repo.Storer.SetReference(plumbing.NewHashReference(plumbing.NewTagReferenceName("release"), second)))
	check("release", "second", second)
	check(head.Name().Short(), "second", second)
	check(pinned, "first", first)
	collection.ForEachValues(func(bad *fetch.GitRequest) {
		_, err := f.Fetch(t.Context(), bad)
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "secret")
	},
		fetch.Git(dir, "missing", path),
		fetch.Git(dir, "HEAD", "models/missing"),
		fetch.Git(dir, "HEAD", "models"),
		fetch.Git(dir, "HEAD", "../file"),
		fetch.Git(dir, "HEAD", ".git/config"),
		fetch.Git("https://127.0.0.1:65536/repo", "HEAD", path),
		fetch.Git("https://user:secret@example.org/repo", "HEAD", path),
	)
}

func TestGitHubAuthentication(t *testing.T) {
	_, err := fetchgit.New(fetchgit.WithGitHubAuthentication(" "))
	errortest.AssertError(t, err, commonerrors.ErrUndefined)
	f, err := fetchgit.New(fetchgit.WithGitHubAuthentication("test-token"))
	require.NoError(t, err)
	_, err = f.Fetch(t.Context(), fetch.Git("http://example.invalid/repo", "main", "file"))
	errortest.RequireError(t, err, commonerrors.ErrInvalid)
	assert.NotContains(t, err.Error(), "test-token")
}
