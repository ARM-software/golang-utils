/*
 * Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package skills

import (
	"context"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/filesystem"
)

// ScanSkills loads project skills first, then user skills. The roots default
// to the current directory and the user's home directory. Use [FromProject]
// and [WithUserRoot] to override them. Discovery filters and parsing options
// apply to both scopes.
//
// Skills with the same frontmatter name are resolved in favour of the project.
// Within a scope, the first successfully parsed skill in discovery order wins.
// Shadowed skills are skipped.
//
// Files that fail to parse are skipped. Discovery and context errors are
// returned to the caller. Use [KeepContent] to include each skill's body.
//
// See the Agent Skills client guide for [where to scan],
// [handling name collisions], and [how to parse skill files].
//
// [where to scan]: https://agentskills.io/client-implementation/adding-skills-support#where-to-scan
// [handling name collisions]: https://agentskills.io/client-implementation/adding-skills-support#handling-name-collisions
// [how to parse skill files]: https://agentskills.io/client-implementation/adding-skills-support#step-2-parse-skillmd-files
func ScanSkills(ctx context.Context, fsys filesystem.FS, discoveryOptions []DiscoveryOption, parsingOptions ...ParseSkillOption) ([]Skill, error) {
	options := WithDiscoveryOptions(discoveryOptions...)
	project, user := WithDiscoveryOptions(append(options.AsList(), FromProject(options.Root))...), WithDiscoveryOptions(append(options.AsList(), FromUser())...)

	byScope, err := collection.MapWithError([]*DiscoveryOptions{project, user}, func(scope *DiscoveryOptions) ([]Skill, error) {
		paths, err := DiscoverSkills(ctx, fsys, scope.AsList()...)
		if err != nil {
			return nil, err
		}
		return ParseSkillFiles(ctx, fsys, paths, parsingOptions...)
	})
	if err != nil {
		return nil, err
	}

	seen := mapset.NewThreadUnsafeSet[string]()
	return collection.FlatMap(byScope, func(skills []Skill) []Skill {
		return collection.Filter(skills, func(skill Skill) bool {
			return seen.Add(skill.Name)
		})
	}), nil
}
