---
name: golang-utils-validation
description: Validate Go structs, nested configuration, collections and conditional fields with ozzo-validation and golang-utils validation rules.
metadata:
  scope: repo
  references: >-
    [ozzo-validation](https://github.com/go-ozzo/ozzo-validation)
    and [repository rules](https://github.com/ARM-software/golang-utils/tree/master/utils/validation).
---

# Put rules at the typed boundary

Decode into a typed value first. Establish which inputs are required, then
check syntax, range and relationships. Keep checks needing live dependencies
separate from pure validation. Prefer existing ozzo rules, then
`utils/validation`, then a small domain-specific rule.

All JSON Schema validation should be possible with the facilities provided
by `utils/validation` and `utils/validation/jsonschema`. Use the existing
rules for typed values and the schema validators for JSON or YAML documents.
If a required constraint is missing, extend the shared library and add a
regression test rather than implementing a separate validator in the caller.
See `golang-utils-json-schema` for schema authoring and validation examples.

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
