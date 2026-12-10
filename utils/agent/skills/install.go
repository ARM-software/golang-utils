// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package skills

import (
	"context"
	"os"
	"slices"
	"strings"

	"github.com/sasha-s/go-deadlock"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/filesystem"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
	"github.com/ARM-software/golang-utils/utils/reflection"
	validationjsonschema "github.com/ARM-software/golang-utils/utils/validation/jsonschema"
)

// InstallOptions controls registry validation and how a skill is installed.
type InstallOptions struct {
	Schema             *validationjsonschema.Schema
	DestinationRoot    string
	RegistrySourceRoot string
	Copy               bool
	// Method overrides Copy when set.
	Method           InstallMethod
	DiscoveryOptions []DiscoveryOption
	ParsingOptions   []ParseSkillOption
}

// InstallOption configures an installation.
type InstallOption func(*InstallOptions) *InstallOptions

// WithInstallOptions applies options in order. By default, installation creates
// a symlink under the project's .agents/skills directory.
func WithInstallOptions(options ...InstallOption) *InstallOptions {
	return collection.Reduce(options, &InstallOptions{DestinationRoot: SkillsShProjectSkillsDir},
		func(config *InstallOptions, option InstallOption) *InstallOptions {
			if reflection.IsNotEmpty(option) {
				return option(config)
			}
			return config
		})
}

// WithInstallSchema sets the default schema used to parse the registry.
// A schema supplied through [WithParsingOptions] takes precedence.
func WithInstallSchema(schema *validationjsonschema.Schema) InstallOption {
	return func(options *InstallOptions) *InstallOptions {
		options.Schema = schema
		return options
	}
}

// WithInstallDiscoveryOptions adds options for discovering registry files.
// These options are applied after the registry root and any discovery options
// supplied through [WithParsingOptions].
func WithInstallDiscoveryOptions(options ...DiscoveryOption) InstallOption {
	discoveryOptions := slices.Clone(options)
	return func(config *InstallOptions) *InstallOptions {
		config.DiscoveryOptions = slices.Concat(config.DiscoveryOptions, discoveryOptions)
		return config
	}
}

// WithParsingOptions adds parsing options for the registry. Name and
// frontmatter predicates filter eligible skills after registry validation.
// Use [WithParseDiscoveryOptions] to attach discovery options to this group.
func WithParsingOptions(options ...ParseSkillOption) InstallOption {
	parsingOptions := slices.Clone(options)
	return func(config *InstallOptions) *InstallOptions {
		config.ParsingOptions = slices.Concat(config.ParsingOptions, parsingOptions)
		return config
	}
}

// WithInstallDestinationRoot sets the skills directory relative to the project.
func WithInstallDestinationRoot(path string) InstallOption {
	return func(options *InstallOptions) *InstallOptions {
		options.DestinationRoot = path
		return options
	}
}

// WithRegistrySourceRoot sets the host directory used to resolve relative
// registry paths for symlink installs.
func WithRegistrySourceRoot(path string) InstallOption {
	return func(options *InstallOptions) *InstallOptions {
		options.RegistrySourceRoot = path
		return options
	}
}

// WithCopy copies the skill directory into the project.
func WithCopy() InstallOption {
	return WithInstallMethod(CopyInstall.String())
}

// WithSoftInstall links to the skill directory instead of copying it.
func WithSoftInstall() InstallOption {
	return WithInstallMethod(SymlinkInstall.String())
}

// WithInstallMethod selects "copy" or "symlink" by name, ignoring case and
// surrounding whitespace. Unrecognised names select copy mode.
func WithInstallMethod(method string) InstallOption {
	parsed, err := InstallMethodString(strings.TrimSpace(method))
	if err != nil {
		parsed = CopyInstall
	}
	return func(options *InstallOptions) *InstallOptions {
		options.Method = parsed
		options.Copy = parsed == CopyInstall
		return options
	}
}

