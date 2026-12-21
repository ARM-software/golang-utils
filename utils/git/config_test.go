// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package git

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
)

func TestNewConfig(t *testing.T) {
	require.NoError(t, DefaultLimits().Validate()) //nolint:typecheck
}

func TestGitHubAuthentication(t *testing.T) {
	base := NewSSHAgentGitActionConfig("https://github.example.org/team/repo.git")
	base.Reference = "main"
	cfg, err := base.WithGitHubAuthentication("test-token")
	require.NoError(t, err)
	assert.Equal(t, base.URL, cfg.URL)
	assert.Equal(t, base.Reference, cfg.Reference)
	assert.True(t, base.SSH.UseAgent)
	assert.Empty(t, base.Auth.Password)
	assert.False(t, cfg.SSH.isConfigured())
	auth, err := cfg.ResolveAuth()
	require.NoError(t, err)
	assert.Same(t, &cfg.Auth, auth)
	assert.Equal(t, "x-access-token", cfg.Auth.Username)
	assert.Equal(t, "test-token", cfg.Auth.Password)

	_, err = NewGitActionConfig("http://example.org/repo").WithGitHubAuthentication("test-token")
	errortest.RequireError(t, err, commonerrors.ErrInvalid)
	assert.NotContains(t, err.Error(), "test-token")
}
