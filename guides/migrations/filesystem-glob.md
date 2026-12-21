<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# Migrating filesystem globbing to doublestar v4

`filesystem.Glob` and `FS.Glob` keep their signatures. Continue to call
`fs.Glob` on the filesystem you want to search. Use `filesystem.FilePathJoin`
to build patterns with that filesystem's separator.

## Why `Open` still uses a v3 type

Existing implementations and mocks need no changes. Doublestar v3's
`GlobOS` required an `Open` method returning `doublestar.File` so it could
list directories on an injected filesystem. Version 4 uses `io/fs` instead.

Go requires identical return types for a method to satisfy an interface.
`filesystem.LegacyDoubleStarFile` is an alias for v3's `doublestar.File`,
so both names refer to exactly the same type. Defining a new interface with
the same methods would break existing implementations. The alias is why v3
remains a dependency even though all globbing now uses v4.

`Open` and the alias are deprecated. Use `fs.GenericOpen(name)` to read files.
It returns `filesystem.File`. When implementing `FS`, keep the original
`Open` signature or use the alias to avoid importing v3 directly:

```go
func (f *MyFS) Open(name string) (filesystem.LegacyDoubleStarFile, error) {
    return f.GenericOpen(name)
}
```

## Calling doublestar directly

If you previously passed `fs` to `doublestar.GlobOS`, use `fs.Glob(pattern)`
for native paths. For v4 options, use `filesystem.ConvertToIOFilesystem(fs)`
and pass the result to `doublestar.Glob` with a relative, slash-separated
pattern. `doublestar.FilepathGlob` always searches the host filesystem.
