/*
 * Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package skills

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-faker/faker/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	"github.com/ARM-software/golang-utils/utils/filesystem"
)

func TestScanSkillsProjectAndUserNameCollisions(t *testing.T) {
	t.Parallel()

	fsys := filesystem.NewInMemoryFileSystem()
	projectRoot := "project-" + faker.UUIDHyphenated()
	userRoot := "home-" + faker.UUIDHyphenated()
	projectPath := filepath.Join(projectRoot, ".agents", "skills", "shared", "SKILL.md")
	compatPath := filepath.Join(projectRoot, ".claude", "skills", "compat", "SKILL.md")
	projectDuplicate := filepath.Join(projectRoot, ".claude", "skills", "alternate", "SKILL.md")
	userDuplicate := filepath.Join(userRoot, ".agents", "skills", "alternate", "SKILL.md")
	userPath := filepath.Join(userRoot, ".agents", "skills", "user-only", "SKILL.md")
	writeFSFile(t, fsys, projectPath, "---\nname: shared\ndescription: Project skill\n---\nBody\n")
	writeFSFile(t, fsys, compatPath, "---\nname: compat\ndescription: Compatibility skill\n---\nBody\n")
	writeFSFile(t, fsys, projectDuplicate, "---\nname: shared\ndescription: Other project skill\n---\nBody\n")
	writeFSFile(t, fsys, userDuplicate, "---\nname: shared\ndescription: User skill with the same name\n---\nBody\n")
	writeFSFile(t, fsys, userPath, "---\nname: user-only\ndescription: User skill\n---\nBody\n")

	scanned, err := ScanSkills(t.Context(), fsys, []DiscoveryOption{FromProject(projectRoot), WithUserRoot(userRoot)})
	require.NoError(t, err)
	require.Len(t, scanned, 3)
	assert.Equal(t, projectPath, scanned[0].Location)
	assert.Equal(t, compatPath, scanned[1].Location)
	assert.Equal(t, userPath, scanned[2].Location)
}

func TestScanSkillsDefaultsToUserHome(t *testing.T) {
	projectRoot := t.TempDir()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	userPath := filepath.Join(home, ".agents", "skills", "user-only", "SKILL.md")
	writeSkillFile(t, userPath, "user-only", "User skill")

	scanned, err := ScanSkills(t.Context(), filesystem.NewStandardFileSystem(), []DiscoveryOption{FromProject(projectRoot)})
	require.NoError(t, err)
	require.Len(t, scanned, 1)
	assert.Equal(t, userPath, scanned[0].Location)
}

func TestScanSkillsDiscoveryAndParsingFilters(t *testing.T) {
	t.Parallel()

	fsys := filesystem.NewInMemoryFileSystem()
	path := filepath.Join("repo", ".agents", "skills", "shared", "SKILL.md")
	writeFSFile(t, fsys, path, "---\nname: shared\ndescription: Shared skill\nlicense: MIT\n---\nBody\n")
	writeFSFile(t, fsys, filepath.Join("repo", ".agents", "skills", "shared-other", "SKILL.md"), "---\nname: shared-other\ndescription: Other shared skill\nlicense: Apache-2.0\n---\nBody\n")
	writeFSFile(t, fsys, filepath.Join("repo", ".agents", "skills", "other", "SKILL.md"), "---\nname: other\ndescription: Other skill\nlicense: MIT\n---\nBody\n")
	require.NoError(t, fsys.MkDirAll("home", 0o755))

	scanned, err := ScanSkills(t.Context(), fsys,
		[]DiscoveryOption{FromProject("repo"), WithUserRoot("home"), MatchingSkill(func(name string) bool {
			return strings.HasPrefix(name, "shared")
		})},
		WithSkillMatching(func(frontmatter SkillFrontMatter) bool {
			return frontmatter.License != nil && *frontmatter.License == "MIT"
		}),
		KeepContent(),
	)
	require.NoError(t, err)
	require.Len(t, scanned, 1)
	assert.Equal(t, path, scanned[0].Location)
	require.NotNil(t, scanned[0].Content)
	assert.Equal(t, "Body\n", *scanned[0].Content)
}

func TestScanSkillsSkipsUnparseableFixtures(t *testing.T) {
	t.Parallel()

	scanned, err := ScanSkills(t.Context(), filesystem.NewStandardFileSystem(),
		[]DiscoveryOption{FromProject("testdata"), WithUserRoot(t.TempDir())})
	require.NoError(t, err)
	require.Len(t, scanned, 2)
	assert.ElementsMatch(t, []string{
		filepath.Join("testdata", "valid", "basic", "SKILL.md"),
		filepath.Join("testdata", "invalid", "empty-body", "SKILL.md"),
	}, []string{scanned[0].Location, scanned[1].Location})
}

func TestScanSkillsContextCancelled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	scanned, err := ScanSkills(ctx, filesystem.NewStandardFileSystem(), []DiscoveryOption{FromProject("testdata")})
	assert.Empty(t, scanned)
	errortest.AssertError(t, err, commonerrors.ErrCancelled)
}
