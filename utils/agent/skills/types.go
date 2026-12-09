// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package skills

import (
	"cmp"
	"regexp"
)

//go:generate go tool github.com/atombender/go-jsonschema --only-models -p skills -o skill_frontmatter_gen.go --schema-root-type=https://github.com/ARM-software/golang-utils/utils/agent/skills/schema/skill-frontmatter.schema.yaml=SkillFrontmatter schema/skill-frontmatter.schema.yaml

var skillNamePattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,62}[a-z0-9])?$`)

// SkillFrontMatter is the schema-generated Agent Skills frontmatter.
type SkillFrontMatter = SkillFrontmatter

// Skill is a parsed SKILL.md file. Content is populated when [KeepContent] is
// supplied and the file has a body.
type Skill struct {
	Name        string
	Description string
	Directory   string
	Location    string
	Frontmatter SkillFrontMatter
	Content     *string
}

// Compare orders skills by name and then location. A nil skill sorts before a
// non-nil skill.
func (skill *Skill) Compare(other *Skill) int {
	switch {
	case skill == other:
		return 0
	case skill == nil:
		return -1
	case other == nil:
		return 1
	default:
		return CompareSkills(*skill, *other)
	}
}

// Equal reports whether two skills have the same name and location, or are both nil.
func (skill *Skill) Equal(other *Skill) bool {
	return skill.Compare(other) == 0
}

// CompareSkills orders skills by name and uses location to break ties.
func CompareSkills(a, b Skill) int {
	return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Location, b.Location))
}

//go:generate go tool enumer -type=ScanScope -linecomment -text -json -yaml

// ScanScope identifies where skill discovery looks for files.
type ScanScope uint8

const (
	// ProjectScope searches paths relative to a project.
	ProjectScope ScanScope = iota + 1 // project
	// UserScope searches paths relative to a user's home or configuration directory.
	UserScope // user
)

//go:generate go tool enumer -type=InstallMethod -linecomment -text -json -yaml

// InstallMethod selects how a skill is placed in the project.
type InstallMethod uint8

const (
	// SymlinkInstall links the project entry to a skill directory on the host.
	SymlinkInstall InstallMethod = iota + 1 // symlink
	// CopyInstall copies the skill directory into the project.
	CopyInstall // copy
)
