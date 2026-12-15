// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package git

import (
	"path/filepath"
	"testing"

	"github.com/go-git/go-git/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	"github.com/ARM-software/golang-utils/utils/filesystem"
)

func TestCloneWithEmptyOptions(t *testing.T) {
	t.Parallel()

	fixture := newRevisionFixture(t)
	_, err := fixture.repo.CreateTag("initial", fixture.initialCommit, nil)
	require.NoError(t, err)

	for _, test := range []struct {
		name    string
		options CloneOptions
	}{
		{name: "empty options"},
		{name: "no globs", options: WithPathFilter()},
		{name: "empty glob", options: WithPathFilter("")},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := &GitActionConfig{URL: fixture.directory, Tags: git.AllTags, NoCheckout: true}
			checkout := t.TempDir()
			clone := NewCloneObject()

			require.NoError(t, clone.CloneWithOptions(t.Context(), checkout, cfg, test.options))

			tracked := filepath.Join(checkout, "tracked.txt")
			assert.NoFileExists(t, tracked)
			revision, err := clone.ResolveReference(t.Context(), "initial")
			require.NoError(t, err)
			assert.Equal(t, fixture.initialCommit.String(), revision)
			cfg.Reference = revision
			require.NoError(t, clone.Checkout(cfg))
			body, err := filesystem.ReadFile(tracked)
			require.NoError(t, err)
			assert.Equal(t, "first\n", string(body))
		})
	}
}

func TestCloneInvalidConfiguration(t *testing.T) {
	t.Parallel()

	clone := NewCloneObject()
	checkout := filepath.Join(t.TempDir(), "checkout")

	err := clone.Clone(t.Context(), checkout, &GitActionConfig{})
	assert.ErrorIs(t, err, git.ErrMissingURL)

	err = clone.Clone(t.Context(), checkout, nil)
	errortest.RequireError(t, err, commonerrors.ErrUndefined)
	assert.NoDirExists(t, checkout)
}