// InstallSkill discovers and validates registry skills, then installs the only
// skill with skillName. It copies the entire skill directory when requested,
// or links it from the host filesystem in symlink mode.
func InstallSkill(ctx context.Context, registry filesystem.FS, registryRoot string, projectFS filesystem.FS, projectPath, skillName string, options ...InstallOption) error {
	config := WithInstallOptions(options...)
	if err := validateInstallRequest(ctx, registry, projectFS, projectPath); err != nil {
		return err
	}
	skillName = strings.TrimSpace(skillName)
	if !skillNamePattern.MatchString(skillName) {
		return commonerrors.Newf(commonerrors.ErrInvalid, "skill name %q is invalid", skillName)
	}

	matches, _, err := discoverInstallSkills(ctx, registry, registryRoot, config, func(name string) bool {
		return name == skillName
	})
	if err != nil {
		return err
	}
	skill, found := collection.First(matches)
	if !found {
		return commonerrors.Newf(commonerrors.ErrNotFound, "skill %q not found under %q", skillName, registryRoot)
	}
	return installDiscoveredSkill(ctx, registry, projectFS, projectPath, skill, config)
}

// InstallSkills discovers and validates the registry once, then installs all
// skills selected by the discovery and parsing options. No matches is a no-op.
// Duplicate selected names are rejected before installation starts. Installation
// stops at the first error; skills already installed are left in place.
func InstallSkills(ctx context.Context, registry filesystem.FS, registryRoot string, projectFS filesystem.FS, projectPath string, options ...InstallOption) error {
	config := WithInstallOptions(options...)
	if err := validateInstallRequest(ctx, registry, projectFS, projectPath); err != nil {
		return err
	}
	matches, _, err := discoverInstallSkills(ctx, registry, registryRoot, config, nil)
	if err != nil {
		return err
	}
	return installDiscoveredSkills(ctx, registry, projectFS, projectPath, matches, config)
}

func installDiscoveredSkills(ctx context.Context, registry, projectFS filesystem.FS, projectPath string, matches []*Skill, config *InstallOptions) error {
	return collection.EachSlice(matches, func(skill *Skill) error {
		if err := installDiscoveredSkill(ctx, registry, projectFS, projectPath, skill, config); err != nil {
			return commonerrors.DescribeCircumstancef(err, "failed to install skill %q", skill.Name)
		}
		return nil
	})
}

func validateInstallRequest(ctx context.Context, registry, projectFS filesystem.FS, projectPath string) error {
	if err := parallelisation.DetermineContextError(ctx); err != nil {
		return err
	}
	if reflection.IsNilInterface(registry) {
		return commonerrors.UndefinedVariable("registry filesystem")
	}
	if reflection.IsNilInterface(projectFS) {
		return commonerrors.UndefinedVariable("project filesystem")
	}
	if reflection.IsEmpty(projectPath) {
		return commonerrors.UndefinedVariable("project path")
	}
	return nil
}

func installDiscoveredSkill(ctx context.Context, registry, projectFS filesystem.FS, projectPath string, skill *Skill, config *InstallOptions) error {
	if err := parallelisation.DetermineContextError(ctx); err != nil {
		return err
	}
	destination := filesystem.FilePathJoin(projectFS, projectPath, config.destinationRoot(), skill.Name)
	projectBase := filesystem.FilePathToPlatformPathSeparator(projectFS, filesystem.FilePathClean(projectFS, projectPath))
	target := filesystem.FilePathToPlatformPathSeparator(projectFS, destination)
	if target == projectBase || !filesystem.PathContains(projectBase, target) {
		return commonerrors.Newf(commonerrors.ErrInvalid, "destination %q escapes project %q", destination, projectPath)
	}
	if err := checkInstallDestination(projectFS, destination); err != nil {
		return err
	}

	method := config.Method
	if reflection.IsEmpty(method) {
		method = SymlinkInstall
		if config.Copy {
			method = CopyInstall
		}
	}
	switch method {
	case CopyInstall:
		return copyInstalledSkill(ctx, registry, skill.Directory, projectFS, destination)
	case SymlinkInstall:
		return symlinkInstalledSkill(ctx, skill.Directory, registry, projectFS, destination, config.RegistrySourceRoot)
	default:
		return commonerrors.Newf(commonerrors.ErrInvalid, "unsupported install method %v", method)
	}
}

