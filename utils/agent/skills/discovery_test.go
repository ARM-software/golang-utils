// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package skills

import (
	"context"
	"fmt"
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

func TestDiscoverSkillFilesSymlinkPolicy(t *testing.T) {
	t.Parallel()

	fsys := filesystem.NewStandardFileSystem()
	root, external := t.TempDir(), t.TempDir()
	target := filesystem.FilePathJoin(fsys, external, "bundle", "SKILL.md")
	writeSkillFile(t, target, "bundle", "External skill")
	ordinary := filesystem.FilePathJoin(fsys, root, "ordinary", "SKILL.md")
	writeSkillFile(t, ordinary, "ordinary", "Ordinary skill")
	linkedDir := filesystem.FilePathJoin(fsys, root, "linked-dir")
	linkedFile := filesystem.FilePathJoin(fsys, root, "linked-file", "SKILL.md")
	require.NoError(t, fsys.MkDirAll(filesystem.FilePathDir(fsys, linkedFile), 0o755))
	require.NoError(t, fsys.Symlink(filesystem.FilePathDir(fsys, target), linkedDir))
	require.NoError(t, fsys.Symlink(target, linkedFile))
	require.NoError(t, fsys.Symlink(root, filesystem.FilePathJoin(fsys, root, "loop")))
	require.NoError(t, fsys.Symlink(filesystem.FilePathJoin(fsys, external, "missing"), filesystem.FilePathJoin(fsys, root, "dangling")))

	discovered, err := DiscoverSkillFilesWithinRoot(t.Context(), fsys, FromRoot(root))
	require.NoError(t, err)
	assert.Equal(t, []string{ordinary}, discovered)

	discovered, err = DiscoverSkillFilesWithinRoot(t.Context(), fsys, FromRoot(root), FollowSymlink())
	require.NoError(t, err)
	assert.Equal(t, []string{filesystem.FilePathJoin(fsys, linkedDir, "SKILL.md"), linkedFile, ordinary}, discovered)

	discovered, err = DiscoverSkillFilesWithinRoot(t.Context(), fsys, FromRoot(root), FollowSymlink(), DoNotFollowSymlink())
	require.NoError(t, err)
	assert.Equal(t, []string{ordinary}, discovered)

	discovered, err = DiscoverSkills(t.Context(), fsys, FromProject(linkedDir))
	require.NoError(t, err)
	assert.Empty(t, discovered)
	discovered, err = DiscoverSkills(t.Context(), fsys, FromProject(linkedDir), FollowSymlink())
	require.NoError(t, err)
	assert.Equal(t, []string{filesystem.FilePathJoin(fsys, linkedDir, "SKILL.md")}, discovered)
}

func TestDiscoverProjectSkillsDoesNotImplicitlyFollowCandidateParents(t *testing.T) {
	t.Parallel()

	fsys := filesystem.NewStandardFileSystem()
	root, external := t.TempDir(), t.TempDir()
	writeSkillFile(t, filesystem.FilePathJoin(fsys, external, "skills", "remote", "SKILL.md"), "remote", "External skill")
	require.NoError(t, fsys.Symlink(external, filesystem.FilePathJoin(fsys, root, ".agents")))

	discovered, err := DiscoverSkills(t.Context(), fsys, FromProject(root))
	require.NoError(t, err)
	assert.Empty(t, discovered)
	discovered, err = DiscoverSkills(t.Context(), fsys, FromProject(root), FollowSymlink())
	require.NoError(t, err)
	assert.Equal(t, []string{filesystem.FilePathJoin(fsys, root, ".agents", "skills", "remote", "SKILL.md")}, discovered)
}

func TestDiscoverSkillsExcludesGitAndNodeModules(t *testing.T) {
	t.Parallel()

	fsys := filesystem.NewInMemoryFileSystem()
	const root = "repository"
	var expected []string
	for _, fixture := range []struct {
		directory string
		excluded  bool
	}{
		{".git/root-skill", true},
		{"node_modules/root-skill", true},
		{"nested/.git/nested-skill", true},
		{"nested/node_modules/nested-skill", true},
		{".github/visible-skill", false},
		{"nested/node_modules_backup/visible-skill", false},
	} {
		directory := filesystem.FilePathFromSlash(fsys, fixture.directory)
		path := filesystem.FilePathJoin(fsys, root, directory, "SKILL.md")
		content := fmt.Sprintf("---\nname: %s\ndescription: Discovery fixture\n---\nBody\n", filesystem.FilePathBase(fsys, directory))
		writeFSFile(t, fsys, path, content)
		if !fixture.excluded {
			expected = append(expected, path)
		}
	}

	discovered, err := DiscoverSkillFilesWithinRoot(t.Context(), fsys, FromRoot(root))
	require.NoError(t, err)
	assert.ElementsMatch(t, expected, discovered)

	projectSkills, err := DiscoverSkills(t.Context(), fsys, FromProject(root))
	require.NoError(t, err)
	assert.ElementsMatch(t, expected, projectSkills)

	for _, directory := range []string{".git", "node_modules"} {
		excludedRoot := filesystem.FilePathJoin(fsys, root, directory)
		discovered, err := DiscoverSkillFilesWithinRoot(t.Context(), fsys, FromRoot(excludedRoot))
		require.NoError(t, err)
		assert.Empty(t, discovered, "excluded root %s", excludedRoot)
	}
}

func TestDiscoverSkillFilesAppliesExclusionsAcrossSymlinks(t *testing.T) {
	t.Parallel()

	fsys := filesystem.NewStandardFileSystem()
	root, external := t.TempDir(), t.TempDir()
	linked := filesystem.FilePathJoin(fsys, root, "linked")
	writeSkillFile(t, filesystem.FilePathJoin(fsys, external, "allowed", "SKILL.md"), "allowed", "Visible skill")
	writeSkillFile(t, filesystem.FilePathJoin(fsys, external, ".git", "nested", "SKILL.md"), "nested", "Excluded through a link")
	writeSkillFile(t, filesystem.FilePathJoin(fsys, external, "node_modules", "nested", "SKILL.md"), "nested", "Excluded through a link")
	writeSkillFile(t, filesystem.FilePathJoin(fsys, root, "node_modules", "local", "SKILL.md"), "local", "Excluded locally")
	require.NoError(t, fsys.Symlink(external, linked))
	require.NoError(t, fsys.Symlink(external, filesystem.FilePathJoin(fsys, root, ".git")))
	require.NoError(t, fsys.Symlink(external, filesystem.FilePathJoin(fsys, external, "cycle")))

	discovered, err := DiscoverSkillFilesWithinRoot(t.Context(), fsys, FromRoot(root), FollowSymlink())
	require.NoError(t, err)
	assert.Equal(t, []string{filesystem.FilePathJoin(fsys, linked, "allowed", "SKILL.md")}, discovered)
}

func TestSkillClientNameFromRelativePath(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "claude", SkillClientNameFromRelativePath(".claude/skills"))
	assert.Equal(t, "posit", SkillClientNameFromRelativePath(".posit/assistant/skills"))
	assert.Equal(t, "agents", SkillClientNameFromRelativePath(".agents/skills"))
	assert.Equal(t, "", SkillClientNameFromRelativePath(""))
}
