---
name: golang-utils-new-module
description: Decide whether a Go utility needs its own module, create it under utils, register it in the workspace and teach agents when to use it through a companion skill.
metadata:
  scope: repo
  references: >-
    [Adding a new module](https://github.com/ARM-software/golang-utils/blob/master/guides/go-modules.md#adding-a-new-module),
    [Go module layout](https://go.dev/doc/modules/layout) and
    [Agent Skills specification](https://agentskills.io/specification).
---

# Create a module and explain when to use it

## Does the utility need its own module?

Start with a concrete caller. Search the existing packages, tests and skills
for the behaviour it needs. Extend the owning package if the behaviour fits
its API. Use a new package in the same module when a separate name is enough.

Create a module when consumers benefit from a separate dependency boundary.
For example, `utils/filesystem/filesystemtest` lets tests opt into fixture
helpers without adding their dependencies to `utils/filesystem`. Keep the
dependency pointing from the optional integration towards the core library.
Weigh that benefit against maintaining another `go.mod`, release and CI checks.
For a split, consult `golang-utils-modules` and preserve existing import paths.

## Set up the module

For a new `utils/example` directory, run these commands from the repository
root, substituting the chosen path:

```sh
go -C utils/example mod init github.com/ARM-software/golang-utils/utils/example
go work use ./utils/example
```

1. Check the Go version against neighbouring modules. Document the package
   and its intended use. Add a `doc.go` if the root otherwise has no Go files.
2. Declare versioned sibling dependencies and local relative `replace`
   directives. Declare any generators as module tools. Check for cycles,
   including test imports.
3. Check `.github/dependabot.yml` coverage and CI discovery from `go.work`.
   For platform-sensitive behaviour, follow `golang-utils-testing`.
4. With `GOWORK=off`, run `go mod tidy` and `go test -tags integration ./...`
   inside the module. Re-enable the workspace and test affected consumers.

## Make the module discoverable to agents

Normally include a companion skill in the same pull request. If agents would
already select an existing skill for the same task, extend that skill instead.
For example, fixture helpers belong in the testing skill if contributors
would look for them while writing tests.

- Describe the caller's problem in the skill description. An agent looking
  for a way to test symlink handling may not know the fixture module's name.
- Explain why to choose this module, when a neighbouring helper is enough
  and which assumptions or limitations matter.
- Show a minimal public API example and point to a working test. Check the
  example against the implementation and explain how to handle failures.
- Follow `golang-utils-agent-skills` for metadata, references, catalogue
  updates and validation. Check that a task phrased without the module name
  still points naturally to the right skill.

References: [Adding a new module](https://github.com/ARM-software/golang-utils/blob/master/guides/go-modules.md#adding-a-new-module),
[Go module layout](https://go.dev/doc/modules/layout) and
[Agent Skills specification](https://agentskills.io/specification).
