// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package skills

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	"github.com/ARM-software/golang-utils/utils/filesystem"
)

func TestInstallSkillCopy(t *testing.T) {
	t.Parallel()

	registry := filesystem.NewInMemoryFileSystem()
	writeFSFile(t, registry, filepath.Join("registry", "demo", "SKILL.md"), "---\nname: demo\ndescription: demo skill\n---\nBody\n")
	writeFSFile(t, registry, filepath.Join("registry", "demo", "notes.txt"), "notes")
	writeFSFile(t, registry, filepath.Join("registry", "demo", "assets", "a.md"), "asset")
	projectFS := filesystem.NewInMemoryFileSystem()

	require.NoError(t, InstallSkill(context.Background(), registry, "registry", projectFS, "project", "demo", WithInstallMethod(" COPY ")))
	destination := filepath.Join("project", ".agents", "skills", "demo")
	assert.True(t, projectFS.Exists(filepath.Join(destination, "SKILL.md")))
	content, readErr := projectFS.ReadFile(filepath.Join(destination, "notes.txt"))
	require.NoError(t, readErr)
	assert.Equal(t, "notes", string(content))
	content, readErr = projectFS.ReadFile(filepath.Join(destination, "assets", "a.md"))
	require.NoError(t, readErr)
	assert.Equal(t, "asset", string(content))
}

func TestInstallSkillUnknownMethodFallsBackToCopy(t *testing.T) {
	t.Parallel()

	projectFS := filesystem.NewInMemoryFileSystem()
	err := InstallSkill(t.Context(), demoRegistry(t), "registry", projectFS, "project", "demo", WithInstallMethod("unknown"))
	require.NoError(t, err)
	assert.True(t, projectFS.Exists(filepath.Join("project", ".agents", "skills", "demo", "SKILL.md")))
}

func TestInstallSkillWithDiscoveryAndParsingOptions(t *testing.T) {
	t.Parallel()

	registry := filesystem.NewInMemoryFileSystem()
	writeFSFile(t, registry, filepath.Join("registry", "skills", "demo", "SKILL.md"),
		"---\nname: demo\ndescription: Demo skill\n---\nBody\n")
	writeFSFile(t, registry, filepath.Join("registry", "skills", "broken", "SKILL.md"), "Missing frontmatter\n")

	projectFS := filesystem.NewInMemoryFileSystem()
	err := InstallSkill(t.Context(), registry, "unused", projectFS, "project", "demo",
		WithCopy(),
		WithInstallDiscoveryOptions(FromRoot("registry")),
		WithParsingOptions(
			WithParseDiscoveryOptions(WithDiscoverySkillName("demo")),
			WithSkillMatching(func(frontmatter SkillFrontMatter) bool { return frontmatter.Description == "Demo skill" }),
		),
	)
	require.NoError(t, err)
	assert.True(t, projectFS.Exists(filepath.Join("project", ".agents", "skills", "demo", "SKILL.md")))

	err = InstallSkill(t.Context(), registry, "registry", filesystem.NewInMemoryFileSystem(), "project", "demo",
		WithCopy(),
		WithInstallDiscoveryOptions(WithDiscoverySkillName("demo")),
		WithParsingOptions(WithSkillMatching(func(SkillFrontMatter) bool { return false })),
	)
	errortest.AssertError(t, err, commonerrors.ErrNotFound)
}

func TestInstallSkillsWithDiscoveryAndParsingOptions(t *testing.T) {
	t.Parallel()

	registry := filesystem.NewInMemoryFileSystem()
	for _, name := range []string{"first", "second"} {
		directory := filesystem.FilePathJoin(registry, "registry", "skills", name)
		writeFSFile(t, registry, filesystem.FilePathJoin(registry, directory, "SKILL.md"),
			fmt.Sprintf("---\nname: %s\ndescription: Tool skill\nmetadata:\n  scope: tool\n---\nBody\n", name))
		writeFSFile(t, registry, filesystem.FilePathJoin(registry, directory, "references", "notes.md"), name)
	}
	writeFSFile(t, registry, filesystem.FilePathJoin(registry, "registry", "skills", "repo-only", "SKILL.md"),
		"---\nname: repo-only\ndescription: Repository skill\nmetadata:\n  scope: repo\n---\nBody\n")
	writeFSFile(t, registry, filesystem.FilePathJoin(registry, "registry", "skills", "excluded", "SKILL.md"), "Missing frontmatter\n")

	projectFS := filesystem.NewInMemoryFileSystem()
	err := InstallSkills(t.Context(), registry, "unused", projectFS, "project",
		WithCopy(),
		WithInstallDestinationRoot("installed"),
		WithInstallDiscoveryOptions(FromRoot("registry"), MatchingSkill(func(name string) bool { return name != "excluded" })),
		WithParsingOptions(WithSkillMatching(func(frontmatter SkillFrontMatter) bool { return frontmatter.Metadata["scope"] == "tool" })),
	)
	require.NoError(t, err)
	for _, name := range []string{"first", "second"} {
		destination := filesystem.FilePathJoin(projectFS, "project", "installed", name)
		assert.True(t, projectFS.Exists(filesystem.FilePathJoin(projectFS, destination, "SKILL.md")))
		content, err := projectFS.ReadFile(filesystem.FilePathJoin(projectFS, destination, "references", "notes.md"))
		require.NoError(t, err)
		assert.Equal(t, name, string(content))
	}
	assert.False(t, projectFS.Exists(filesystem.FilePathJoin(projectFS, "project", "installed", "repo-only")))
	assert.False(t, projectFS.Exists(filesystem.FilePathJoin(projectFS, "project", "installed", "excluded")))
}

