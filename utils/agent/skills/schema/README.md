<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# Skill frontmatter schema

This directory contains the default Agent Skills frontmatter schema used by the
`utils/agent/skills` package.

## Files

- `skill-frontmatter.schema.yaml` — canonical YAML schema source

## Purpose

The schema defines the expected YAML frontmatter shape for `SKILL.md` files.
The package uses it to validate frontmatter when parsing skill files, including
when scanning or installing skills.

## Specification references

The schema includes references back to the Agent Skills specification:

- <https://agentskills.io/specification>

## Why YAML

The schema is stored as YAML because the surrounding feature already works with
YAML frontmatter and the repository validation helpers support YAML schema
documents directly.

At runtime the validation helpers can load the YAML schema and convert it as
needed for JSON Schema validation.

## Generated types

The schema also drives generated Go types through:

- `github.com/atombender/go-jsonschema`

The generator instruction lives in:

- `../types.go`

and currently generates:

- `../skill_frontmatter_gen.go`

with root type:

- `SkillFrontmatter`

## Updating the schema

When updating `skill-frontmatter.schema.yaml`:

1. edit the schema
2. run `go generate ./...` from `utils/agent/skills`
3. review changes in `skill_frontmatter_gen.go`
4. ensure `skill_frontmatter_validation.go` still mirrors the schema rules
5. run the package tests

## Notes on compatibility

- `name` and `description` are required
- `name` is restricted to the repository's skill-name pattern
- `metadata` values are strings
- `arguments` and `paths` intentionally accept multiple shapes
- `additionalProperties: true` allows custom frontmatter extensions

Custom frontmatter keys are accepted during schema validation. The generated
Go type exposes the schema-defined fields.
