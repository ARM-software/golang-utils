---
name: golang-utils-paths
description: Manipulate and validate paths on an injected filesystem, including slash conversion, path rules, symlink policy and containment.
metadata:
  scope: repo
  references: >-
    [path helpers](https://github.com/ARM-software/golang-utils/blob/master/utils/filesystem/filepath.go)
    and [validation rules](https://github.com/ARM-software/golang-utils/blob/master/utils/filesystem/rules.go).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Identify the path namespace first

Keep URL paths, Git tree entries and `io/fs` names slash-separated. Reserve
`path/filepath` for the host OS. For `filesystem.FS`, use `FilePathJoin`,
`FilePathRel`, `FilePathDir`, `FilePathBase` and `FilePathExt` with that
filesystem. Convert with `FilePathFromSlash` on entry and `FilePathToSlash`
when producing portable names.

Validate untrusted relative names before cleaning or joining. `fs.ValidPath`
accepts `.` and treats backslashes as ordinary characters; account for both
when the result must identify a local file. A string prefix check cannot
distinguish sibling paths such as `data` and `data-old`.

For configuration use `filesystem.NewPathValidationRule(fsys, true)` for
syntax, `NewPathExistRule` for existence and `NewPathExtensionRule` for
extensions. Keep a separate regular-file check where directories are invalid.
These rules can access the filesystem, so choose a confined root first.

For a no-links policy inspect intermediate components as well as the final
one. Check whether the backend really supports link inspection. Metadata
checks alone cannot prevent concurrent replacement; enforce containment at
open time. Test missing files, traversal, both separator styles and links
inside and outside the root.

References: [path helpers](https://github.com/ARM-software/golang-utils/blob/master/utils/filesystem/filepath.go)
and [validation rules](https://github.com/ARM-software/golang-utils/blob/master/utils/filesystem/rules.go).
