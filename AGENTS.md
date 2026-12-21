# Agent guidance

## Before starting

Review the skill descriptions in `.agents/skills/` and apply the skills
relevant to the task. If your harness does not load skills, use the
[catalogue](guides/skills.md#choose-a-skill) and read the relevant `SKILL.md`
files directly. Revisit the selection if the scope changes.

Check existing utilities and their tests before adding an implementation.
For a new Go module, consult `golang-utils-new-module` and plan how agents
will recognise when to use it.

## Before submitting

- Review the diff against the applicable skills, including any relevant to
  changes made during implementation.
- Check backwards compatibility, reuse of existing helpers and consistency
  with neighbouring packages. Use British English in prose.
- Run the relevant checks in [DEVELOPMENT.md](DEVELOPMENT.md) for each
  affected module. Report any checks you could not run.
- Update documentation and skills where the change affects their guidance.
  Use `golang-utils-versioning` to write a separate [news file](CONTRIBUTING.md#news-files) for each distinct change.
  For breaking changes use `.feature` with `:boom:`, never `.major`.
