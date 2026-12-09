/*
 * Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package skills

import (
	"embed"
	"sync"

	"github.com/ARM-software/golang-utils/utils/filesystem"
	validationjsonschema "github.com/ARM-software/golang-utils/utils/validation/jsonschema"
)

const defaultSchemaPath = "schema/skill-frontmatter.schema.yaml"

//go:embed schema/*.yaml
var embeddedSchemas embed.FS

var (
	defaultSchemaOnce sync.Once
	defaultSchemaDef  *validationjsonschema.Schema
	defaultSchemaErr  error
)

// DefaultFrontmatterSchema returns the embedded default Agent Skills frontmatter YAML schema.
func DefaultFrontmatterSchema() (*validationjsonschema.Schema, error) {
	defaultSchemaOnce.Do(func() {
		embeddedFS, err := filesystem.NewEmbedFileSystem(&embeddedSchemas)
		if err != nil {
			defaultSchemaErr = err
			return
		}

		defaultSchemaDef = validationjsonschema.NewJSONSchemaFile(
			validationjsonschema.WithTitle("agent skill frontmatter"),
			validationjsonschema.WithID(defaultSchemaPath),
			validationjsonschema.WithLocalPath(defaultSchemaPath),
			validationjsonschema.WithFilesystem(embeddedFS),
		)
	})
	if defaultSchemaErr != nil {
		return nil, defaultSchemaErr
	}

	copy := *defaultSchemaDef
	return &copy, nil
}
