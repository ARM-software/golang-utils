// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package skills

import (
	"context"
	"fmt"
	stdmaps "maps"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/field"
	"github.com/ARM-software/golang-utils/utils/filesystem"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
	"github.com/ARM-software/golang-utils/utils/reflection"
	jsonserialisation "github.com/ARM-software/golang-utils/utils/serialisation/json"
)

const (
	// SkillsShProjectSkillsDir is the shared skills directory relative to a project.
	// See the Agent Skills client guide:
	// https://agentskills.io/client-implementation/adding-skills-support#where-to-scan
	SkillsShProjectSkillsDir = ".agents/skills"
	// SkillsShUserSkillsDir is the shared skills directory relative to a user's home.
	// See the Agent Skills client guide:
	// https://agentskills.io/client-implementation/adding-skills-support#where-to-scan
	SkillsShUserSkillsDir = ".agents/skills"
	// SkillsShUserConfigSkillsDir is the user-level skills directory that
	// skills.sh lists for Amp, Replit and Universal:
	// https://github.com/vercel-labs/skills/blob/main/docs/agents.md
	SkillsShUserConfigSkillsDir = ".config/agents/skills"

	skillFileName = "SKILL.md"
	// defaultSkillDiscoveryDepth is a conservative package default for scoped
	// discovery. The Agent Skills guidance recommends setting reasonable bounds
	// for recursive scanning (for example, a maximum depth of 4-6 levels), but
	// does not mandate a specific value:
	// https://agentskills.io/client-implementation/adding-skills-support#what-to-scan
	defaultSkillDiscoveryDepth = 3
)

// DiscoveryOptions controls how skill files are discovered.
type DiscoveryOptions struct {
	Root                  string
	UserRoot              string
	Scope                 ScanScope
	SkillName             string
	SkillNameMatchingFunc collection.MatchingFunction[string]
	FullDepth             bool
	RootOnly              bool
	MaxDepth              *int
	FollowSymlinks        bool
}

// Default initialises DiscoveryOptions with package defaults.
func (o *DiscoveryOptions) Default() *DiscoveryOptions {
	if o == nil {
		o = &DiscoveryOptions{}
	}
	return o
}

// Apply applies opt to o and returns the resulting DiscoveryOptions.
func (o *DiscoveryOptions) Apply(opt DiscoveryOption) *DiscoveryOptions {
	if opt == nil {
		return o.Default()
	}
	return opt(o).Default()
}

// AsList converts o into a single DiscoveryOption.
func (o *DiscoveryOptions) AsList() []DiscoveryOption {
	snapshot := *o.Default()
	return []DiscoveryOption{func(options *DiscoveryOptions) *DiscoveryOptions {
		return field.ToOptional(snapshot)
	}}
}

// DiscoveryOption configures DiscoveryOptions.
type DiscoveryOption func(*DiscoveryOptions) *DiscoveryOptions

// DefaultDiscoveryOptions returns default discovery options.
func DefaultDiscoveryOptions() *DiscoveryOptions {
	return (&DiscoveryOptions{}).Default()
}

// WithDiscoveryOptions applies options and returns the resulting DiscoveryOptions.
func WithDiscoveryOptions(options ...DiscoveryOption) *DiscoveryOptions {
	return collection.Reduce(options, DefaultDiscoveryOptions(), func(opts *DiscoveryOptions, option DiscoveryOption) *DiscoveryOptions {
		if option == nil {
			return opts
		}
		return option(opts)
	}).Default()
}

// FromProject sets project-scope discovery rooted at path.
func FromProject(path string) DiscoveryOption {
	return func(options *DiscoveryOptions) *DiscoveryOptions {
		options = options.Default()
		options.Scope = ProjectScope
		options.Root = path
		return options
	}
}

// FromUser configures discovery to search user-level skill locations under the
// current user's home directory. Use [FromRoot] or [WithUserRoot] to override it.
func FromUser() DiscoveryOption {
	return func(options *DiscoveryOptions) *DiscoveryOptions {
		options = options.Default()
		options.Scope = UserScope
		options.Root = ""
		return options
	}
}

// FromRoot sets the root used for discovery.
func FromRoot(path string) DiscoveryOption {
	return func(options *DiscoveryOptions) *DiscoveryOptions {
		options = options.Default()
		options.Root = path
		return options
	}
}

// WithUserRoot overrides the home directory used for user-level skill
func WithUserRoot(path string) DiscoveryOption {
	return func(options *DiscoveryOptions) *DiscoveryOptions {
		options = options.Default()
		options.UserRoot = path
		return options
	}
}