func (config *InstallOptions) destinationRoot() string {
	root := strings.TrimSpace(config.DestinationRoot)
	if reflection.IsEmpty(root) {
		return SkillsShProjectSkillsDir
	}
	return root
}

// discoverInstallSkills validates discovered registry entries and selects those
// that satisfy the parsing options and optional requested-name predicate.
func discoverInstallSkills(ctx context.Context, registry filesystem.FS, registryRoot string, config *InstallOptions, matchesName func(string) bool) ([]*Skill, string, error) {
	parsing := WithParseSkillOptions(append([]ParseSkillOption{WithFrontmatterSchema(config.Schema)}, config.ParsingOptions...)...)
	discoveryOptions := slices.Concat([]DiscoveryOption{FromProject(registryRoot)}, parsing.DiscoveryOptions, config.DiscoveryOptions)
	discovery := WithDiscoveryOptions(discoveryOptions...)
	paths, err := DiscoverSkills(ctx, registry, discovery.AsList()...)
	if err != nil {
		return nil, "", err
	}

	parseOptions := []ParseSkillOption{WithFrontmatterSchema(parsing.Schema), KeepContent()}
	var matches []*Skill
	err = collection.EachSlice(paths, func(path string) error {
		skill, parseErr := ParseSkillFile(ctx, registry, path, parseOptions...)
		if err := parallelisation.DetermineContextError(ctx); err != nil {
			return err
		}
		if parseErr != nil || skill.Frontmatter.Validate() != nil ||
			skill.Name != filesystem.FilePathBase(registry, skill.Directory) || reflection.IsEmpty(skill.Content) {
			return commonerrors.Newf(commonerrors.ErrInvalid, "registry contains invalid skills under %q", registryRoot)
		}
		if (matchesName == nil || matchesName(skill.Name)) && parsing.matchesDirectory(skill.Name) && parsing.matchesFrontmatter(skill.Frontmatter) {
			skill.Content = nil
			matches = append(matches, skill)
		}
		return nil
	})
	if err != nil {
		return nil, "", err
	}
	byName := collection.GroupBy(matches, func(skill *Skill) string {
		return skill.Name
	})
	// Check in discovery order so the first conflict is reported consistently.
	for _, skill := range matches {
		duplicates := byName[skill.Name]
		if len(duplicates) < 2 {
			continue
		}
		locations := collection.Map(duplicates, func(skill *Skill) string {
			return skill.Location
		})
		return nil, "", commonerrors.Newf(commonerrors.ErrConflict, "skill %q is ambiguous: %s", skill.Name, strings.Join(locations, ", "))
	}
	return matches, discovery.Root, nil
}

// checkInstallDestination also rejects existing dangling symlinks.
func checkInstallDestination(fsys filesystem.FS, destination string) error {
	_, err := fsys.Lstat(destination)
	if err == nil {
		return commonerrors.Newf(commonerrors.ErrExists, "destination %q already exists", destination)
	}
	if filesystem.IsPathNotExist(err) || commonerrors.Any(err, commonerrors.ErrNotFound) {
		return nil
	}
	return err
}

// installPublishMu serialises publication within a single Go process and helps
// diagnose locking errors. It is not a file lock.
var installPublishMu deadlock.Mutex

