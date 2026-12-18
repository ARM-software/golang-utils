---
name: golang-utils-agent-skills
description: Add or review repository skills and work on discovery, parsing, validation, installation or synchronisation in utils/agent/skills.
metadata:
  scope: repo
  references: >-
    [Agent Skills specification](https://agentskills.io/specification),
    [repository skill library](https://github.com/ARM-software/golang-utils/tree/master/utils/agent/skills)
    and [skills CLI](https://github.com/vercel-labs/skills).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Maintain repository skills

Place a focused `SKILL.md` in `.agents/skills/golang-utils-<topic>/`.
Match `name` to the directory, describe when to use it, and set
`metadata.scope` to `repo`. Keep metadata values as strings. Put public
Markdown links in `metadata.references` and repeat them in the body so
readers can follow them without parsing YAML. Use British English, retain
exact identifiers and avoid machine-specific paths or private references.

Check examples against the package in the target branch. Add the topic to
`guides/skills.md`. From the repository root run
`npx skills add ./.agents/skills --list` to inspect discovery without installing.

When working on the Go library:

- Use `ParseSkillFile` for each explicit file to surface errors. Bulk parsing
  can skip invalid entries. Use `KeepContent` when the body is required.
- Inspect `DiscoverSkills` and `ScanSkills` for search roots, symlink behaviour
  and precedence. Test duplicates and invalid frontmatter with fixtures.
- `InstallSkills` adds selected entries. `SyncSkills` can remove existing
  entries, including when the selection is empty. Exercise it in an isolated
  managed directory and check that unrelated files survive.

Run `go -C utils/agent/skills test ./...` after changing the library.

References: [Agent Skills specification](https://agentskills.io/specification),
[repository skill library](https://github.com/ARM-software/golang-utils/tree/master/utils/agent/skills)
and [skills CLI](https://github.com/vercel-labs/skills).
