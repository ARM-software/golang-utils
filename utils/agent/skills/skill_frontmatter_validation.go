/*
 * Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package skills

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	validationRules "github.com/ARM-software/golang-utils/utils/validation"
)

// Validate validates the generated skill frontmatter model against the embedded
// schema's runtime rules.
func (s *SkillFrontmatter) Validate() error {
	if s == nil {
		return nil
	}

	err := validation.ValidateStruct(s,
		validation.Field(&s.Name,
			validationRules.Required,
			validationRules.MinLength(1),
			validationRules.MaxLength(64),
			validationRules.Like(skillNamePattern),
		),
		validation.Field(&s.Description,
			validationRules.Required,
			validationRules.MinLength(1),
			validationRules.MaxLength(1024),
		),
		validation.Field(&s.WhenToUse, skillFrontmatterOptionalStringRule(1, 1024)),
		validation.Field(&s.License, skillFrontmatterOptionalStringRule(1, 256)),
		validation.Field(&s.Compatibility, skillFrontmatterOptionalStringRule(1, 500)),
		validation.Field(&s.AllowedTools, skillFrontmatterOptionalStringRule(1, 0)),
		validation.Field(&s.DisallowedTools, skillFrontmatterOptionalStringRule(1, 0)),
		validation.Field(&s.ArgumentHint, skillFrontmatterOptionalStringRule(1, 256)),
		validation.Field(&s.Insert, skillFrontmatterOptionalStringRule(1, 0)),
		validation.Field(&s.DisableModelInvocation, validationRules.Nullable(validationRules.Type("boolean"))),
		validation.Field(&s.UserInvocable, validationRules.Nullable(validationRules.Type("boolean"))),
		validation.Field(&s.Arguments, skillFrontmatterArgumentsRule()),
		validation.Field(&s.Paths, skillFrontmatterPathsRule()),
		validation.Field(&s.Tags, validationRules.Nullable(
			validationRules.ArrayItems(validationRules.AllOf(
				validationRules.Type("string"),
				validationRules.MinLength(1),
			)),
		)),
		validation.Field(&s.Metadata, validation.By(func(value any) error {
			return s.Metadata.Validate()
		})),
		validation.Field(&s.Hooks, validation.By(func(value any) error {
			return s.Hooks.Validate()
		})),
	)
	if err != nil {
		err = commonerrors.WrapIfNotCommonError(commonerrors.ErrInvalid, err, "invalid skill frontmatter")
	}
	return err
}

// Validate validates the generated metadata helper type.
func (m SkillFrontmatterMetadata) Validate() error {
	return validation.Validate(map[string]string(m), validationRules.Nullable(validationRules.AllOf(
		validationRules.Type("object"),
		validationRules.MapValues(validationRules.Type("string")),
	)))
}

// Validate validates the generated hooks helper type.
func (h SkillFrontmatterHooks) Validate() error {
	return validation.Validate(map[string]any(h), validationRules.Nullable(validationRules.Type("object")))
}

func skillFrontmatterOptionalStringRule(min, max int) validation.Rule {
	rules := []validation.Rule{validationRules.MinLength(min)}
	if max > 0 {
		rules = append(rules, validationRules.MaxLength(max))
	}

	return validationRules.Nullable(validationRules.AllOf(rules...))
}

func skillFrontmatterArgumentsRule() validation.Rule {
	return validationRules.Nullable(validationRules.OneOf(
		validationRules.AllOf(
			validationRules.Type("string"),
			validationRules.MinLength(1),
		),
		validationRules.AllOf(
			validationRules.Type("array"),
			validationRules.ArrayItems(validationRules.AllOf(
				validationRules.Type("string"),
				validationRules.MinLength(1),
			)),
		),
		validationRules.Type("object"),
	))
}

func skillFrontmatterPathsRule() validation.Rule {
	return validationRules.Nullable(validationRules.OneOf(
		validationRules.AllOf(
			validationRules.Type("string"),
			validationRules.MinLength(1),
		),
		validationRules.AllOf(
			validationRules.Type("array"),
			validationRules.ArrayItems(validationRules.AllOf(
				validationRules.Type("string"),
				validationRules.MinLength(1),
			)),
		),
	))
}