// publishInstalledSkill checks the destination and publishes while holding the
// same lock, so concurrent installs cannot replace one another's work.
func publishInstalledSkill(ctx context.Context, fsys filesystem.FS, destination string, publish func() error) error {
	installPublishMu.Lock()
	defer installPublishMu.Unlock()
	if err := parallelisation.DetermineContextError(ctx); err != nil {
		return err
	}
	if err := checkInstallDestination(fsys, destination); err != nil {
		return err
	}
	return publish()
}

// copyInstalledSkill stages a copy when possible, falling back to a direct
// copy if the destination filesystem cannot create a staging directory.
func copyInstalledSkill(ctx context.Context, registry filesystem.FS, source string, projectFS filesystem.FS, destination string) error {
	parent := filesystem.FilePathDir(projectFS, destination)
	if err := projectFS.MkDirAll(parent, 0o755); err != nil {
		return err
	}
	parentInfo, err := projectFS.Stat(parent)
	if err != nil {
		return err
	}
	// CopyBetweenFS follows links. Reject them before copying the bundle.
	err = registry.WalkWithContext(ctx, source, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return commonerrors.Newf(commonerrors.ErrUnsupported, "unsupported source entry %q", path)
		}
		if info.IsDir() && (filesystem.SameFile(info, parentInfo) ||
			(filesystem.FilePathClean(registry, path) == parent && registry.Equal(projectFS))) {
			return commonerrors.Newf(commonerrors.ErrInvalid, "destination %q is inside the source skill", destination)
		}
		return nil
	})
	if err != nil {
		return err
	}
	staging, err := projectFS.TempDir(parent, ".skill-install-")
	if err != nil {
		// Some filesystems permit creating the final directory but deny staging.
		return publishInstalledSkill(ctx, projectFS, destination, func() error {
			err := filesystem.CopyBetweenFS(ctx, registry, source, projectFS, destination)
			if err != nil {
				cleanupErr := projectFS.RemoveWithContext(context.WithoutCancel(ctx), destination)
				err = commonerrors.Join(err, commonerrors.Ignore(cleanupErr, commonerrors.ErrNotFound))
			}
			return err
		})
	}
	defer func() { _ = projectFS.RemoveWithContext(context.WithoutCancel(ctx), staging) }()
	stagedSkill := filesystem.FilePathJoin(projectFS, staging, "bundle")
	if err = filesystem.CopyBetweenFS(ctx, registry, source, projectFS, stagedSkill); err != nil {
		return err
	}
	return publishInstalledSkill(ctx, projectFS, destination, func() error {
		return projectFS.MoveWithContext(ctx, stagedSkill, destination)
	})
}

// symlinkInstalledSkill resolves the registry path on the host before linking it.
func symlinkInstalledSkill(ctx context.Context, source string, registry, projectFS filesystem.FS, destination, sourceRoot string) error {
	sourceRoot = strings.TrimSpace(sourceRoot)
	if reflection.IsEmpty(sourceRoot) {
		return commonerrors.New(commonerrors.ErrUnsupported, "symlink install requires a registry source root on the host filesystem")
	}
	host := filesystem.NewStandardFileSystem()
	source = filesystem.FilePathFromSlash(host, filesystem.FilePathToSlash(registry, source))
	if !filesystem.FilePathIsAbs(host, source) {
		source = filesystem.FilePathJoin(host, sourceRoot, source)
	}
	current, err := host.CurrentDirectory()
	if err != nil {
		return err
	}
	source, err = filesystem.EvalSymlinks(host, filesystem.FilePathAbs(host, source, current))
	if err != nil {
		return err
	}
	if err = projectFS.MkDirAll(filesystem.FilePathDir(projectFS, destination), 0o755); err != nil {
		return err
	}
	return publishInstalledSkill(ctx, projectFS, destination, func() error {
		if err := projectFS.Symlink(source, destination); err != nil {
			return commonerrors.DescribeCircumstancef(err, "failed to symlink %q to %q", source, destination)
		}
		return nil
	})
}
