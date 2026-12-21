// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package git

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
)

func TestOpenRevisionFileLeavesWorkingTreeUntouched(t *testing.T) {
	dir := t.TempDir()
	repo, err := gogit.PlainInit(dir, false)
	require.NoError(t, err)
	tree, err := repo.Worktree()
	require.NoError(t, err)
	path := filepath.Join(dir, "file")
	require.NoError(t, os.WriteFile(path, []byte("committed"), 0600))
	_, err = tree.Add("file")
	require.NoError(t, err)
	hash, err := tree.Commit("initial", &gogit.CommitOptions{
		Author: &object.Signature{Name: "Test", Email: "test@example.org", When: time.Now()},
	})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, []byte("local edits"), 0600))

	head, err := repo.Head()
	require.NoError(t, err)
	_, err = repo.CreateTag("release", hash, &gogit.CreateTagOptions{
		Tagger:  &object.Signature{Name: "Test", Email: "test@example.org", When: time.Now()},
		Message: "release",
	})
	require.NoError(t, err)
	collection.ForEachValues(func(ref string) {
		t.Run(ref, func(t *testing.T) {
			cfg := GitActionConfig{URL: dir, Reference: ref}
			body, commit, err := cfg.OpenRevisionFile(t.Context(), "file")
			require.NoError(t, err)
			data, err := io.ReadAll(body)
			require.NoError(t, body.Close())
			require.NoError(t, err)
			assert.Equal(t, hash.String(), commit)
			assert.Equal(t, "committed", string(data))
		})
	}, hash.String(), head.Name().Short(), "release")
	local, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "local edits", string(local))

	cfg := GitActionConfig{URL: dir, Reference: hash.String()}
	_, _, err = cfg.OpenRevisionFile(t.Context(), "missing")
	errortest.AssertError(t, err, commonerrors.ErrNotFound)
}

func TestOpenRevisionFileBeforeRepositoryAccess(t *testing.T) {
	cfg := GitActionConfig{URL: t.TempDir(), Reference: "main"}
	collection.ForEachValues(func(path string) {
		_, _, err := cfg.OpenRevisionFile(t.Context(), path)
		errortest.AssertError(t, err, commonerrors.ErrInvalid)
	}, "", ".", "../outside", "/absolute", `dir\file`, "C:/file")

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, _, err := cfg.OpenRevisionFile(ctx, "file")
	errortest.AssertError(t, err, commonerrors.ErrCancelled)
}
