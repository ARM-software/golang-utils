---
name: golang-utils-frontmatter
description: Extract typed YAML or JSON frontmatter with utils/serialisation, preserve document content and test delimiters, comments and line endings.
metadata:
  scope: repo
  references: >-
    [frontmatter interfaces](https://github.com/ARM-software/golang-utils/blob/master/utils/serialisation/frontmatter/interfaces.go)
    and [YAML extraction](https://github.com/ARM-software/golang-utils/tree/master/utils/serialisation/yaml/frontmatter).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Decide which parts of the document are needed

Use `utils/serialisation/frontmatter.NewParser` for metadata only. Choose
`NewDocumentParser` when the caller also needs the document body. Supply the
format appropriate to the input. A raw split on `---` can mistake a content
separator for the end of metadata.

For known YAML input, import `utils/serialisation/yaml/frontmatter` as
`yamlfrontmatter` and decode directly into a typed destination:

```go
var meta Metadata
content, err := yamlfrontmatter.ExtractDocumentWithDecode(ctx, reader, &meta)
if err != nil {
    return nil, err
}
```

The JSON frontmatter module provides the analogous helper. For `SKILL.md`
use `utils/agent/skills.ParseSkillFile` when schema validation is required.

`Parse` returns readers: keep the input alive until the body is consumed.
`Extract` materialises bytes. Choose `WithNormaliseContent` and
`WithDiscardIntroductoryComments` deliberately; default content preservation
matters for round trips. A buffer capacity is not a document size limit.
Test BOMs, CRLF, missing delimiters, an empty body and a second separator
inside the content.

References: [frontmatter interfaces](https://github.com/ARM-software/golang-utils/blob/master/utils/serialisation/frontmatter/interfaces.go)
and [YAML extraction](https://github.com/ARM-software/golang-utils/tree/master/utils/serialisation/yaml/frontmatter).
