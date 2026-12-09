/*
 * Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package skills

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
)

func TestSkillFrontmatterValidate(t *testing.T) {
	t.Parallel()

	allowedTools := "shell"
	whenToUse := "Use when needed"
	frontmatter := &SkillFrontmatter{
		Name:         "demo-skill",
		Description:  "A valid generated frontmatter model",
		WhenToUse:    &whenToUse,
		AllowedTools: &allowedTools,
		Arguments: map[string]any{
			"type": "object",
		},
		Paths: []string{"src", "pkg"},
		Tags:  []string{"demo", "test"},
		Metadata: SkillFrontmatterMetadata{
			"owner": "team-a",
		},
		Hooks: SkillFrontmatterHooks{
			"post-install": "echo done",
		},
	}

	require.NoError(t, frontmatter.Validate())
}

func TestSkillFrontmatterValidateRejectsInvalidName(t *testing.T) {
	t.Parallel()

	frontmatter := &SkillFrontmatter{
		Name:        "Invalid Name",
		Description: "A valid description",
	}

	err := frontmatter.Validate()
	errortest.AssertError(t, err, commonerrors.ErrInvalid)
	errortest.AssertErrorDescription(t, err, "name")
}

func TestSkillFrontmatterValidateRejectsInvalidArguments(t *testing.T) {
	t.Parallel()

	frontmatter := &SkillFrontmatter{
		Name:        "demo-skill",
		Description: "A valid description",
		Arguments:   []any{"ok", ""},
	}

	err := frontmatter.Validate()
	errortest.AssertError(t, err, commonerrors.ErrInvalid)
	errortest.AssertErrorDescription(t, err, "arguments")
}

func TestSkillFrontmatterValidateRejectsInvalidPaths(t *testing.T) {
	t.Parallel()

	frontmatter := &SkillFrontmatter{
		Name:        "demo-skill",
		Description: "A valid description",
		Paths:       123,
	}

	err := frontmatter.Validate()
	errortest.AssertError(t, err, commonerrors.ErrInvalid)
	errortest.AssertErrorDescription(t, err, "paths")
}

func TestSkillFrontmatterMetadataValidate(t *testing.T) {
	t.Parallel()

	metadata := SkillFrontmatterMetadata{"owner": "team-a"}
	require.NoError(t, metadata.Validate())
}

func TestSkillFrontmatterHooksValidate(t *testing.T) {
	t.Parallel()

	hooks := SkillFrontmatterHooks{"post-install": map[string]any{"enabled": true}}
	require.NoError(t, hooks.Validate())
}