// WithDiscoverySkillName restricts discovery to a case-insensitive directory name match.
func WithDiscoverySkillName(name string) DiscoveryOption {
	return func(options *DiscoveryOptions) *DiscoveryOptions {
		options = options.Default()
		options.SkillName = name
		return options
	}
}

// MatchingSkill sets a predicate used to accept or reject discovered skill
// directory names.
func MatchingSkill(matchFunc collection.MatchingFunction[string]) DiscoveryOption {
	return func(options *DiscoveryOptions) *DiscoveryOptions {
		options = options.Default()
		options.SkillNameMatchingFunc = matchFunc
		return options
	}
}

// WithDepth sets the maximum discovery depth. A negative value disables depth
// limiting.
func WithDepth(depth int) DiscoveryOption {
	return func(options *DiscoveryOptions) *DiscoveryOptions {
		options = options.Default()
		options.MaxDepth = &depth
		return options
	}
}

// FollowSymlink allows discovery to follow symbolic links to directories and skill files.
func FollowSymlink() DiscoveryOption {
	return func(options *DiscoveryOptions) *DiscoveryOptions {
		options = options.Default()
		options.FollowSymlinks = true
		return options
	}
}

// DoNotFollowSymlink skips symbolic links during discovery. This is the default.
func DoNotFollowSymlink() DiscoveryOption {
	return func(options *DiscoveryOptions) *DiscoveryOptions {
		options = options.Default()
		options.FollowSymlinks = false
		return options
	}
}

// ValidSkillClientNames lists client names that follow the Agent Skills
// convention `.<client>/skills` from
// https://agentskills.io/client-implementation/adding-skills-support#where-to-scan
// and the skill.sh compatibility locations from https://github.com/skill-sh/skills.
var ValidSkillClientNames = []string{
	"adal",
	"aider-desk",
	"agents",
	"augment",
	"autohand",
	"bob",
	"claude",
	"codeartsdoer",
	"codebuddy",
	"codemaker",
	"codestudio",
	"commandcode",
	"continue",
	"cortex",
	"crush",
	"devin",
	"forge",
	"goose",
	"grok",
	"hermes",
	"iflow",
	"inferencesh",
	"jazz",
	"junie",
	"kimchi",
	"kiro",
	"kode",
	"lingma",
	"mcpjam",
	"minimax",
	"moxby",
	"mux",
	"neovate",
	"ona",
	"openhands",
	"pochi",
	"qoder",
	"qwen",
	"reasonix",
	"roo",
	"rovodev",
	"terramind",
	"tinycloud",
	"trae",
	"vibe",
	"windsurf",
	"zcode",
	"zencoder",
}

// AdditionalSkillRelativePaths lists supported skill roots that do not follow
// the simple `.<client>/skills` convention but are documented by
// https://agentskills.io/client-implementation/adding-skills-support#where-to-scan
// and the skill.sh compatibility locations from https://github.com/skill-sh/skills.
var AdditionalSkillRelativePaths = []string{
	".agents/skills",
	".posit/assistant/skills",
	".tabnine/agent/skills",
}

// StandardProjectSkillPaths lists additional project-level roots called out by
// https://agentskills.io/client-implementation/adding-skills-support#where-to-scan
// and the skill.sh compatibility list from https://github.com/skill-sh/skills,
// beyond the generic `.<client>/skills` convention.
var StandardProjectSkillPaths = []string{
	"skills",
	"skills/.curated",
	"skills/.experimental",
	"skills/.system",
	"agent/skills",
	"data/skills",
	".agents/skills",
	".openhands/skills",
}

// DiscoverSkills discovers skill files according to option and dispatches to
// project or user discovery based on scope.
func DiscoverSkills(ctx context.Context, fsys filesystem.FS, option ...DiscoveryOption) ([]string, error) {
	options := WithDiscoveryOptions(option...)
	if err := parallelisation.DetermineContextError(ctx); err != nil {
		return nil, err
	}
	if fsys == nil {
		return nil, commonerrors.UndefinedVariable("filesystem")
	}

	if options.Scope == UserScope {
		return DiscoverUserSkills(ctx, fsys, options.AsList()...)
	}
	return DiscoverProjectSkills(ctx, fsys, options.AsList()...)
}

