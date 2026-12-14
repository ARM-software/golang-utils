// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package frontmatter

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	core "github.com/ARM-software/golang-utils/utils/serialisation/frontmatter"
)

func TestExtractDocument(t *testing.T) {
	for _, test := range []struct {
		name, input, metadata, body string
	}{
		{"standard", "---\ntitle: Test\n---\n\nBody  text\n", "title: Test\n", "\nBody  text\n"},
		{"document end", "---\ntitle: Test\n...\nBody", "title: Test\n", "Body"},
		{"tagged", "---yaml\ntitle: Test\n---\nBody", "title: Test\n", "Body"},
		{"preamble and CRLF", "\xef\xbb\xbf<!-- intro -->\r\n---\r\ntitle: Test\r\n---\r\n\r\nBody\r\n", "title: Test\r\n", "\xef\xbb\xbf<!-- intro -->\r\n\r\nBody\r\n"},
		{"absent", "<!-- intro -->\nBody\r\n", "", "<!-- intro -->\nBody\r\n"},
		{"empty metadata", "---\n---\nBody", "", "Body"},
		{"empty document", "", "", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			metadata, body, err := ExtractDocument(context.Background(), strings.NewReader(test.input))
			require.NoError(t, err)
			assert.Equal(t, test.metadata, string(metadata))
			assert.Equal(t, test.body, string(body))
		})
	}

	metadata, body, err := ExtractDocument(context.Background(), strings.NewReader("<!-- intro -->\n---\ntitle: Test\n---\n\r\n Body\r\n"),
		core.WithDiscardIntroductoryComments(true), core.WithNormaliseContent(true))
	require.NoError(t, err)
	assert.Equal(t, "title: Test\n", string(metadata))
	assert.Equal(t, "Body", string(body))

	_, _, err = ExtractDocument(context.Background(), strings.NewReader("---\ntitle: Test\n"))
	errortest.AssertError(t, err, commonerrors.ErrNotFound)
}

func TestExtractDocumentWithIndentedFenceInScalar(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name, opening, metadata, closing string
	}{
		{"literal scalar with separator", "---\n", "description: |\n  before\n  ---\n  after\n", "---\n"},
		{"literal scalar with document end", "---\r\n", "description: |\r\n  ...\r\n  ---\r\n  after\r\n", "... \t\r\n"},
		{"folded scalar with tagged opener", "---yaml\n", "description: >\n  ---\n  after\n", "---\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			input := strings.NewReader(strings.Join([]string{test.opening, test.metadata, test.closing, "Body"}, ""))
			metadata, body, err := ExtractDocument(context.Background(), input)
			require.NoError(t, err)
			assert.Equal(t, test.metadata, string(metadata))
			assert.Equal(t, "Body", string(body))
		})
	}

	t.Run("missing closing fence", func(t *testing.T) {
		t.Parallel()

		_, _, err := ExtractDocument(context.Background(), strings.NewReader("---\ndescription: |\n  ---"))
		errortest.AssertError(t, err, commonerrors.ErrNotFound)
	})
}

func TestExtractContent(t *testing.T) {
	const input = "<!-- intro -->\n---\ntitle: [invalid\n---\n\r\n Body\r\n"
	body, err := ExtractContent(context.Background(), strings.NewReader(input),
		core.WithDiscardIntroductoryComments(true), core.WithNormaliseContent(true))
	require.NoError(t, err)
	assert.Equal(t, "Body", string(body))

	const unclosed = "---\ntitle: Test\n"
	_, _, documentErr := ExtractDocument(context.Background(), strings.NewReader(unclosed))
	_, err = ExtractContent(context.Background(), strings.NewReader(unclosed))
	errortest.AssertError(t, documentErr, commonerrors.ErrNotFound)
	errortest.AssertError(t, err, commonerrors.ErrNotFound)
}
