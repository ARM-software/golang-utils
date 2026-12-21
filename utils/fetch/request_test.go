// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package fetch_test

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	"github.com/ARM-software/golang-utils/utils/fetch"
)

func TestRequestKind(t *testing.T) {
	for kind, name := range map[fetch.RequestKind]string{
		fetch.RequestKindFile: "file",
		fetch.RequestKindURL:  "url",
		fetch.RequestKindGit:  "git",
	} {
		t.Run(name, func(t *testing.T) {
			data, err := json.Marshal(kind)
			require.NoError(t, err)
			assert.Equal(t, strconv.Quote(name), string(data))
			var decoded fetch.RequestKind
			require.NoError(t, json.Unmarshal(data, &decoded))
			assert.Equal(t, kind, decoded)
		})
	}
	var zero fetch.RequestKind
	assert.False(t, zero.IsARequestKind())
	assert.Error(t, zero.UnmarshalText([]byte("unknown")))
}

func TestNewRequest(t *testing.T) {
	for _, tc := range []struct {
		kind fetch.RequestKind
		args []string
		want fetch.IRequest
	}{
		{fetch.RequestKindFile, []string{"a/b"}, fetch.File("a/b")},
		{fetch.RequestKindURL, []string{"https://example.org"}, fetch.URL("https://example.org")},
		{fetch.RequestKindGit, []string{"repo", "main", "file"}, fetch.Git("repo", "main", "file")},
	} {
		t.Run(tc.kind.String(), func(t *testing.T) {
			req, err := fetch.NewRequest(tc.kind, tc.args...)
			require.NoError(t, err)
			assert.Equal(t, tc.want, req)
			assert.Equal(t, tc.kind, req.Kind())
			collection.ForEachValues(func(args []string) {
				req, err := fetch.NewRequest(tc.kind, args...)
				errortest.AssertError(t, err, commonerrors.ErrInvalid)
				assert.Nil(t, req)
			}, nil, append(tc.args, "extra"))
		})
	}
	_, err := fetch.NewRequest(0)
	errortest.AssertError(t, err, commonerrors.ErrUnsupported)
	_, err = fetch.NewRequest(fetch.RequestKindGit, "repo", "main", "../file")
	errortest.AssertError(t, err, commonerrors.ErrInvalid)
	_, err = fetch.NewRequest(fetch.RequestKindURL, "https://user:secret@example.org")
	errortest.RequireError(t, err, commonerrors.ErrInvalid)
	assert.NotContains(t, err.Error(), "secret")
}

func TestRequestValidation(t *testing.T) {
	collection.ForEachValues[fetch.IRequest](func(req fetch.IRequest) {
		errortest.AssertError(t, req.Validate(), commonerrors.ErrInvalid)
	},
		fetch.File(""), fetch.URL(" "), fetch.Git("repo", " ", "file"),
		fetch.Git("", "main", "file"), fetch.Git("repo", "main", "../file"),
	)
	var missing *fetch.FileRequest
	_, err := fetch.RequestAs[*fetch.FileRequest](missing)
	errortest.AssertError(t, err, commonerrors.ErrUndefined)
	_, err = fetch.RequestAs[*fetch.FileRequest](fetch.URL("https://example.org/?token=secret"))
	errortest.RequireError(t, err, commonerrors.ErrInvalid)
	assert.NotContains(t, err.Error(), "secret")
}