// DiscoverProjectSkills discovers skills from project-oriented roots under the
// provided repository or workspace root using the locations described at
// https://agentskills.io/client-implementation/adding-skills-support#where-to-scan.
func DiscoverProjectSkills(ctx context.Context, fsys filesystem.FS, option ...DiscoveryOption) ([]string, error) {
	options := WithDiscoveryOptions(option...)
	root, err := validatedDiscoverRoot(fsys, options)
	if err != nil {
		return nil, err
	}

	options.Root = root
	options.Scope = ProjectScope
	if !options.FollowSymlinks && isDiscoverySymlink(fsys, root) {
		return nil, nil
	}

	if options.RootOnly {
		return DiscoverSkillFilesWithinRoot(ctx, fsys, withDiscoverRootAndDepth(options, root, defaultSkillDiscoveryDepth).AsList()...)
	}

	results := newDiscoveredSkillPaths(fsys)

	projectRootSkill := filesystem.FilePathJoin(fsys, root, skillFileName)
	info, _ := fsys.Lstat(projectRootSkill)
	if filesystem.IsRegularFile(discoveryEntryInfo(fsys, projectRootSkill, info, options.FollowSymlinks)) &&
		discoveredSkillMatchesOptions(fsys, projectRootSkill, options) {
		results.Add(projectRootSkill)
	}

	err = addDiscoveredSkillPathsFromRoots(ctx, fsys, results, options, projectCandidateRoots(ctx, fsys, root, options.FollowSymlinks), defaultSkillDiscoveryDepth)
	if err != nil {
		return nil, err
	}

	if results.Empty() || options.FullDepth {
		if err = addDiscoveredSkillPathsFromRoots(ctx, fsys, results, options, []string{root}, -1); err != nil {
			return nil, err
		}
	}

	return results.Sorted(), nil
}

// DiscoverUserSkills discovers skills from user-oriented roots under the
// provided home or user configuration root using the locations described at
// https://agentskills.io/client-implementation/adding-skills-support#where-to-scan.
func DiscoverUserSkills(ctx context.Context, fsys filesystem.FS, option ...DiscoveryOption) ([]string, error) {
	options := WithDiscoveryOptions(option...)
	if reflection.IsNotEmpty(options.UserRoot) {
		options.Root = options.UserRoot
	}
	root := options.Root
	var err error
	if strings.TrimSpace(root) == "" {
		root, err = os.UserHomeDir()
		if err != nil {
			return nil, commonerrors.WrapIfNotCommonError(commonerrors.ErrUnexpected, err, "cannot determine the user's skill directory")
		}
		root = cleanFSPath(fsys, root)
	} else {
		root, err = validatedDiscoverRoot(fsys, options)
		if err != nil {
			return nil, err
		}
	}
	options.Root = root
	options.Scope = UserScope
	if !options.FollowSymlinks && isDiscoverySymlink(fsys, root) {
		return nil, nil
	}

	if options.RootOnly {
		return DiscoverSkillFilesWithinRoot(ctx, fsys, withDiscoverRootAndDepth(options, root, defaultSkillDiscoveryDepth).AsList()...)
	}

	results := newDiscoveredSkillPaths(fsys)

	err = addDiscoveredSkillPathsFromRoots(ctx, fsys, results, options, userCandidateRoots(fsys, root), defaultSkillDiscoveryDepth)
	if err != nil {
		return nil, err
	}

	if results.Empty() || options.FullDepth {
		if err = addDiscoveredSkillPathsFromRoots(ctx, fsys, results, options, []string{root}, -1); err != nil {
			return nil, err
		}
	}

	return results.Sorted(), nil
}

// DiscoverSkillFilesWithinRoot walks a root directory and returns discovered
// skill files, stopping descent beneath directories that already contain a
// SKILL.md file. When WithDiscoverySkillName or MatchingSkill is used,
// directories containing a non-matching SKILL.md are pruned. A nil MaxDepth
// disables depth limiting. Symbolic links are skipped unless [FollowSymlink]
// is supplied. Broken links and links that would repeat an ancestor are skipped.
func DiscoverSkillFilesWithinRoot(ctx context.Context, fsys filesystem.FS, option ...DiscoveryOption) ([]string, error) {
	options := WithDiscoveryOptions(option...)
	if err := parallelisation.DetermineContextError(ctx); err != nil {
		return nil, err
	}
	if reflection.IsEmpty(strings.TrimSpace(options.Root)) {
		return nil, commonerrors.UndefinedVariable("root")
	}
	if fsys == nil {
		return nil, commonerrors.UndefinedVariable("filesystem")
	}

	root := cleanFSPath(fsys, options.Root)
	info, err := fsys.Lstat(root)
	if err != nil {
		return nil, nil
	}
	results := newDiscoveredSkillPaths(fsys)
	walk := skillDiscoveryWalk{fsys: fsys, root: root, options: options, results: results}
	if err := walk.discover(ctx, root, info, nil); err != nil {
		return nil, err
	}
	return results.Sorted(), nil
}

