---
name: golang-utils-configuration
description: Load typed configuration from files, environment and defaults, implement config.Validator and protect secrets during diagnostics.
metadata:
  scope: repo
  references: >-
    [configuration helpers](https://github.com/ARM-software/golang-utils/tree/master/utils/config)
    and [Viper](https://github.com/spf13/viper).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Resolve configuration before use

Give the owning package a typed configuration struct. Keep `mapstructure`
tags compatible with existing input. Implement `Validate() error` and make
conformance visible with `var _ config.IServiceConfiguration = (*Settings)(nil)`.

Choose the smallest `utils/config` loader matching the required sources.
For configurable loading, use a fresh destination and an explicit session:

```go
err := config.LoadUsing(&settings,
    config.WithViperSession(viper.New()),
    config.WithEnvVarPrefix("APP"),
    config.WithConfigFile(filename),
)
```

Check the error before publishing `settings`. Inspect the loader's
validation path before adding a second validation pass. Use `WithDefaultConfiguration`
for typed defaults. If custom decoders are necessary, distinguish additional
decoder options from replacement options.

Test precedence by setting the same field in defaults, a temporary file
and the environment. Include a deliberate zero or false field. Use the
secret converters in `utils/config` for logs; test nested fields with dummy
credentials and verify redaction does not modify live configuration.

References: [configuration helpers](https://github.com/ARM-software/golang-utils/tree/master/utils/config)
and [Viper](https://github.com/spf13/viper).
