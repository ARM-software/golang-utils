<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# Migrating filesystem globbing to doublestar v4

`filesystem.Glob` and `FS.Glob` keep their signatures. Continue to call
`fs.Glob` on the filesystem you want to search. Use `filesystem.FilePathJoin`
to build patterns with that filesystem's separator.

## Custom filesystems and mocks

`FS.Open` and `VFS.Open` now return `filesystem.File` instead of
`doublestar.File` from v3. Go requires an exact return type to satisfy an
interface. Update custom implementations, function values and interfaces
that name the old type. If `GenericOpen` already opens files for reading,
delegate to it:

```go
func (f *MyFS) Open(name string) (filesystem.File, error) {
    return f.GenericOpen(name)
}
```

Regenerate mocks for any interfaces you maintain. Update expectations for
`Open` to return a `filesystem.File`, not a stub with only `Readdir` and
`Close`. Remove unused v3 imports and run `go mod tidy`.

## Calling doublestar directly

If you previously passed `fs` to `doublestar.GlobOS`, use `fs.Glob(pattern)`
for native paths. For v4 options, use `filesystem.ConvertToIOFilesystem(fs)`
and pass the result to `doublestar.Glob` with a relative, slash-separated
pattern. `doublestar.FilepathGlob` always searches the host filesystem.
