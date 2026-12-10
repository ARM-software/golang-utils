// Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package skills

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	"github.com/ARM-software/golang-utils/utils/filesystem"
)

func TestSyncSkillsReplacesOnlySkills(t *testing.T) {
	t.Parallel()

	registry := demoRegistry(t)
	projectFS := filesystem.NewInMemoryFileSystem()
	root := filesystem.FilePathJoin(projectFS, "project", "mirror")
	for _, name := range []string{"demo", "stale"} {
		writeFSFile(t, projectFS, filesystem.FilePathJoin(projectFS, root, name, "SKILL.md"), "old instructions")
	}
	writeFSFile(t, projectFS, filesystem.FilePathJoin(projectFS, root, "demo", "obsolete.txt"), "old asset")
	writeFSFile(t, projectFS, filesystem.FilePathJoin(projectFS, root, "notes", "readme.md"), "unrelated")
	writeFSFile(t, projectFS, filesystem.FilePathJoin(projectFS, root, ".keep"), "mirror marker")
	options := []InstallOption{WithCopy(), WithInstallDestinationRoot("mirror")}

	require.NoError(t, SyncSkills(t.Context(), registry, "registry", projectFS, "project", options...))
	content, err := projectFS.ReadFile(filesystem.FilePathJoin(projectFS, root, "demo", "SKILL.md"))
	require.NoError(t, err)
	assert.Contains(t, string(content), "description: demo skill")
	assert.False(t, projectFS.Exists(filesystem.FilePathJoin(projectFS, root, "demo", "obsolete.txt")))
	assert.False(t, projectFS.Exists(filesystem.FilePathJoin(projectFS, root, "stale")))

	require.NoError(t, SyncSkills(t.Context(), registry, "registry", projectFS, "project",
		append(options, WithParsingOptions(WithSkillMatching(func(SkillFrontMatter) bool { return false })))...))
	assert.False(t, projectFS.Exists(filesystem.FilePathJoin(projectFS, root, "demo")))
	assert.True(t, projectFS.Exists(filesystem.FilePathJoin(projectFS, root, "notes", "readme.md")))
	assert.True(t, projectFS.Exists(filesystem.FilePathJoin(projectFS, root, ".keep")))
}

func TestSyncSkillsRejectsSourceInsideDestination(t *testing.T) {
	t.Parallel()

	files := filesystem.NewInMemoryFileSystem()
	root := filesystem.FilePathJoin(files, "project", "mirror")
	original := filesystem.FilePathJoin(files, root, "demo", "SKILL.md")
	writeFSFile(t, files, original, "---\nname: demo\ndescription: source skill\n---\nBody\n")

	err := SyncSkills(t.Context(), files, root, files, "project", WithCopy(), WithInstallDestinationRoot("mirror"))
	errortest.AssertError(t, err, commonerrors.ErrInvalid)
	assert.True(t, files.Exists(original))
}

func TestSyncSkillsUnlinksWithoutRemovingSource(t *testing.T) {
	t.Parallel()

	files := filesystem.NewStandardFileSystem()
	registryRoot, project := t.TempDir(), t.TempDir()
	original := filesystem.FilePathJoin(files, registryRoot, "demo", "SKILL.md")
	writeSkillFile(t, original, "demo", "source skill")
	link := filesystem.FilePathJoin(files, project, SkillsShProjectSkillsDir, "demo")
	options := []InstallOption{WithRegistrySourceRoot(registryRoot), WithSoftInstall()}
	require.NoError(t, SyncSkills(t.Context(), files, registryRoot, files, project, options...))
	require.NoError(t, SyncSkills(t.Context(), files, registryRoot, files, project, options...))
	assert.True(t, files.Exists(original))
	info, err := files.Lstat(link)
	require.NoError(t, err)
	assert.True(t, filesystem.IsSymLink(info))

	require.NoError(t, files.RemoveWithContext(t.Context(), filesystem.FilePathDir(files, original)))
	require.NoError(t, SyncSkills(t.Context(), files, registryRoot, files, project, options...))
	_, err = files.Lstat(link)
	assert.Error(t, err, "sync should remove the dangling link")
}

func TestSyncSkillsRejectsRelativeDiskSourceInsideDestination(t *testing.T) {
	registry := filesystem.NewStandardFileSystem()
	projectFS := filesystem.NewStandardFileSystem()
	project := t.TempDir()
	workingDirectory := filesystem.FilePathJoin(registry, project, "mirror", "nested")
	source := filesystem.FilePathJoin(registry, workingDirectory, "registry")
	original := filesystem.FilePathJoin(registry, source, "demo", "SKILL.md")
	writeSkillFile(t, original, "demo", "Source skill")
	t.Chdir(workingDirectory)

	err := SyncSkills(t.Context(), registry, "registry", projectFS, project, WithCopy(), WithInstallDestinationRoot("mirror"))
	errortest.AssertError(t, err, commonerrors.ErrInvalid)
	assert.True(t, registry.Exists(original))
}
