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

	"github.com/ARM-software/golang-utils/utils/filesystem"
)

func TestDiscoverSkillsProjectScope(t *testing.T) {
	t.Parallel()

	fsys := filesystem.NewInMemoryFileSystem()
	repoName := faker.Word()
	skillName := strings.ToLower(faker.Word())
	deepSkillName := strings.ToLower(faker.Word())
	writeFSFile(t, fsys, filepath.Join(repoName, "SKILL.md"), "---\nname: root\ndescription: root\n---\nBody\n")
	writeFSFile(t, fsys, filepath.Join(repoName, ".claude", "skills", skillName, "SKILL.md"), "---\nname: alpha\ndescription: alpha\n---\nBody\n")
	writeFSFile(t, fsys, filepath.Join(repoName, "skills", "one", "two", deepSkillName, "SKILL.md"), "---\nname: three\ndescription: three\n---\nBody\n")

	paths, err := DiscoverSkills(context.Background(), fsys, FromProject(repoName))
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{
		filepath.Join(repoName, ".claude", "skills", skillName, "SKILL.md"),
		filepath.Join(repoName, "SKILL.md"),
		filepath.Join(repoName, "skills", "one", "two", deepSkillName, "SKILL.md"),
	}, paths)
}

func TestDiscoverSkillsUserScope(t *testing.T) {
	t.Parallel()

	fsys := filesystem.NewInMemoryFileSystem()
	homeName := faker.Word()
	sharedSkillName := strings.ToLower(faker.Word())
	userSkillName := strings.ToLower(faker.Word())
	writeFSFile(t, fsys, filepath.Join(homeName, ".agents", "skills", sharedSkillName, "SKILL.md"), "---\nname: shared\ndescription: shared\n---\nBody\n")
	writeFSFile(t, fsys, filepath.Join(homeName, ".claude", "skills", userSkillName, "SKILL.md"), "---\nname: user\ndescription: user\n---\nBody\n")

	paths, err := DiscoverSkills(context.Background(), fsys, WithUserRoot(homeName), FromUser())
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{
		filepath.Join(homeName, ".agents", "skills", sharedSkillName, "SKILL.md"),
		filepath.Join(homeName, ".claude", "skills", userSkillName, "SKILL.md"),
	}, paths)
}

func TestDiscoverSkillsDeclaredPaths(t *testing.T) {
	t.Parallel()

	fsys := filesystem.NewInMemoryFileSystem()
	writeFSFile(t, fsys, filepath.Join("repo", "skills.sh.json"), `{"paths":["custom/declared"]}`)
	writeFSFile(t, fsys, filepath.Join("repo", "custom", "declared", "demo", "SKILL.md"), "---\nname: demo\ndescription: demo\n---\nBody\n")

	paths, err := DiscoverSkills(context.Background(), fsys, FromProject("repo"))
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{filepath.Join("repo", "custom", "declared", "demo", "SKILL.md")}, paths)
}

func TestDiscoverSkillsFallbackRecursiveSearch(t *testing.T) {
	t.Parallel()

	fsys := filesystem.NewInMemoryFileSystem()
	writeFSFile(t, fsys, filepath.Join("repo", "misc", "tools", "demo", "SKILL.md"), "---\nname: demo\ndescription: demo\n---\nBody\n")

	paths, err := DiscoverSkills(context.Background(), fsys, FromProject("repo"))
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{filepath.Join("repo", "misc", "tools", "demo", "SKILL.md")}, paths)
}

func TestDiscoverSkillsTestdata(t *testing.T) {
	t.Parallel()

	fsys := filesystem.NewStandardFileSystem()

	paths, err := DiscoverSkills(context.Background(), fsys, FromProject("testdata"))
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{
		filepath.Join("testdata", "invalid", "empty-body", "SKILL.md"),
		filepath.Join("testdata", "invalid", "missing-frontmatter", "SKILL.md"),
		filepath.Join("testdata", "invalid", "schema", "SKILL.md"),
		filepath.Join("testdata", "valid", "basic", "SKILL.md"),
	}, paths)

}

func TestDiscoverSkillsSkillNameFiltering(t *testing.T) {
	t.Parallel()

	fsys := filesystem.NewInMemoryFileSystem()
	repoName := faker.Word()
	alphaSkillName := strings.ToLower(faker.Word())
	betaSkillName := strings.ToLower(faker.Word())
	writeFSFile(t, fsys, filepath.Join(repoName, ".claude", "skills", alphaSkillName, "SKILL.md"), "---\nname: alpha\ndescription: alpha\n---\nBody\n")
	writeFSFile(t, fsys, filepath.Join(repoName, ".claude", "skills", betaSkillName, "SKILL.md"), "---\nname: beta\ndescription: beta\n---\nBody\n")

	paths, err := DiscoverSkills(context.Background(), fsys, FromProject(repoName), MatchingSkill(func(name string) bool { return strings.EqualFold(name, betaSkillName) }))
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{filepath.Join(repoName, ".claude", "skills", betaSkillName, "SKILL.md")}, paths)
}

func TestSkillClientNameFromRelativePath(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "claude", SkillClientNameFromRelativePath(".claude/skills"))
	assert.Equal(t, "posit", SkillClientNameFromRelativePath(".posit/assistant/skills"))
	assert.Equal(t, "agents", SkillClientNameFromRelativePath(".agents/skills"))
	assert.Equal(t, "", SkillClientNameFromRelativePath(""))
}
