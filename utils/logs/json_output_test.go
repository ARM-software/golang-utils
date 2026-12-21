// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package logs

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStructuredJSONLoggersEmitEnvelopes(t *testing.T) {
	constructors := []struct {
		name   string
		create func(WriterWithSource, string, string) (Loggers, error)
	}{
		{name: "owned writer", create: NewStructuredJSONLogger},
		{name: "borrowed writer", create: NewStructuredJSONLoggerWithWriter},
		{name: "buffered owned writer", create: func(writer WriterWithSource, loggerSource, source string) (Loggers, error) {
			return NewStructuredJSONLoggerForSlowWriter(writer, 1024, time.Millisecond, loggerSource, source, nil)
		}},
		{name: "buffered borrowed writer", create: func(writer WriterWithSource, loggerSource, source string) (Loggers, error) {
			return NewStructuredJSONLoggerForSlowWriterWithoutClosingWriter(writer, 1024, time.Millisecond, loggerSource, source, nil)
		}},
	}

	for _, constructor := range constructors {
		t.Run(constructor.name, func(t *testing.T) {
			reader, writer, err := os.Pipe()
			require.NoError(t, err)
			stdout := os.Stdout
			os.Stdout = writer
			t.Cleanup(func() {
				os.Stdout = stdout
				_ = writer.Close()
				_ = reader.Close()
			})

			logger, err := constructor.create(NewStructuredStdWriter(), "Inspect", "initial source")
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, logger.Close()) })
			logger.Log("first record")
			require.NoError(t, logger.SetLogSource("changed source"))
			require.NoError(t, logger.SetLoggerSource("Publish"))
			logger.LogError("second record")
			require.NoError(t, logger.Close())

			_, err = writer.Write(nil)
			require.NoError(t, err, "closing the logger must leave stdout open")
			require.NoError(t, writer.Close())
			payload, err := io.ReadAll(reader)
			require.NoError(t, err)

			lines := strings.Split(strings.TrimSpace(string(payload)), "\n")
			require.Len(t, lines, 2)
			for i, expected := range []struct{ message, severity, source, logSource string }{
				{"first record", "info", "Inspect", "initial source"},
				{"second record", "error", "Publish", "changed source"},
			} {
				var envelope struct {
					Source  string         `json:"source"`
					Content map[string]any `json:"content"`
				}
				require.NoError(t, json.Unmarshal([]byte(lines[i]), &envelope))
				assert.Equal(t, expected.logSource, envelope.Source)
				record := envelope.Content
				require.NotEmpty(t, record)
				assert.NotEmpty(t, record["ctime"])
				assert.Equal(t, expected.message, record["message"])
				assert.Equal(t, expected.severity, record["severity"])
				assert.Equal(t, expected.source, record["source"])
			}
		})
	}
}

func TestLegacyJSONLoggerStdoutRemainsUnchanged(t *testing.T) {
	reader, writer, err := os.Pipe()
	require.NoError(t, err)
	stdout := os.Stdout
	os.Stdout = writer
	t.Cleanup(func() {
		os.Stdout = stdout
		_ = writer.Close()
		_ = reader.Close()
	})

	logger, err := NewJSONLogger(NewStdWriterWithSource(), "Inspect", "initial source")
	require.NoError(t, err)
	logger.Log("legacy record")
	require.NoError(t, logger.SetLogSource("changed source"))
	require.NoError(t, logger.Close())
	require.NoError(t, writer.Close())
	payload, err := io.ReadAll(reader)
	require.NoError(t, err)

	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(payload), "\r\n", "\n")), "\n")
	require.Len(t, lines, 3)
	assert.Equal(t, "Source: initial source", lines[0])
	assert.Equal(t, "Source: changed source", lines[2])
	var record map[string]any
	require.NoError(t, json.Unmarshal([]byte(lines[1]), &record))
	assert.Equal(t, "legacy record", record["message"])
	assert.Equal(t, "Inspect", record["source"])
	assert.Equal(t, "info", record["severity"])
	assert.NotEmpty(t, record["ctime"])
	assert.NotContains(t, record, "content")
}
