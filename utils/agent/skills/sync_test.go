// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package skills

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	"github.com/ARM-software/golang-utils/utils/filesystem"
)

func TestSyncSkillsReplacesOnlySkills(t *testing.T) {
	t.Parallel()

	for _, registryType := range filesystem.GeneralPurposeTestFileSystemTypes {
		for _, projectType := range filesystem.GeneralPurposeTestFileSystemTypes {
			t.Run(registryType.String()+"_to_"+projectType.String(), func(t *testing.T) {
				registry, registryBase := newSyncTestFilesystem(t, registryType)
				projectFS, projectBase := newSyncTestFilesystem(t, projectType)
				registryRoot := filesystem.FilePathJoin(registry, registryBase, "registry")
				project := filesystem.FilePathJoin(projectFS, projectBase, "project")
				testSyncSkillsReplacesOnlySkills(t, registry, registryRoot, projectFS, project)
			})
		}
	}
}

func TestSyncSkillsDoesNotLockDuringDiscovery(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	registry := demoRegistry(t)
	projectFS := filesystem.NewInMemoryFileSystem()
	discovering := make(chan struct{})
	resume := make(chan struct{})
	first := make(chan error, 1)
	go func() {
		first <- SyncSkills(ctx, registry, "registry", projectFS, "project", WithCopy(),
			WithParsingOptions(WithSkillMatching(func(SkillFrontMatter) bool {
				close(discovering)
				select {
				case <-resume:
					return true
				case <-ctx.Done():
					return false
				}
			})))
	}()
	select {
	case <-discovering:
	case err := <-first:
		t.Fatalf("first sync completed before filtering: %v", err)
	case <-ctx.Done():
		t.Fatal("first sync did not reach filtering")
	}

	second := make(chan error, 1)
	go func() {
		second <- SyncSkills(ctx, registry, "registry", projectFS, "project", WithCopy())
	}()
	select {
	case err := <-second:
		require.NoError(t, err)
	case <-ctx.Done():
		t.Fatal("second sync could not complete while first sync was filtering")
	}
	close(resume)

	select {
	case err := <-first:
		require.NoError(t, err)
	case <-ctx.Done():
		t.Fatal("first sync did not complete")
	}
}

func TestSyncSkillsLocksOnlyTheDestinationFilesystem(t *testing.T) {
	t.Parallel()

	for _, fsType := range filesystem.GeneralPurposeTestFileSystemTypes {
		t.Run(fsType.String(), func(t *testing.T) {
			registry := demoRegistry(t)
			projectFS, base := newSyncTestFilesystem(t, fsType)
			otherFS, otherBase := newSyncTestFilesystem(t, fsType)
			project := filesystem.FilePathJoin(projectFS, base, "project")
			otherProject := filesystem.FilePathJoin(otherFS, otherBase, "project")
			options := []InstallOption{WithCopy(), WithInstallDestinationRoot("mirror")}

			unlock, err := lockSyncDestination(t.Context(), projectFS, project)
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, unlock()) })

			independent, cancelIndependent := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancelIndependent()
			require.NoError(t, SyncSkills(independent, registry, "registry", otherFS, otherProject, options...))

			waitingFS := projectFS
			if fsType == filesystem.StandardFS {
				waitingFS = filesystem.NewStandardFileSystem()
			}
			waiting, cancelWaiting := context.WithTimeout(t.Context(), 100*time.Millisecond)
			defer cancelWaiting()
			err = SyncSkills(waiting, registry, "registry", waitingFS, project, options...)
			errortest.AssertError(t, err, commonerrors.ErrTimeout)
			assert.False(t, projectFS.Exists(filesystem.FilePathJoin(projectFS, project, "mirror", "demo")))
		})
	}
}

