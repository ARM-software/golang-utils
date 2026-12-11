<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# Agent Skills

This package provides reusable helpers for discovering, validating, scanning,
rendering, and installing Agent Skills bundles.

## Main entry points

- `DiscoverSkills(...)` finds skill files in project or user locations
- `ParseSkillFile(...)` validates frontmatter and parses a single skill file
- `ParseSkillFiles(...)` and `ParseSkills(...)` parse explicit files or discover files under a root, respectively, skipping files that fail to parse
- `ScanSkills(...)` discovers and parses project and user skills, preferring project skills with the same name
- `InstallSkill(...)` installs a skill into a project
- `InstallSkills(...)` discovers and installs all skills matching the install options
- `SyncSkills(...)` replaces the skills in a destination with the selection from a registry
- `RenderSkill(...)` renders skills with a custom template; `RenderSkillToXML(...)` writes an Agent Skills XML catalogue

Discovery skips symbolic links by default. Pass `FollowSymlink()` to include
linked skill directories and `SKILL.md` files. Results use the link paths;
broken links and links back to an ancestor are skipped.
`DoNotFollowSymlink()` restores the default when composing options.

`InstallSkills` accepts the same discovery, parsing, and destination options as
`InstallSkill`, without requiring skill names up front. For example, copy only
the skills whose frontmatter sets `metadata.scope` to `tool`:

```go
err := skills.InstallSkills(ctx, registryFS, registryRoot, projectFS, projectRoot,
    skills.WithCopy(),
    skills.WithParsingOptions(skills.WithSkillMatching(func(frontmatter skills.SkillFrontMatter) bool {
        return frontmatter.Metadata["scope"] == "tool"
    })),
)
```

An empty selection succeeds without writing anything. If an installation
fails, skills already installed by that call remain in place.

Use `SyncSkills` with the same arguments and options to refresh a managed skills
directory. It validates the selection before removing existing skill directories
and links, keeps unrelated files such as `.keep`, and then installs the selected
skills. An empty selection clears the old skills. A failure after removal begins
can leave a partially synchronised destination.

Discovery and filtering can run concurrently. A lock beside the destination
coordinates removal and installation across processes using the same parent
directory. Unrelated parent directories can be synchronised independently.
In-memory filesystems use a lock scoped to the filesystem and parent directory
within the same process.

## Frontmatter schema

The default embedded frontmatter schema lives at:

- `schema/skill-frontmatter.schema.yaml`

It is the source of truth for validating skill frontmatter and follows the
Agent Skills specification:

- <https://agentskills.io/specification>

`DefaultFrontmatterSchema()` loads the embedded YAML schema through the
repository JSON Schema validation helpers, which already support YAML schema
documents.

### What the schema defines

The schema currently defines an object frontmatter with:

- required fields:
  - `name`
  - `description`
- string constraints such as:
  - minimum length
  - maximum length
  - name pattern validation
- structured optional fields such as:
  - `metadata`
  - `arguments`
  - `paths`
  - `hooks`
  - `tags`

The schema accepts additional properties. Parsed skills expose the fields
defined by the generated frontmatter type.

### How it is used

The schema is used in two complementary ways:

1. JSON Schema validation through the repository validation helpers
2. generated Go models plus handwritten runtime validation helpers

That means:

- YAML frontmatter is validated against the schema definition
- typed Go models can be generated from the same schema source
- runtime validation for generated types can stay aligned with the schema

### Schema evolution guidance

When changing the schema:

1. update `schema/skill-frontmatter.schema.yaml`
2. regenerate the Go models with `go generate ./...`
3. keep `skill_frontmatter_validation.go` aligned with the schema constraints
4. update or add tests for both schema validation and generated-type validation

For schema-specific notes, see `schema/README.md`.

## Generated Go types

Typed Go models for the schema are generated with
`github.com/atombender/go-jsonschema` and committed in:

- `skill_frontmatter_gen.go`

Regenerate them with:

```sh
go generate ./...
```

The generator instruction is kept in `types.go` and currently
produces the root type:

- `SkillFrontmatter`

The generated file is intentionally committed so callers and tests do not need
the generator at normal build time.

## Validation layering

This package uses a layered validation approach:

- schema validation checks decoded YAML frontmatter against the embedded schema
- generated-type validation checks `SkillFrontmatter` values through
  `(*SkillFrontmatter).Validate()`
- package-level validation adds skill-specific rules such as directory/name
  alignment and non-empty skill body checks

This separation keeps the YAML schema as the main contract while still allowing
package-specific runtime checks that are not purely schema-driven.
