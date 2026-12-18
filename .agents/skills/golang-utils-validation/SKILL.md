---
name: golang-utils-validation
description: Validate Go structs, nested configuration, collections and conditional fields with ozzo-validation and golang-utils validation rules.
metadata:
  scope: repo
  references: >-
    [ozzo-validation](https://github.com/go-ozzo/ozzo-validation)
    and [repository rules](https://github.com/ARM-software/golang-utils/tree/master/utils/validation).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Put rules at the typed boundary

Decode into a typed value first. Establish which inputs are required, then
check syntax, range and relationships. Keep checks needing live dependencies
separate from pure validation. Prefer existing ozzo rules, then
`utils/validation`, then a small domain-specific rule.

For a configuration with a `Port` field, alias the repository package to
`rules` and import `github.com/go-ozzo/ozzo-validation/v4` as `validation`:

```go
func (c *Settings) Validate() error {
    if err := config.ValidateEmbedded(c); err != nil {
        return err
    }
    return validation.ValidateStruct(c,
        validation.Field(&c.Port, rules.Required, rules.IsPort),
    )
}
```

Use `validation.When` for conditional requirements. Check whether a rule
accepts empty values before assuming it enforces presence. Preserve explicit
false and zero when they are valid. For maps and collections inspect
`RequiredProperties`, `RequiredItemKeys` and `OneOfProperties` before writing
custom loops. For files use the injected filesystem's rules.

Test the missing case, invalid values, exact boundaries and nested failures.
Keep field names recognisable to the caller. Do not change global validation
settings while other goroutines are validating.

References: [ozzo-validation](https://github.com/go-ozzo/ozzo-validation)
and [repository rules](https://github.com/ARM-software/golang-utils/tree/master/utils/validation).