var excludedDiscoveryPath = regexp.MustCompile(`(^|[/\\])(\.git|node_modules)([/\\]|$)`)

type skillDiscoveryWalk struct {
	fsys    filesystem.FS
	root    string
	options *DiscoveryOptions
	results *discoveredSkillPaths
}

func (walk skillDiscoveryWalk) discover(ctx context.Context, path string, entry os.FileInfo, ancestors []os.FileInfo) error {
	if err := parallelisation.DetermineContextError(ctx); err != nil {
		return err
	}
	if excludedDiscoveryPath.MatchString(path) {
		return nil
	}
	info := discoveryEntryInfo(walk.fsys, path, entry, walk.options.FollowSymlinks)
	if !filesystem.IsDirectory(info) {
		return nil
	}
	relativePath, err := filesystem.FilePathRel(walk.fsys, walk.root, path)
	if err != nil {
		return err
	}
	depth, err := skillDirectoryDepth(walk.fsys, relativePath)
	if err != nil {
		return err
	}
	if limit := discoverMaxDepth(walk.options); limit >= 0 && depth > limit {
		return nil
	}
	if walk.options.FollowSymlinks {
		if collection.AnyFunc(ancestors, func(ancestor os.FileInfo) bool { return os.SameFile(ancestor, info) }) {
			return nil
		}
		ancestors = append(ancestors, info)
	}
	entries, err := walk.fsys.Lls(path)
	if err != nil {
		return err
	}
	skillEntry, found := collection.FirstBy(entries, func(child os.FileInfo) bool {
		if !isSkillFile(child.Name()) {
			return false
		}
		skillPath := filesystem.FilePathJoin(walk.fsys, path, child.Name())
		return filesystem.IsRegularFile(discoveryEntryInfo(walk.fsys, skillPath, child, walk.options.FollowSymlinks))
	})
	if found {
		skillPath := filesystem.FilePathJoin(walk.fsys, path, skillEntry.Name())
		if discoveredSkillMatchesOptions(walk.fsys, skillPath, walk.options) {
			walk.results.Add(skillPath)
		}
		return nil
	}
	return collection.EachSlice(entries, func(child os.FileInfo) error {
		if !child.IsDir() && !(walk.options.FollowSymlinks && filesystem.IsSymLink(child)) {
			return nil
		}
		return walk.discover(ctx, filesystem.FilePathJoin(walk.fsys, path, child.Name()), child, ancestors)
	})
}

func discoveryEntryInfo(fsys filesystem.FS, path string, info os.FileInfo, followSymlinks bool) os.FileInfo {
	if !filesystem.IsSymLink(info) {
		return info
	}
	if !followSymlinks {
		return nil
	}
	resolved, err := fsys.Stat(path)
	if err != nil {
		return nil
	}
	return resolved
}

func isDiscoverySymlink(fsys filesystem.FS, path string) bool {
	if fsys == nil {
		return false
	}
	info, _ := fsys.Lstat(path)
	return filesystem.IsSymLink(info)
}

func crossesDiscoverySymlink(fsys filesystem.FS, root, path string) bool {
	for path != root {
		if isDiscoverySymlink(fsys, path) {
			return true
		}
		parent := filesystem.FilePathDir(fsys, path)
		if parent == path {
			return false
		}
		path = parent
	}
	return false
}

// projectCandidateRoots combines standard, declared and client-specific skill roots.
func projectCandidateRoots(ctx context.Context, fsys filesystem.FS, root string, followSymlinks bool) []string {
	clientPaths := validSkillRelativePaths()
	paths := make([]string, 0, len(StandardProjectSkillPaths)+len(clientPaths))
	paths = append(paths, StandardProjectSkillPaths...)
	paths = append(paths, readDeclaredSkillPaths(ctx, fsys, root, followSymlinks)...)
	paths = append(paths, clientPaths...)
	return discoverRootsFromRelativePaths(fsys, root, paths)
}