func testSyncSkillsReplacesOnlySkills(t *testing.T, registry filesystem.FS, registryRoot string, projectFS filesystem.FS, project string) {
	t.Helper()

	const instructions = "---\nname: demo\ndescription: Demo skill\n---\nInstructions\n"
	source := filesystem.FilePathJoin(registry, registryRoot, "demo")
	writeFSFile(t, registry, filesystem.FilePathJoin(registry, source, "SKILL.md"), instructions)
	writeFSFile(t, registry, filesystem.FilePathJoin(registry, source, "references", "guide.md"), "Supporting material")

	root := filesystem.FilePathJoin(projectFS, project, "mirror")
	for _, name := range []string{"demo", "stale"} {
		writeFSFile(t, projectFS, filesystem.FilePathJoin(projectFS, root, name, "SKILL.md"), "old instructions")
	}
	writeFSFile(t, projectFS, filesystem.FilePathJoin(projectFS, root, "demo", "obsolete.txt"), "old asset")
	writeFSFile(t, projectFS, filesystem.FilePathJoin(projectFS, root, "notes", "readme.md"), "unrelated")
	writeFSFile(t, projectFS, filesystem.FilePathJoin(projectFS, root, ".keep"), "mirror marker")
	options := []InstallOption{WithCopy(), WithInstallDestinationRoot("mirror")}

	require.NoError(t, SyncSkills(t.Context(), registry, registryRoot, projectFS, project, options...))
	content, err := projectFS.ReadFile(filesystem.FilePathJoin(projectFS, root, "demo", "SKILL.md"))
	require.NoError(t, err)
	assert.Equal(t, instructions, string(content))
	resource, err := projectFS.ReadFile(filesystem.FilePathJoin(projectFS, root, "demo", "references", "guide.md"))
	require.NoError(t, err)
	assert.Equal(t, "Supporting material", string(resource))
	assert.False(t, projectFS.Exists(filesystem.FilePathJoin(projectFS, root, "demo", "obsolete.txt")))
	assert.False(t, projectFS.Exists(filesystem.FilePathJoin(projectFS, root, "stale")))

	require.NoError(t, SyncSkills(t.Context(), registry, registryRoot, projectFS, project,
		append(options, WithParsingOptions(WithSkillMatching(func(SkillFrontMatter) bool { return false })))...))
	assert.False(t, projectFS.Exists(filesystem.FilePathJoin(projectFS, root, "demo")))
	assert.True(t, projectFS.Exists(filesystem.FilePathJoin(projectFS, root, "notes", "readme.md")))
	assert.True(t, projectFS.Exists(filesystem.FilePathJoin(projectFS, root, ".keep")))
	assert.True(t, registry.Exists(filesystem.FilePathJoin(registry, source, "SKILL.md")))
}

func TestSyncSkillsRejectsSourceInsideDestination(t *testing.T) {
	t.Parallel()

	for _, fsType := range filesystem.GeneralPurposeTestFileSystemTypes {
		t.Run(fsType.String(), func(t *testing.T) {
			files, base := newSyncTestFilesystem(t, fsType)
			project := filesystem.FilePathJoin(files, base, "project")
			root := filesystem.FilePathJoin(files, project, "mirror")
			original := filesystem.FilePathJoin(files, root, "demo", "SKILL.md")
			writeFSFile(t, files, original, "---\nname: demo\ndescription: Source skill\n---\nBody\n")

			err := SyncSkills(t.Context(), files, root, files, project, WithCopy(), WithInstallDestinationRoot("mirror"))
			errortest.AssertError(t, err, commonerrors.ErrInvalid)
			assert.True(t, files.Exists(original))
		})
	}
}

func newSyncTestFilesystem(t *testing.T, fsType filesystem.FilesystemType) (filesystem.FS, string) {
	t.Helper()

	switch fsType {
	case filesystem.StandardFS:
		return filesystem.NewStandardFileSystem(), t.TempDir()
	case filesystem.OsBasePathFS:
		files, err := filesystem.NewOsBasePathFs(t.TempDir())
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, files.Close()) })
		return files, "."
	default:
		require.Equal(t, filesystem.InMemoryFS, fsType)
		return filesystem.NewInMemoryFileSystem(), "."
	}
}

func TestSyncSkillsUnlinksWithoutRemovingSource(t *testing.T) {
	t.Parallel()

	for _, fsType := range []filesystem.FilesystemType{filesystem.StandardFS, filesystem.OsBasePathFS} {
		t.Run(fsType.String(), func(t *testing.T) {
			host := filesystem.NewStandardFileSystem()
			base := t.TempDir()
			registryRoot := filesystem.FilePathJoin(host, base, "registry")
			original := filesystem.FilePathJoin(host, registryRoot, "demo", "SKILL.md")
			writeSkillFile(t, original, "demo", "Source skill")

			projectFS := host
			project := filesystem.FilePathJoin(host, base, "project")
			if fsType == filesystem.OsBasePathFS {
				rooted, err := filesystem.NewOsBasePathFs(base)
				require.NoError(t, err)
				t.Cleanup(func() { require.NoError(t, rooted.Close()) })
				projectFS, project = rooted, "project"
			}
			link := filesystem.FilePathJoin(projectFS, project, SkillsShProjectSkillsDir, "demo")
			options := []InstallOption{WithRegistrySourceRoot(registryRoot), WithSoftInstall()}
			err := SyncSkills(t.Context(), host, registryRoot, projectFS, project, options...)
			if commonerrors.Any(err, commonerrors.ErrNotImplemented, commonerrors.ErrForbidden, commonerrors.ErrUnsupported) {
				t.Skipf("symbolic links are unavailable: %v", err)
			}
			require.NoError(t, err)
			require.NoError(t, SyncSkills(t.Context(), host, registryRoot, projectFS, project, options...))
			assert.True(t, host.Exists(original))
			info, err := projectFS.Lstat(link)
			require.NoError(t, err)
			assert.True(t, filesystem.IsSymLink(info))

			require.NoError(t, host.RemoveWithContext(t.Context(), filesystem.FilePathDir(host, original)))
			require.NoError(t, SyncSkills(t.Context(), host, registryRoot, projectFS, project, options...))
			_, err = projectFS.Lstat(link)
			errortest.AssertError(t, err, commonerrors.ErrNotFound)
		})
	}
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