func TestInstallSkillsNoMatches(t *testing.T) {
	t.Parallel()

	projectFS := filesystem.NewInMemoryFileSystem()
	err := InstallSkills(t.Context(), demoRegistry(t), "registry", projectFS, "project",
		WithCopy(), WithParsingOptions(WithSkillMatching(func(SkillFrontMatter) bool { return false })))
	require.NoError(t, err)
	assert.False(t, projectFS.Exists("project"))
}

func TestInstallSkillsRejectsAmbiguousSelectionBeforeWriting(t *testing.T) {
	t.Parallel()

	registry := demoRegistry(t)
	for _, group := range []string{"group-a", "group-b"} {
		writeFSFile(t, registry, filesystem.FilePathJoin(registry, "registry", group, "duplicate", "SKILL.md"),
			"---\nname: duplicate\ndescription: Duplicate skill\n---\nBody\n")
	}
	projectFS := filesystem.NewInMemoryFileSystem()
	err := InstallSkills(t.Context(), registry, "registry", projectFS, "project", WithCopy())
	errortest.AssertError(t, err, commonerrors.ErrConflict)
	assert.ErrorContains(t, err, `skill "duplicate" is ambiguous`)
	assert.False(t, projectFS.Exists("project"))
}

func TestInstallSkillSymlink(t *testing.T) {
	t.Parallel()

	registryRoot := t.TempDir()
	projectRoot := t.TempDir()
	writeSkillFile(t, filepath.Join(registryRoot, "registry", "demo", "SKILL.md"), "demo", "demo skill")
	projectFS := filesystem.NewStandardFileSystem()
	writeFSFile(t, projectFS, filepath.Join(registryRoot, "registry", "demo", "tool.txt"), "tool")

	registry, err := filesystem.NewOsBasePathFs(registryRoot)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, registry.Close()) })
	err = InstallSkill(context.Background(), registry, "registry", projectFS, projectRoot, "demo",
		WithRegistrySourceRoot(registryRoot), WithInstallDestinationRoot(filepath.Join(".custom", "skills")), WithSoftInstall())
	require.NoError(t, err)
	destination := filepath.Join(projectRoot, ".custom", "skills", "demo")
	info, statErr := projectFS.Lstat(destination)
	require.NoError(t, statErr)
	assert.NotZero(t, info.Mode()&os.ModeSymlink)
	content, err := projectFS.ReadFile(filepath.Join(destination, "tool.txt"))
	require.NoError(t, err)
	assert.Equal(t, "tool", string(content))
}

func TestInstallSkillUnsupportedSymlinkMode(t *testing.T) {
	t.Parallel()

	registryRoot := t.TempDir()
	writeSkillFile(t, filepath.Join(registryRoot, "registry", "demo", "SKILL.md"), "demo", "demo skill")

	err := InstallSkill(context.Background(), filesystem.NewStandardFileSystem(), filepath.Join(registryRoot, "registry"), filesystem.NewInMemoryFileSystem(), "project", "demo", WithRegistrySourceRoot(registryRoot))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "symlink")
}

func TestInstallSkillErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		project filesystem.FS
		setup   func(t *testing.T, project filesystem.FS)
		options []InstallOption
		skill   string
		check   func(t *testing.T, project filesystem.FS, err error)
	}{
		{
			name:    "destination conflict",
			project: filesystem.NewInMemoryFileSystem(),
			setup: func(t *testing.T, project filesystem.FS) {
				t.Helper()
				require.NoError(t, project.MkDirAll(filepath.Join("project", ".agents", "skills", "demo"), 0o755))
			},
			options: []InstallOption{WithCopy()},
			skill:   "demo",
			check: func(t *testing.T, _ filesystem.FS, err error) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "already exists")
			},
		},
		{
			name:    "path traversal rejected",
			project: filesystem.NewInMemoryFileSystem(),
			options: []InstallOption{WithCopy()},
			skill:   "../escape",
			check: func(t *testing.T, _ filesystem.FS, err error) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "is invalid")
			},
		},
		{
			name:    "ambiguous name",
			project: filesystem.NewInMemoryFileSystem(),
			options: []InstallOption{WithCopy()},
			skill:   "duplicate",
			check: func(t *testing.T, _ filesystem.FS, err error) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "ambiguous")
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			registry := demoRegistry(t)
			if test.name == "ambiguous name" {
				registry = filesystem.NewInMemoryFileSystem()
				writeFSFile(t, registry, filepath.Join("registry", "group-a", "duplicate", "SKILL.md"), "---\nname: duplicate\ndescription: one\n---\nBody\n")
				writeFSFile(t, registry, filepath.Join("registry", "group-b", "duplicate", "SKILL.md"), "---\nname: duplicate\ndescription: two\n---\nBody\n")
			}
			if test.setup != nil {
				test.setup(t, test.project)
			}

			err := InstallSkill(context.Background(), registry, "registry", test.project, "project", test.skill, test.options...)
			test.check(t, test.project, err)
		})
	}
}

func TestInstallSkillCleanupOnFailure(t *testing.T) {
	t.Parallel()

	registry := filesystem.NewInMemoryFileSystem()
	writeFSFile(t, registry, filepath.Join("registry", "demo", "SKILL.md"), "---\nname: demo\ndescription: demo\n---\nBody\n")
	writeFSFile(t, registry, filepath.Join("registry", "demo", "fail.txt"), "fail")
	for _, test := range []struct {
		name string
		wrap func(filesystem.FS) filesystem.FS
	}{
		{name: "staged", wrap: func(fsys filesystem.FS) filesystem.FS { return fsys }},
		{name: "direct", wrap: func(fsys filesystem.FS) filesystem.FS { return noTempDirFS{FS: fsys} }},
	} {
		t.Run(test.name, func(t *testing.T) {
			base := filesystem.NewInMemoryFileSystem()
			projectFS := test.wrap(&failingWriteFS{FS: base, failSubstring: "fail.txt"})

			err := InstallSkill(t.Context(), registry, "registry", projectFS, "project", "demo", WithCopy())
			require.ErrorContains(t, err, "forced write failure")
			entries, lsErr := projectFS.Ls(filepath.Join("project", ".agents", "skills"))
			require.NoError(t, lsErr)
			assert.Empty(t, entries)
		})
	}
}

func TestInstallSkillCopyWithoutTempDirPermission(t *testing.T) {
	t.Parallel()

	registry := demoRegistry(t)
	projectFS := noTempDirFS{FS: filesystem.NewInMemoryFileSystem()}
	err := InstallSkill(t.Context(), registry, "registry", projectFS, "project", "demo", WithCopy())
	require.NoError(t, err)
	assert.True(t, projectFS.Exists(filepath.Join("project", ".agents", "skills", "demo", "SKILL.md")))
}

func TestInstallSkillRejectsInvalidRegistry(t *testing.T) {
	t.Parallel()

	for _, root := range []string{
		filepath.Join("testdata", "invalid", "schema"),
		filepath.Join("testdata", "invalid", "empty-body"),
		filepath.Join("testdata", "valid", "basic"),
	} {
		t.Run(filepath.Base(root), func(t *testing.T) {
			t.Parallel()

			err := InstallSkill(context.Background(), filesystem.NewStandardFileSystem(), root,
				filesystem.NewInMemoryFileSystem(), "project", "valid-skill", WithCopy())
			errortest.AssertError(t, err, commonerrors.ErrInvalid)
			errortest.AssertErrorDescription(t, err, "registry contains invalid skills")
		})
	}
}

type failingWriteFS struct {
	filesystem.FS
	failSubstring string
}

type noTempDirFS struct {
	filesystem.FS
}

func (noTempDirFS) TempDir(string, string) (string, error) {
	return "", os.ErrPermission
}

func (fs *failingWriteFS) CreateFile(filename string) (filesystem.File, error) {
	if strings.Contains(filename, fs.failSubstring) {
		return nil, errors.New("forced write failure")
	}
	return fs.FS.CreateFile(filename)
}

func demoRegistry(t *testing.T) filesystem.FS {
	t.Helper()
	registry := filesystem.NewInMemoryFileSystem()
	writeFSFile(t, registry, filepath.Join("registry", "demo", "SKILL.md"), "---\nname: demo\ndescription: demo skill\n---\nBody\n")
	return registry
}

func writeSkillFile(t *testing.T, filename, name, description string) {
	t.Helper()
	writeFSFile(t, filesystem.NewStandardFileSystem(), filename, "---\nname: "+name+"\ndescription: "+description+"\n---\nBody\n")
}