func userCandidateRoots(fsys filesystem.FS, root string) []string {
	paths := []string{SkillsShUserSkillsDir, SkillsShUserConfigSkillsDir}
	paths = append(paths, validSkillRelativePaths()...)
	return discoverRootsFromRelativePaths(fsys, root, paths)
}

func discoverRootsFromRelativePaths(fsys filesystem.FS, root string, relativePaths []string) []string {
	seen := mapset.NewThreadUnsafeSet[string]()
	result := make([]string, 0, len(relativePaths))
	collection.ForEach(relativePaths, func(relative string) {
		candidate := filesystem.FilePathClean(fsys, filesystem.FilePathJoin(fsys, root, relative))
		if seen.Add(candidate) {
			result = append(result, candidate)
		}
	})
	return result
}

func validatedDiscoverRoot(fsys filesystem.FS, options *DiscoveryOptions) (string, error) {
	if reflection.IsEmpty(options) {
		return "", commonerrors.UndefinedVariable("options")
	}
	root := cleanFSPath(fsys, options.Root)
	if !options.FollowSymlinks && isDiscoverySymlink(fsys, root) {
		return root, nil
	}
	if err := validateRoot(fsys, root); err != nil {
		return "", err
	}
	return root, nil
}

func newDiscoveredSkillPaths(fsys filesystem.FS) *discoveredSkillPaths {
	return &discoveredSkillPaths{
		fsys:  fsys,
		seen:  mapset.NewSet[string](),
		paths: make([]string, 0),
	}
}

// discoveredSkillPaths collects distinct paths from multiple discovery roots.
type discoveredSkillPaths struct {
	fsys  filesystem.FS
	seen  mapset.Set[string]
	paths []string
}

// Add cleans the path and records it if it has not already been found.
func (d *discoveredSkillPaths) Add(path string) {
	cleaned := filesystem.FilePathClean(d.fsys, path)
	if d.seen.Contains(cleaned) {
		return
	}
	d.seen.Add(cleaned)
	d.paths = append(d.paths, cleaned)
}

// Empty reports whether discovery has found any skill paths.
func (d *discoveredSkillPaths) Empty() bool {
	return len(d.paths) == 0
}

// Sorted orders and returns the recorded paths using slash-separated paths for comparison.
func (d *discoveredSkillPaths) Sorted() []string {
	sort.Slice(d.paths, func(i, j int) bool {
		return filesystem.FilePathToSlash(d.fsys, d.paths[i]) < filesystem.FilePathToSlash(d.fsys, d.paths[j])
	})
	return d.paths
}

func addDiscoveredSkillPathsFromRoots(ctx context.Context, fsys filesystem.FS, results *discoveredSkillPaths, options *DiscoveryOptions, roots []string, depth int) error {
	discoverOptionsByRoot := collection.Reduce(roots, make([]*DiscoveryOptions, 0, len(roots)), func(acc []*DiscoveryOptions, root string) []*DiscoveryOptions {
		if reflection.IsEmpty(strings.TrimSpace(root)) {
			return acc
		}
		return append(acc, withDiscoverRootAndDepth(options, root, depth))
	})
	for _, rootOptions := range discoverOptionsByRoot {
		if !options.FollowSymlinks && crossesDiscoverySymlink(fsys, options.Root, rootOptions.Root) {
			continue
		}
		found, err := DiscoverSkillFilesWithinRoot(ctx, fsys, rootOptions.AsList()...)
		if err != nil {
			return err
		}
		collection.ForEach(found, results.Add)
	}
	return nil
}

func validSkillRelativePaths() []string {
	paths := make([]string, 0, len(ValidSkillClientNames)+len(AdditionalSkillRelativePaths))
	collection.ForEach(ValidSkillClientNames, func(clientName string) {
		paths = append(paths, fmt.Sprintf(".%s/skills", clientName))
	})
	paths = append(paths, AdditionalSkillRelativePaths...)
	return paths
}

// SkillClientNameFromRelativePath derives the client name from a relative skill
// path by taking the top-level directory and removing any leading dot prefix.
func SkillClientNameFromRelativePath(relativePath string) string {
	cleaned := strings.TrimSpace(relativePath)
	if reflection.IsEmpty(cleaned) {
		return ""
	}
	parts := strings.Split(strings.TrimLeft(cleaned, "/\\"), "/")
	firstPart, ok := collection.First(parts)
	if !ok {
		return ""
	}
	return strings.TrimPrefix(firstPart, ".")
}

