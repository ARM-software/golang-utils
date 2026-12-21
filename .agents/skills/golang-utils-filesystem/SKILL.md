---
name: golang-utils-filesystem
description: Select, inject and adapt filesystem.FS implementations for OS roots, memory, embedded files, archives and io/fs interoperability.
metadata:
  scope: repo
  references: >-
    [constructors](https://github.com/ARM-software/golang-utils/blob/master/utils/filesystem/filesystem.go)
    and [io/fs](https://pkg.go.dev/io/fs).
---

# Match the filesystem to its owner

Accept `filesystem.FS` where a caller chooses storage. Pass that same value
through reads, metadata checks, validation and writes. Package-level helpers
can use a global filesystem and silently bypass the injected one.

| Requirement | Starting point |
| --- | --- |
| Host files with no additional root | `NewStandardFileSystem()` |
| OS directory with enforced containment | `NewOsBasePathFs(base)` |
| Isolated writable fixture | `NewInMemoryFileSystem()` |
| Embedded data | `NewEmbedFileSystem(&assets)` |
| View of an existing filesystem | `NewReadOnlyFs`, `NewRegexpFs` or `NewBasePathFs` |
| Standard library integration | `ConvertToIOFilesystem` or `ConvertFromIOFilesystem` |

Close a root you create. Views share the source's lifetime. `NewBasePathFs`
uses the source's separator, including slash paths on Windows, and only
restricts paths lexically. Use `NewOsBasePathFs` for OS symlink
containment. For ZIP and TAR readers inspect the archive constructors and
limits before exposing a view. Check which operations an adapter supports
instead of assuming every `io/fs.FS` can write or inspect links.

When a policy requires rejecting symbolic links, check for `IStater` and
require `LstatIfPossible` to return no error and `true` for each component.
With `false`, a regular file mode may describe a link target. A metadata
check alone cannot prevent the path from changing before it is opened.

Use `fs.Glob(filesystem.FilePathJoin(fs, dir, "**", "*.go"))` for recursive
matches on an injected filesystem. `doublestar.FilepathGlob` searches the host
instead. Use `GenericOpen` for reading files. Custom `FS` implementations
must retain the `LegacyDoubleStarFile` return type on `Open` for compatibility
with doublestar v3 and can delegate to `GenericOpen`.

Exercise the same behaviour with `filesystemtest.NewTestFs` on more than one
backend. Use an OS-backed temporary root for concurrent access, permissions
and link behaviour. Avoid changing process-wide filesystem state in tests.

References: [constructors](https://github.com/ARM-software/golang-utils/blob/master/utils/filesystem/filesystem.go)
and [io/fs](https://pkg.go.dev/io/fs).
