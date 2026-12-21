// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package fetch_test

import (
	"context"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	"github.com/ARM-software/golang-utils/utils/fetch"
	"github.com/ARM-software/golang-utils/utils/fetch/mocks"
)

type trackedStream struct {
	io.Reader
	closed   bool
	closeErr error
}

func (b *trackedStream) Close() error { b.closed = true; return b.closeErr }

func TestFetchBytesNilInputs(t *testing.T) {
	f := mocks.NewMockIFetcher(gomock.NewController(t))
	_, _, err := fetch.FetchBytes(t.Context(), f, nil)
	errortest.AssertError(t, err, commonerrors.ErrUndefined)
	req := fetch.File("a")
	f.EXPECT().Fetch(t.Context(), req).Return(nil, nil)
	_, _, err = fetch.FetchBytes(t.Context(), f, req)
	errortest.AssertError(t, err, commonerrors.ErrUndefined)
}

func TestFetchBytesReadAndCloseFailures(t *testing.T) {
	f := mocks.NewMockIFetcher(gomock.NewController(t))
	req := fetch.File("a")
	closeErr := commonerrors.New(commonerrors.ErrUnexpected, "close failed")
	collection.ForEachValues(func(readErr error) {
		b := &trackedStream{Reader: strings.NewReader("partial"), closeErr: closeErr}
		if readErr != nil {
			b.Reader = io.MultiReader(b.Reader, iotest.ErrReader(readErr))
		}
		f.EXPECT().Fetch(t.Context(), req).Return(&fetch.Result{Content: b}, nil)
		data, _, err := fetch.FetchBytes(t.Context(), f, req)
		assert.Nil(t, data)
		assert.True(t, b.closed)
		assert.ErrorIs(t, err, closeErr)
		if readErr != nil {
			assert.ErrorIs(t, err, readErr)
		}
	}, nil, io.ErrUnexpectedEOF)
}

func TestDefaultStreamLimit(t *testing.T) {
	settings, err := fetch.NewSettings(struct{}{})
	require.NoError(t, err)
	body := io.NopCloser(io.LimitReader(zeroReader{}, fetch.DefaultMaxBytes+1))
	result := settings.Result(t.Context(), body, &fetch.Source{})
	defer result.Content.Close()
	n, err := io.Copy(io.Discard, result.Content)
	assert.Equal(t, fetch.DefaultMaxBytes, n)
	errortest.AssertError(t, err, fetch.ErrTooLarge)
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) { clear(p); return len(p), nil }

func TestFetchBytes(t *testing.T) {
	f := mocks.NewMockIFetcher(gomock.NewController(t))
	req := fetch.File("a")
	const digest = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	for _, tc := range []struct {
		input string
		want  error
	}{
		{"abc", nil}, {"abcd", fetch.ErrTooLarge}, {"abd", fetch.ErrDigest},
	} {
		b := &trackedStream{Reader: strings.NewReader(tc.input)}
		source := &fetch.Source{Path: "a"}
		f.EXPECT().Fetch(t.Context(), req, gomock.Any(), gomock.Any()).Return(&fetch.Result{Content: b, Source: source}, nil)
		data, src, err := fetch.FetchBytes(t.Context(), f, req, fetch.WithMaxBytes(3), fetch.WithSHA256(digest))
		assert.True(t, b.closed)
		assert.Same(t, source, src)
		if tc.want == nil {
			assert.NoError(t, err)
			assert.Equal(t, "abc", string(data))
		} else {
			errortest.AssertError(t, err, tc.want)
			assert.Nil(t, data)
		}
	}
}

func TestEmptyFile(t *testing.T) {
	const emptySHA256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	f := mocks.NewMockIFetcher(gomock.NewController(t))
	req := fetch.File("empty")
	for _, tc := range []struct {
		digest string
		want   error
	}{{emptySHA256, nil}, {strings.Repeat("0", 64), fetch.ErrDigest}} {
		body := &trackedStream{Reader: strings.NewReader("")}
		f.EXPECT().Fetch(t.Context(), req, gomock.Any(), gomock.Any()).Return(&fetch.Result{Content: body}, nil)
		data, _, err := fetch.FetchBytes(t.Context(), f, req, fetch.WithMaxBytes(0), fetch.WithSHA256(tc.digest))
		assert.Empty(t, data)
		assert.True(t, body.closed)
		if tc.want == nil {
			assert.NoError(t, err)
		} else {
			errortest.AssertError(t, err, tc.want)
		}
	}
}

func TestStreamCompletion(t *testing.T) {
	s, err := fetch.NewSettings(struct{}{}, fetch.WithSHA256(strings.Repeat("0", 64)))
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	collection.ForEachValues(func(want error) {
		r := s.Result(ctx, io.NopCloser(strings.NewReader("abc")), &fetch.Source{})
		_, err := io.ReadFull(r.Content, make([]byte, 3))
		require.NoError(t, err)
		if want == context.Canceled {
			cancel()
		}
		_, err = io.ReadAll(r.Content)
		_ = r.Content.Close()
		errortest.AssertError(t, err, want)
	}, fetch.ErrDigest, context.Canceled)
}
