# Use repository skills in a coding harness

## What is a skill?

A skill is a set of reusable instructions for a specific task, such as
reviewing a Go interface or testing a module across operating systems.
You can [browse the skills](../.agents/skills/) yourself or ask a coding
agent to apply them.

The [Agent Skills specification](https://agentskills.io/specification)
defines a skill as a directory containing a `SKILL.md` file. Its YAML
frontmatter gives the skill a name and describes when to use it. A compatible
coding harness can use that description to select a relevant skill, then
load the Markdown instructions and examples when needed.

## Why use skills in golang-utils?

Some repository conventions are easy to miss when working in one package.
For example, a Go workspace can make a module's tests pass even when its
`go.mod` lacks a dependency. The `golang-utils-modules` skill explains how
to test the module independently with `GOWORK=off` and check its consumers
in the workspace.

Keeping this guidance alongside the code lets contributors review and update
it as the libraries change. You can refer to a skill by name instead of
explaining the same conventions in every session.

## Try a skill

Open the repository root in your harness. If it discovers `.agents/skills`
automatically, start a new session and ask, for example:

> Use `golang-utils-testing` to check whether this filesystem change needs
> native Windows and macOS tests.

If the harness lists the skill, you are ready. Otherwise, use the
[skills CLI](https://github.com/vercel-labs/skills) with Node.js and npm.
The examples use `npx` and version 1.11.0 of the CLI.

## Discover and install

From the repository root, preview the catalogue without installing anything:

```sh
npx skills@1.11.0 add ./.agents/skills --list
```

For a harness with a separate skills directory, run the following from the
**destination project**, replacing the path with the absolute path to your
source checkout. Select your harness when prompted.

```sh
npx skills@1.11.0 add /path/to/golang-utils/.agents/skills --skill golang-utils-testing
```

For a published version, use the GitHub repository instead. For example,
to install two skills for Claude Code in the current project:

```sh
npx skills@1.11.0 add ARM-software/golang-utils --skill golang-utils-testing golang-utils-platform --agent claude-code
npx skills@1.11.0 list
```

Omit `--skill` to choose interactively. Leave out `--global` to keep the
installation local to the project. `metadata.scope: repo` describes the
intended use; it does not control where the CLI installs files. Check the
destination before confirming: avoid installing over the source catalogue.

Restart the harness or refresh its skills, then ask it to name the skill
and explain which checks it recommends. If it cannot find the skill, check
the project root and the harness's search paths. Use `--copy` for a harness
that cannot follow symbolic links. Reinstall local copies after source changes.

## Choose a skill

Each name below takes the prefix `golang-utils-`. For example, `paths`
means `golang-utils-paths`.

| Task | Skills |
| --- | --- |
| Design and maintain packages | `api-design`, `interfaces`, `functional-options`, `generation` |
| Keep third-party types out of public APIs | `api-design`, `interfaces`, `compatibility`, `releases` |
| Choose module boundaries and create modules | `modules`, `new-module` |
| Modernise APIs without breaking existing callers | `compatibility`, `releases` |
| Choose a version increment or write and review one news file per distinct change | `versioning`, `releases` |
| Check behaviour across platforms | `testing`, `test-helpers`, `platform`, `error-handling` |
| Manage work and shutdown | `context`, `execution-groups`, `orchestration`, `resources`, `subprocess` |
| Read and write files | `filesystem`, `paths`, `safe-io` |
| [Load one schema, configuration file or release asset](../utils/fetch/README.md) from disk, HTTP(S) or Git with the same size and integrity checks | `fetch` |
| Connect to services | `git`, `http-clients`, `http-api` |
| Set, parse and sanitise HTTP headers or handle authorisation on redirects | `http-headers`, `http-clients` |
| Load and validate settings | `configuration`, `environment`, `validation` |
| Transform data | `collections`, `list-parsing`, `type-adapters` |
| Convert numeric types, lengths and byte limits with `safecast` | `type-adapters` |
| Check whether a string or pointer is blank, missing or set | `emptiness` |
| Work with structured documents | `serialisation`, `frontmatter`, `json-schema`, `agent-skills` |

### When to choose `fetch`

Ask what the application needs to do with the result. If it needs one
file, `fetch` lets it apply the same byte limit and optional SHA-256 check
whether the file lives on disk, behind a URL or in a Git repository.
For example, use `fetch` to read a schema at a specific Git commit, then
`json-schema` to validate a document against that schema.

Choose `filesystem` to enumerate a directory, `http-clients` to inspect
response headers or `git` to check out a working tree. The
[fetch guide](../utils/fetch/README.md) shows how to choose a source,
read a small file into memory or stream a download to temporary storage.
