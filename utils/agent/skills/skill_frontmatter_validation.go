// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package skills

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	validationRules "github.com/ARM-software/golang-utils/utils/validation"
)

const (
	// skillNameMinLength and skillNameMaxLength are the bounds for the required
	// name field: https://agentskills.io/specification#name-field
	skillNameMinLength = 1
	skillNameMaxLength = 64

	// skillDescriptionMinLength and skillDescriptionMaxLength are the bounds for
	// the required description field: https://agentskills.io/specification#description-field
	skillDescriptionMinLength = 1
	skillDescriptionMaxLength = 1024

	// skillCompatibilityMinLength and skillCompatibilityMaxLength apply when
	// compatibility is provided: https://agentskills.io/specification#compatibility-field
	skillCompatibilityMinLength = 1
	skillCompatibilityMaxLength = 500
)

// The following bounds come from the [package schema], rather than from the
// Agent Skills specification.
//
// [package schema]: https://github.com/ARM-software/golang-utils/blob/master/utils/agent/skills/schema/skill-frontmatter.schema.yaml
const (
	// schemaNonEmptyMinLength requires a non-empty string when the field is provided.
	schemaNonEmptyMinLength = 1
	// skillWhenToUseMaxLength limits the when_to_use extension.
	skillWhenToUseMaxLength = 1024
	// skillLicenceMaxLength limits the license field. The specification
	// recommends keeping it short: https://agentskills.io/specification#license-field
	skillLicenceMaxLength = 256
	// skillArgumentHintMaxLength limits the argument-hint extension.
	skillArgumentHintMaxLength = 256
)

// noMaxLength tells the optional string rule not to enforce an upper bound.
const noMaxLength = 0

// Validate validates the generated skill frontmatter model against the embedded
// schema's runtime rules.
func (s *SkillFrontmatter) Validate() error {
	if s == nil {
		return nil
	}

	err := validation.ValidateStruct(s,
		validation.Field(&s.Name,
			validationRules.Required,
			validationRules.MinLength(skillNameMinLength),
			validationRules.MaxLength(skillNameMaxLength),
			validationRules.Like(skillNamePattern),
		),
		validation.Field(&s.Description,
			validationRules.Required,
			validationRules.MinLength(skillDescriptionMinLength),
			validationRules.MaxLength(skillDescriptionMaxLength),
		),
		validation.Field(&s.WhenToUse, skillFrontmatterOptionalStringRule(schemaNonEmptyMinLength, skillWhenToUseMaxLength)),
		validation.Field(&s.License, skillFrontmatterOptionalStringRule(schemaNonEmptyMinLength, skillLicenceMaxLength)),
		validation.Field(&s.Compatibility, skillFrontmatterOptionalStringRule(skillCompatibilityMinLength, skillCompatibilityMaxLength)),
		validation.Field(&s.AllowedTools, skillFrontmatterOptionalStringRule(schemaNonEmptyMinLength, noMaxLength)),
		validation.Field(&s.DisallowedTools, skillFrontmatterOptionalStringRule(schemaNonEmptyMinLength, noMaxLength)),
		validation.Field(&s.ArgumentHint, skillFrontmatterOptionalStringRule(schemaNonEmptyMinLength, skillArgumentHintMaxLength)),
		validation.Field(&s.Insert, skillFrontmatterOptionalStringRule(schemaNonEmptyMinLength, noMaxLength)),
		validation.Field(&s.DisableModelInvocation, validationRules.Nullable(validationRules.Type("boolean"))),
		validation.Field(&s.UserInvocable, validationRules.Nullable(validationRules.Type("boolean"))),
		validation.Field(&s.Arguments, skillFrontmatterArgumentsRule()),
		validation.Field(&s.Paths, skillFrontmatterPathsRule()),
		validation.Field(&s.Tags, validationRules.Nullable(
			validationRules.ArrayItems(validationRules.AllOf(
				validationRules.Type("string"),
				validationRules.MinLength(schemaNonEmptyMinLength),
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
	if max > noMaxLength {
		rules = append(rules, validationRules.MaxLength(max))
	}

	return validationRules.Nullable(validationRules.AllOf(rules...))
}

func skillFrontmatterArgumentsRule() validation.Rule {
	return validationRules.Nullable(validationRules.OneOf(
		validationRules.AllOf(
			validationRules.Type("string"),
			validationRules.MinLength(schemaNonEmptyMinLength),
		),
		validationRules.AllOf(
			validationRules.Type("array"),
			validationRules.ArrayItems(validationRules.AllOf(
				validationRules.Type("string"),
				validationRules.MinLength(schemaNonEmptyMinLength),
			)),
		),
		validationRules.Type("object"),
	))
}

func skillFrontmatterPathsRule() validation.Rule {
	return validationRules.Nullable(validationRules.OneOf(
		validationRules.AllOf(
			validationRules.Type("string"),
			validationRules.MinLength(schemaNonEmptyMinLength),
		),
		validationRules.AllOf(
			validationRules.Type("array"),
			validationRules.ArrayItems(validationRules.AllOf(
				validationRules.Type("string"),
				validationRules.MinLength(schemaNonEmptyMinLength),
			)),
		),
	))
}
