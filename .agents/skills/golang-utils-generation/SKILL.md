---
name: golang-utils-generation
description: Maintain reproducible go:generate workflows, module tools, enumer enums, mockgen and generated Go types in golang-utils.
metadata:
  scope: repo
  references: >-
    [Go generate](https://go.dev/blog/generate),
    [Go tool](https://pkg.go.dev/cmd/go#hdr-Run_specified_go_tool) and
    [enumer](https://github.com/dmarkham/enumer).
---

# Generate from the owning module

Find the source declaration and its nearest `go.mod`. Check the generator's
version and existing flags before changing generated output. Declare tools in
that module using `go get -tool package@version` when absent. Invoke them
with `go tool` rather than depending on an executable installed globally.

For a new closed set of choices such as request kinds or install methods,
use a typed `iota` enum and generate its helpers with `go tool enumer`
instead of declaring string constants or writing parsers by hand.
Keep strings for open-ended values and preserve existing public types.

Decide whether zero is a valid value, preserve established
numeric assignments and check the wire representation before adding `iota`
members. See `utils/collection/parseLists.go`:

```go
//go:generate go tool enumer -type=PairSplitMode -text -json -yaml
```

Use `iota + 1` when zero means unset and `-linecomment` when external
names differ from Go identifiers, as in `utils/agent/skills/types.go`. Test
round trips, unknown values and previous spellings. For interfaces check
both mock destinations; for schema models change the schema first.

Directives run from the package directory. Use `$GOFILE` and `$GOPACKAGE`
where appropriate. Shell pipes, globbing and command substitution are not
implicit. Prefer a small Go generator for multi-step portable tasks.

Run `go generate -tags integration ./...` in the module, review the diff,
then regenerate to check reproducibility. Run `go vet ./...` and the affected
tests. Do not hand-edit generated files.

References: [Go generate](https://go.dev/blog/generate),
[Go tool](https://pkg.go.dev/cmd/go#hdr-Run_specified_go_tool) and
[enumer](https://github.com/dmarkham/enumer).
