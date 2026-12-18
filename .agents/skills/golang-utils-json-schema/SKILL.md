---
name: golang-utils-json-schema
description: Author, embed and validate JSON Schema for JSON or YAML inputs, and regenerate Go models from a canonical schema in golang-utils.
metadata:
  scope: repo
  references: >-
    [structuring JSON Schema](https://json-schema.org/understanding-json-schema/structuring),
    [go-jsonschema](https://github.com/atombender/go-jsonschema)
    and [schema validation](https://github.com/santhosh-tekuri/jsonschema).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Keep validation and generated models aligned

Identify the authoritative schema, draft and `$id`. For a vendored schema
record its public origin and pinned revision. Reuse definitions via `$ref`;
give array elements stable names when generating Go types. Decide explicitly
whether unknown properties are accepted. A YAML alias is a document feature,
not a schema reference.

Use `utils/agent/skills/schema` as a worked example. `schema.go` embeds the
YAML files and `types.go` declares the model generator. Edit the canonical
schema, regenerate from the owning module, inspect the resulting field types
and update handwritten validation separately.

For the runtime boundary import `utils/validation/jsonschema`:

```go
schema := jsonschema.NewJSONSchemaFile(
    jsonschema.WithFilesystem(fsys),
    jsonschema.WithLocalPath("schema/settings.yaml"),
    jsonschema.WithID(schemaID),
    jsonschema.WithFileLimits(limits),
)
return jsonschema.ValidateRawYAMLAgainstSchema(ctx, data, &schemaID, *schema)
```

Use `ValidateRawJSONAgainstSchema` for JSON, or a reusable file validator
for repeated work. Supply referenced schemas locally and check their IDs.
Test valid and invalid instances, absent required fields, unresolved references
and the generated type's decoding behaviour. Run offline with local fixtures.

References: [structuring JSON Schema](https://json-schema.org/understanding-json-schema/structuring),
[go-jsonschema](https://github.com/atombender/go-jsonschema)
and [schema validation](https://github.com/santhosh-tekuri/jsonschema).
