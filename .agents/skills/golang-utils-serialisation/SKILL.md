---
name: golang-utils-serialisation
description: Read and write JSON and YAML with utils/serialisation, preserve wire compatibility, handle aliases and evaluate generated JSON encoders.
metadata:
  scope: repo
  references: >-
    [serialisation](https://github.com/ARM-software/golang-utils/tree/master/utils/serialisation),
    [easyjson](https://github.com/mailru/easyjson), [YAML conversion](https://pkg.go.dev/sigs.k8s.io/yaml)
    and [YAML 1.2.2](https://yaml.org/spec/1.2.2/).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Use the repository codecs

Prefer `utils/serialisation/json` and `utils/serialisation/yaml` for new
code. Keep the existing `utils/serialization` compatibility paths working.
Use the same typed model for both formats when their wire contracts match.
The YAML helpers convert through JSON, so check JSON tags, custom JSON
methods, number types and omission rules.

```go
var settings Settings
if err := yaml.Unmarshal(data, &settings); err != nil {
    return commonerrors.DescribeCircumstance(err, "decode settings")
}
return settings.Validate()
```

For streams use the package's contextual `NewDecoder` or `NewEncoder`.
Bound untrusted input before decoding. Quote ambiguous YAML scalars intended
as strings and test anchors and aliases against the actual parser. Conversion
through JSON does not preserve source comments, ordering or anchor syntax.

Before adding generated JSON methods, benchmark representative payloads.
Check for existing methods and avoid duplicate definitions or recursive
marshalling. Keep generated code reproducible with a module tool and
`go:generate`. Test wire compatibility before and after optimisation,
including unknown fields and `null`.

References: [serialisation](https://github.com/ARM-software/golang-utils/tree/master/utils/serialisation),
[easyjson](https://github.com/mailru/easyjson), [YAML conversion](https://pkg.go.dev/sigs.k8s.io/yaml)
and [YAML 1.2.2](https://yaml.org/spec/1.2.2/).
