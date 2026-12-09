/*
 * Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package skills

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	"github.com/ARM-software/golang-utils/utils/filesystem"
)

func TestParseSkillsTestdata(t *testing.T) {
	t.Parallel()

	fsys := filesystem.NewStandardFileSystem()

	skills, err := ParseSkills(context.Background(), fsys, "testdata")
	require.NoError(t, err)
	require.Len(t, skills, 2)
	assert.ElementsMatch(t, []string{
		filepath.Join("testdata", "invalid", "empty-body", "SKILL.md"),
		filepath.Join("testdata", "valid", "basic", "SKILL.md"),
	}, []string{skills[0].Location, skills[1].Location})
	assert.ElementsMatch(t, []string{"empty-body", "valid-skill"}, []string{skills[0].Name, skills[1].Name})
	assert.Nil(t, skills[0].Content)
	assert.Nil(t, skills[1].Content)
}

func TestParseSkillsTestdataWithSkillName(t *testing.T) {
	t.Parallel()

	fsys := filesystem.NewStandardFileSystem()

	skills, err := ParseSkills(context.Background(), fsys, "testdata", WithSkillName("basic"))
	require.NoError(t, err)
	require.Len(t, skills, 1)
	assert.Equal(t, filepath.Join("testdata", "valid", "basic", "SKILL.md"), skills[0].Location)
	assert.Equal(t, "valid-skill", skills[0].Name)
	assert.Nil(t, skills[0].Content)
}

func TestParseSkillsWithDiscoveryOptions(t *testing.T) {
	t.Parallel()

	skills, err := ParseSkills(t.Context(), filesystem.NewStandardFileSystem(), "testdata",
		WithParseDiscoveryOptions(WithDiscoverySkillName("empty-body")))
	require.NoError(t, err)
	require.Len(t, skills, 1)
	assert.Equal(t, filepath.Join("testdata", "invalid", "empty-body", "SKILL.md"), skills[0].Location)
}

func TestParseSkillFileTestdata(t *testing.T) {
	t.Parallel()

	fsys := filesystem.NewStandardFileSystem()
	path := filepath.Join("testdata", "valid", "basic", "SKILL.md")
	options := DefaultParseSkillOptions().
		Apply(KeepContent()).
		Apply(WithSkillNameMatching(func(name string) bool { return name == "basic" })).
		Apply(WithSkillMatching(func(frontmatter SkillFrontMatter) bool {
			return frontmatter.Name == "valid-skill"
		}))

	skill, err := ParseSkillFile(context.Background(), fsys, path, options.AsList()...)
	require.NoError(t, err)
	require.NotNil(t, skill)
	assert.Equal(t, path, skill.Location)
	assert.Equal(t, "valid-skill", skill.Frontmatter.Name)
	assert.Equal(t, "A valid skill used by tests", skill.Frontmatter.Description)
	require.NotNil(t, skill.Content)
	assert.Equal(t, "Use this valid skill.\n", *skill.Content)
}

func TestParseSkillFileRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	validPath := filepath.Join("testdata", "valid", "basic", "SKILL.md")
	tests := []struct {
		name     string
		path     string
		options  []ParseSkillOption
		expected error
		message  string
	}{
		{
			name:     "invalid schema",
			path:     filepath.Join("testdata", "invalid", "schema", "SKILL.md"),
			expected: commonerrors.ErrInvalid,
			message:  "does not match schema",
		},
		{
			name:     "missing frontmatter",
			path:     filepath.Join("testdata", "invalid", "missing-frontmatter", "SKILL.md"),
			expected: commonerrors.ErrInvalid,
			message:  "missing YAML frontmatter",
		},
		{
			name:     "missing file",
			path:     filepath.Join("testdata", "missing", "SKILL.md"),
			expected: commonerrors.ErrNotFound,
			message:  "not found",
		},
		{
			name:     "directory passed as file",
			path:     filepath.Dir(validPath),
			expected: commonerrors.ErrInvalid,
			message:  "is not a file",
		},
		{
			name:     "directory name mismatch",
			path:     validPath,
			options:  []ParseSkillOption{WithSkillName("different")},
			expected: commonerrors.ErrInvalid,
			message:  "does not match requested skill name",
		},
		{
			name:     "directory matcher rejects name",
			path:     validPath,
			options:  []ParseSkillOption{WithSkillNameMatching(func(name string) bool { return name == "different" })},
			expected: commonerrors.ErrInvalid,
			message:  "does not match skill",
		},
		{
			name:     "frontmatter matcher rejects name",
			path:     validPath,
			options:  []ParseSkillOption{WithSkillMatching(func(frontmatter SkillFrontMatter) bool { return frontmatter.Name == "different" })},
			expected: commonerrors.ErrInvalid,
			message:  "frontmatter does not match",
		},
		{
			name:     "custom schema requires a licence",
			path:     validPath,
			options:  []ParseSkillOption{WithFrontmatterSchema(newCustomSchema(t))},
			expected: commonerrors.ErrInvalid,
			message:  "license",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			skill, err := ParseSkillFile(context.Background(), filesystem.NewStandardFileSystem(), test.path, test.options...)
			assert.Nil(t, skill)
			errortest.AssertError(t, err, test.expected)
			errortest.AssertErrorDescription(t, err, test.message)
		})
	}
}

func TestParseSkillFilesTestdata(t *testing.T) {
	t.Parallel()

	fsys := filesystem.NewStandardFileSystem()
	validPath := filepath.Join("testdata", "valid", "basic", "SKILL.md")
	paths := []string{
		filepath.Join("testdata", "invalid", "schema", "SKILL.md"),
		validPath,
		filepath.Join("testdata", "invalid", "missing-frontmatter", "SKILL.md"),
	}

	skills, err := ParseSkillFiles(context.Background(), fsys, paths, nil, KeepContent())
	require.NoError(t, err)
	require.Len(t, skills, 1)
	assert.Equal(t, validPath, skills[0].Location)
	require.NotNil(t, skills[0].Content)
	assert.Equal(t, "Use this valid skill.\n", *skills[0].Content)
}

func TestParseSkillsContextCancelled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	fsys := filesystem.NewStandardFileSystem()
	path := filepath.Join("testdata", "valid", "basic", "SKILL.md")

	_, err := ParseSkillFile(ctx, fsys, path)
	errortest.AssertError(t, err, commonerrors.ErrCancelled)

	_, err = ParseSkillFiles(ctx, fsys, []string{path})
	errortest.AssertError(t, err, commonerrors.ErrCancelled)

	_, err = ParseSkills(ctx, fsys, "testdata")
	errortest.AssertError(t, err, commonerrors.ErrCancelled)
}
