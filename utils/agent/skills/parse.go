/*
 * Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package skills

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/field"
	"github.com/ARM-software/golang-utils/utils/filesystem"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
	"github.com/ARM-software/golang-utils/utils/reflection"
	"github.com/ARM-software/golang-utils/utils/serialisation/yaml"
	yamlfrontmatter "github.com/ARM-software/golang-utils/utils/serialisation/yaml/frontmatter"
	validationjsonschema "github.com/ARM-software/golang-utils/utils/validation/jsonschema"
)

// ParseSkillOptions controls frontmatter validation, filtering and body retention.
type ParseSkillOptions struct {
	Schema                *validationjsonschema.Schema
	KeepContent           bool
	SkillName             string
	SkillNameMatchingFunc collection.MatchingFunction[string]
	SkillMatchingFunc     collection.MatchingFunction[SkillFrontMatter]
	DiscoveryOptions      []DiscoveryOption
}

// Default initialises missing options and supplies the embedded schema if needed.
func (o *ParseSkillOptions) Default() *ParseSkillOptions {
	if o == nil {
		o = &ParseSkillOptions{}
	}
	if o.Schema == nil {
		schema, _ := DefaultFrontmatterSchema()
		if reflection.IsNotEmpty(schema) {
			o.Schema = schema
		}
	}
	return o
}

// Apply applies opt and fills in any missing defaults.
func (o *ParseSkillOptions) Apply(opt ParseSkillOption) *ParseSkillOptions {
	if opt == nil {
		return o.Default()
	}
	return opt(o).Default()
}

// AsList returns an option that replaces the current configuration with o.
func (o *ParseSkillOptions) AsList() []ParseSkillOption {
	return []ParseSkillOption{func(options *ParseSkillOptions) *ParseSkillOptions {
		return o
	}}
}

// ParseSkillOption changes the configuration used to parse skill files.
type ParseSkillOption func(*ParseSkillOptions) *ParseSkillOptions

// DefaultParseSkillOptions returns options with the embedded frontmatter schema.
func DefaultParseSkillOptions() *ParseSkillOptions {
	return (&ParseSkillOptions{}).Default()
}

// WithParseSkillOptions applies the supplied options in order.
func WithParseSkillOptions(options ...ParseSkillOption) *ParseSkillOptions {
	opts := collection.Reduce(options, DefaultParseSkillOptions(), func(opts *ParseSkillOptions, option ParseSkillOption) *ParseSkillOptions {
		return opts.Apply(option)
	})
	return opts.Default()
}

// WithFrontmatterSchema replaces the default schema used to validate frontmatter.
func WithFrontmatterSchema(schema *validationjsonschema.Schema) ParseSkillOption {
	return func(options *ParseSkillOptions) *ParseSkillOptions {
		options = options.Default()
		options.Schema = schema
		return options
	}
}

// KeepContent retains the Markdown body in each parsed skill.
func KeepContent() ParseSkillOption {
	return func(options *ParseSkillOptions) *ParseSkillOptions {
		options = options.Default()
		options.KeepContent = true
		return options
	}
}

// WithSkillName matches the skill directory name case-insensitively.
func WithSkillName(name string) ParseSkillOption {
	return func(options *ParseSkillOptions) *ParseSkillOptions {
		options = options.Default()
		options.SkillName = name
		return options
	}
}

// WithSkillNameMatching supplies a custom predicate for the skill directory name.
func WithSkillNameMatching(matchFunc collection.MatchingFunction[string]) ParseSkillOption {
	return func(options *ParseSkillOptions) *ParseSkillOptions {
		options = options.Default()
		options.SkillNameMatchingFunc = matchFunc
		return options
	}
}

// WithSkillMatching supplies a predicate for the decoded skill frontmatter.
func WithSkillMatching(matchFunc collection.MatchingFunction[SkillFrontMatter]) ParseSkillOption {
	return func(options *ParseSkillOptions) *ParseSkillOptions {
		options = options.Default()
		options.SkillMatchingFunc = matchFunc
		return options
	}
}

// WithParseDiscoveryOptions configures discovery for [ParseSkills] and for
// callers that use parsing options to discover files. It has no effect when
// parsing explicit file paths.
func WithParseDiscoveryOptions(options ...DiscoveryOption) ParseSkillOption {
	discoveryOptions := slices.Clone(options)
	return func(config *ParseSkillOptions) *ParseSkillOptions {
		config = config.Default()
		config.DiscoveryOptions = slices.Concat(config.DiscoveryOptions, discoveryOptions)
		return config
	}
}

func (o *ParseSkillOptions) matchesDirectory(name string) bool {
	if o.SkillNameMatchingFunc != nil {
		return o.SkillNameMatchingFunc(name)
	}
	expected := strings.TrimSpace(o.SkillName)
	return expected == "" || strings.EqualFold(expected, name)
}

func (o *ParseSkillOptions) matchesFrontmatter(frontmatter SkillFrontMatter) bool {
	return o.SkillMatchingFunc == nil || o.SkillMatchingFunc(frontmatter)
}

// ParseSkillFile validates and parses one skill file.
// See https://agentskills.io/client-implementation/adding-skills-support#step-2-parse-skillmd-files
func ParseSkillFile(ctx context.Context, fsys filesystem.FS, path string, options ...ParseSkillOption) (*Skill, error) {
	return parseSkillFile(ctx, fsys, path, options...)
}

// ParseSkillFiles validates and parses the given paths, skipping files that
// cannot be parsed. It returns any context error alongside the parsed skills.
func ParseSkillFiles(ctx context.Context, fsys filesystem.FS, paths []string, options ...ParseSkillOption) ([]Skill, error) {
	config := WithParseSkillOptions(options...)
	parsedSkills := collection.Filter(collection.Map[string, Skill](paths, func(s string) Skill {
		sk, _ := ParseSkillFile(ctx, fsys, s, config.AsList()...)
		if reflection.IsEmpty(sk) {
			return Skill{}
		}
		return *sk
	}), func(skill Skill) bool {
		return reflection.IsNotEmpty(skill)
	})
	err := parallelisation.DetermineContextError(ctx)
	return parsedSkills, err
}

// ParseSkills discovers and parses all skill files beneath root, ignoring files
// that fail to parse.
func ParseSkills(ctx context.Context, fsys filesystem.FS, root string, options ...ParseSkillOption) ([]Skill, error) {
	config := WithParseSkillOptions(options...)
	discoveryOptions := []DiscoveryOption{FromProject(root)}
	if config.SkillNameMatchingFunc == nil && strings.TrimSpace(config.SkillName) != "" {
		discoveryOptions = append(discoveryOptions, WithDiscoverySkillName(config.SkillName))
	}
	skillFiles, err := DiscoverSkills(ctx, fsys, append(discoveryOptions, config.DiscoveryOptions...)...)

	if err != nil {
		return nil, err
	}
	return ParseSkillFiles(ctx, fsys, skillFiles, config.AsList()...)
}

func parseSkillFile(ctx context.Context, fsys filesystem.FS, location string, options ...ParseSkillOption) (*Skill, error) {
	config := WithParseSkillOptions(options...)

	if err := parallelisation.DetermineContextError(ctx); err != nil {
		return nil, err
	}
	if fsys == nil {
		return nil, commonerrors.UndefinedVariable("filesystem")
	}
	if reflection.IsEmpty(strings.TrimSpace(location)) {
		return nil, commonerrors.UndefinedVariable("skill path")
	}

	location = cleanFSPath(fsys, location)
	directory := filesystem.FilePathDir(fsys, location)
	directoryName := filesystem.FilePathBase(fsys, directory)
	if strings.TrimSpace(config.SkillName) != "" && !config.matchesDirectory(directoryName) {
		return nil, commonerrors.Newf(commonerrors.ErrInvalid, "skill directory %q does not match requested skill name %q", directoryName, config.SkillName)
	}

	exists := fsys.Exists(location)
	if !exists {
		return nil, commonerrors.Newf(commonerrors.ErrNotFound, "skill file %q not found", location)
	}
	isFile, err := fsys.IsFile(location)
	if err != nil {
		return nil, commonerrors.DescribeCircumstancef(err, "failed to stat skill file %q", location)
	}
	if !isFile {
		return nil, commonerrors.Newf(commonerrors.ErrInvalid, "%q is not a file", location)
	}

	raw, err := fsys.ReadFileWithContext(ctx, location)
	if err != nil {
		return nil, commonerrors.DescribeCircumstancef(err, "failed to read skill file %q", location)
	}

	metadataBytes, contentBytes, err := yamlfrontmatter.ExtractDocument(ctx, bytes.NewReader(raw))
	if err != nil {
		return nil, commonerrors.DescribeCircumstancef(err, "failed to extract frontmatter from %q", location)
	}
	if len(metadataBytes) == 0 {
		return nil, commonerrors.Newf(commonerrors.ErrInvalid, "skill file %q is missing YAML frontmatter", location)
	}

	if reflection.IsNotEmpty(config.Schema) {
		if err = validationjsonschema.ValidateRawYAMLAgainstSchema(ctx, metadataBytes, nil, *config.Schema); err != nil {
			return nil, commonerrors.WrapError(commonerrors.ErrInvalid, err, fmt.Sprintf("skill file %q does not match schema", location))
		}
	}

	frontmatter := SkillFrontMatter{}
	if err = yaml.UnmarshallWithContext(ctx, metadataBytes, &frontmatter); err != nil {
		return nil, commonerrors.DescribeCircumstancef(err, "failed to decode frontmatter from %q", location)
	}
	if strings.TrimSpace(config.SkillName) == "" && !config.matchesDirectory(directoryName) {
		return nil, commonerrors.Newf(commonerrors.ErrInvalid, "skill directory %q does not match skill", directoryName)
	}
	if !config.matchesFrontmatter(frontmatter) {
		return nil, commonerrors.Newf(commonerrors.ErrInvalid, "skill frontmatter does not match requested constraints for %q", location)
	}
	skill := &Skill{
		Name:        strings.TrimSpace(frontmatter.Name),
		Description: strings.TrimSpace(frontmatter.Description),
		Directory:   directory,
		Location:    location,
		Frontmatter: frontmatter,
	}
	if config.KeepContent {
		skill.Content = field.ToOptionalStringOrNilIfEmpty(string(contentBytes))
	}

	return skill, nil
}