func validateRoot(fsys filesystem.FS, root string) error {
	if fsys == nil {
		return commonerrors.UndefinedVariable("filesystem")
	}

	root = cleanFSPath(fsys, root)
	isDir, err := fsys.IsDir(root)
	if err != nil {
		return commonerrors.DescribeCircumstancef(err, "failed to stat %q", root)
	}
	if !isDir {
		return commonerrors.Newf(commonerrors.ErrInvalid, "%q is not a directory", root)
	}

	return nil
}

func cleanFSPath(fsys filesystem.FS, name string) string {
	trimmed := strings.TrimSpace(name)
	if reflection.IsEmpty(trimmed) || trimmed == "." {
		return "."
	}

	return filesystem.FilePathClean(fsys, trimmed)
}

func isSkillFile(filename string) bool {
	equal, _ := collection.StringCleanMatch(filename, skillFileName)
	return equal
}

// withDiscoverRootAndDepth copies the options for a root, preserving any explicit depth limit.
func withDiscoverRootAndDepth(options *DiscoveryOptions, root string, defaultDepth int) *DiscoveryOptions {
	updated := *options.Default()
	updated.Root = root
	if reflection.IsEmpty(updated.MaxDepth) {
		updated.MaxDepth = field.ToOptionalInt(defaultDepth)
	}
	return field.ToOptional(updated)
}

func discoverMaxDepth(options *DiscoveryOptions) int {
	return field.OptionalInt(options.MaxDepth, -1)
}

func skillDirectoryDepth(fsys filesystem.FS, relativePath string) (int, error) {
	depth, err := filesystem.FileTreeDepth(fsys, ".", relativePath)
	if err != nil {
		return 0, err
	}
	return int(depth), nil
}

// discoveredSkillMatchesOptions applies the configured filters to the skill directory name.
func discoveredSkillMatchesOptions(fsys filesystem.FS, location string, options *DiscoveryOptions) bool {
	directoryName := filesystem.FilePathBase(fsys, filesystem.FilePathDir(fsys, location))
	if reflection.IsNotEmpty(strings.TrimSpace(options.SkillName)) && !strings.EqualFold(strings.TrimSpace(options.SkillName), directoryName) {
		return false
	}
	return options.SkillNameMatchingFunc == nil || options.SkillNameMatchingFunc(directoryName)
}

// readDeclaredSkillPaths reads compatibility declaration files beneath root and
// returns the distinct skill paths they declare.
func readDeclaredSkillPaths(ctx context.Context, fsys filesystem.FS, root string, followSymlinks bool) []string {
	declaredFiles := []string{
		filesystem.FilePathJoin(fsys, root, ".claude-plugin", "plugin.json"),
		filesystem.FilePathJoin(fsys, root, ".claude-plugin", "marketplace.json"),
		filesystem.FilePathJoin(fsys, root, "skills.sh.json"),
	}
	seen := mapset.NewSet[string]()
	return collection.Reduce(declaredFiles, make([]string, 0), func(paths []string, path string) []string {
		if !followSymlinks && crossesDiscoverySymlink(fsys, root, path) {
			return paths
		}
		if !fsys.Exists(path) {
			return paths
		}
		content, err := fsys.ReadFileWithContext(ctx, path)
		if err != nil {
			return paths
		}
		var decoded any
		if err = jsonserialisation.Unmarshal(content, &decoded); err != nil {
			return paths
		}
		return collection.Reduce(collectDeclaredPaths(decoded), paths, func(paths []string, relative string) []string {
			relative = strings.TrimSpace(relative)
			if reflection.IsEmpty(relative) || seen.Contains(relative) {
				return paths
			}
			seen.Add(relative)
			return append(paths, relative)
		})
	})
}

// collectDeclaredPaths recursively extracts all string values found under JSON
// object keys named "paths".
func collectDeclaredPaths(value any) []string {
	switch typed := value.(type) {
	case map[string]any:
		return collection.Reduce(slices.Sorted(stdmaps.Keys(typed)), make([]string, 0), func(result []string, key string) []string {
			if key == "paths" {
				if pathItems, ok := typed[key].([]any); ok {
					result = collection.Reduce(pathItems, result, func(acc []string, item any) []string {
						if path, ok := item.(string); ok {
							return append(acc, path)
						}
						return acc
					})
				}
			}
			return append(result, collectDeclaredPaths(typed[key])...)
		})
	case []any:
		return collection.Reduce(typed, make([]string, 0), func(result []string, item any) []string {
			return append(result, collectDeclaredPaths(item)...)
		})
	}
	return nil
}
