// Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package skills

import (
	"context"
	"os"

	"github.com/sasha-s/go-deadlock"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/filesystem"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
	"github.com/ARM-software/golang-utils/utils/reflection"
)

// syncSkillsMu serialises synchronisation within a single Go process.
// go-deadlock reports potential locking errors; it does not provide a file lock
// or coordinate separate processes using the same destination.
var syncSkillsMu deadlock.Mutex

// SyncSkills discovers and validates the selected registry skills, removes the
// existing skill directories and links under the destination, and installs the
// selection. Other entries, such as a .keep file, are preserved. An empty
// selection removes existing skills. Use a destination managed by the caller:
// a removal or installation failure can leave it partially synchronised.
func SyncSkills(ctx context.Context, registry filesystem.FS, registryRoot string, projectFS filesystem.FS, projectPath string, options ...InstallOption) error {
	syncSkillsMu.Lock()
	defer syncSkillsMu.Unlock()
	if err := validateInstallRequest(ctx, registry, projectFS, projectPath); err != nil {
		return err
	}
	config := WithInstallOptions(options...)
	destination, err := syncDestination(projectFS, projectPath, config.destinationRoot())
	if err != nil {
		return err
	}
	matches, discoveredRoot, err := discoverInstallSkills(ctx, registry, registryRoot, config, nil)
	if err != nil {
		return err
	}
	sources := collection.Map(matches, func(skill *Skill) string {
		return skill.Directory
	})
	sources = append(sources, discoveredRoot)
	if err := checkSyncSources(ctx, registry, sources, projectFS, destination); err != nil {
		return err
	}
	if err := removeSyncedSkills(ctx, projectFS, destination); err != nil {
		return err
	}
	return installDiscoveredSkills(ctx, registry, projectFS, projectPath, matches, config)
}

func syncDestination(projectFS filesystem.FS, projectPath, destinationRoot string) (string, error) {
	project := filesystem.FilePathClean(projectFS, projectPath)
	root := filesystem.FilePathClean(projectFS, destinationRoot)
	if root == "." || !filesystem.PathContains(".", filesystem.FilePathToPlatformPathSeparator(projectFS, root)) {
		return "", commonerrors.Newf(commonerrors.ErrInvalid, "sync destination %q must be a subdirectory of project %q", destinationRoot, projectPath)
	}
	destination := filesystem.FilePathJoin(projectFS, project, root)
	for current := destination; current != project; current = filesystem.FilePathDir(projectFS, current) {
		info, err := projectFS.Lstat(current)
		if filesystem.IsPathNotExist(err) || commonerrors.Any(err, commonerrors.ErrNotFound) {
			continue
		}
		if err != nil {
			return "", err
		}
		if !info.IsDir() || filesystem.IsSymLink(info) {
			return "", commonerrors.Newf(commonerrors.ErrInvalid, "sync destination component %q is not a regular directory", current)
		}
	}
	return destination, nil
}

func checkSyncSources(ctx context.Context, registry filesystem.FS, sources []string, projectFS filesystem.FS, destination string) error {
	destinationInfo, err := projectFS.Lstat(destination)
	if filesystem.IsPathNotExist(err) || commonerrors.Any(err, commonerrors.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return collection.EachSlice(sources, func(source string) error {
		if reflection.IsEmpty(source) {
			return nil
		}
		check := func(current string) error {
			info, err := registry.Stat(current)
			if err != nil {
				return err
			}
			if (registry == projectFS && current == destination) || os.SameFile(info, destinationInfo) {
				return commonerrors.Newf(commonerrors.ErrInvalid, "skill source %q is inside sync destination %q", source, destination)
			}
			return nil
		}
		if registry.GetType() == filesystem.StandardFS || filesystem.FilePathIsAbs(registry, source) {
			return registry.WalkUp(ctx, source, func(current string) (bool, error) {
				return false, check(current)
			})
		}
		// WalkUp resolves relative paths against the process's working directory.
		// Relative paths in virtual filesystems may only exist in their own namespace.
		for current := filesystem.FilePathClean(registry, source); ; {
			if err := parallelisation.DetermineContextError(ctx); err != nil {
				return err
			}
			if err := check(current); err != nil {
				return err
			}
			parent := filesystem.FilePathDir(registry, current)
			if parent == current {
				return nil
			}
			current = parent
		}
	})
}

func removeSyncedSkills(ctx context.Context, projectFS filesystem.FS, destination string) error {
	if !projectFS.Exists(destination) {
		return nil
	}
	entries, err := projectFS.Ls(destination)
	if err != nil {
		return err
	}
	return collection.EachSlice(entries, func(name string) error {
		if !skillNamePattern.MatchString(name) {
			return nil
		}
		path := filesystem.FilePathJoin(projectFS, destination, name)
		isSkill, err := isSyncedSkill(projectFS, path, name)
		if err != nil || !isSkill {
			return err
		}
		return projectFS.RemoveWithContext(ctx, path)
	})
}

func isSyncedSkill(projectFS filesystem.FS, path, name string) (bool, error) {
	info, err := projectFS.Lstat(path)
	if err != nil {
		return false, err
	}
	if filesystem.IsSymLink(info) {
		target, err := projectFS.Readlink(path)
		return err == nil && filesystem.FilePathBase(projectFS, target) == name, err
	}
	if !info.IsDir() {
		return false, nil
	}
	entries, err := projectFS.Lls(path)
	if err != nil {
		return false, err
	}
	return collection.AnyFunc(entries, func(entry os.FileInfo) bool {
		return entry.Mode().IsRegular() && isSkillFile(entry.Name())
	}), nil
}
