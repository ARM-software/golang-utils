/*
 * Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package skills

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/filesystem"
	validationjsonschema "github.com/ARM-software/golang-utils/utils/validation/jsonschema"
)

func writeFSFile(t *testing.T, fsys filesystem.FS, filename, content string) {
	t.Helper()
	require.NoError(t, fsys.MkDirAll(filesystem.FilePathDir(fsys, filename), 0o755))
	require.NoError(t, fsys.WriteFile(filename, []byte(content), 0o644))
}

func newCustomSchema(t *testing.T) *validationjsonschema.Schema {
	t.Helper()

	fsys := filesystem.NewInMemoryFileSystem()
	writeFSFile(t, fsys, "schema.json", `{
	  "$schema": "https://json-schema.org/draft/2020-12/schema",
	  "$id": "schema.json",
	  "type": "object",
	  "required": ["name", "description", "license"],
	  "additionalProperties": false,
	  "properties": {
	    "name": {"type": "string"},
	    "description": {"type": "string"},
	    "license": {"type": "string"}
	  }
	}`)

	return validationjsonschema.NewJSONSchemaFile(
		validationjsonschema.WithTitle("custom"),
		validationjsonschema.WithID("schema.json"),
		validationjsonschema.WithLocalPath("schema.json"),
		validationjsonschema.WithFilesystem(fsys),
	)
}
