// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package fetch_test

import (
	"io"
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	"github.com/ARM-software/golang-utils/utils/fetch"
	"github.com/ARM-software/golang-utils/utils/fetch/mocks"
	"github.com/ARM-software/golang-utils/utils/units/size"
)

func TestMaxSize(t *testing.T) {
	for _, tc := range []struct {
		option fetch.FetchOption
		bytes  int
	}{
		{fetch.WithMaxSize(1.5 * size.KiB), 1536},
		{fetch.WithMaxSize("1.5 KiB"), 1536},
		{fetch.WithMaxSize("0.001 MB"), 1000},
		{fetch.WithMaxSize("0 B"), 0},
	} {
		settings, err := fetch.NewSettings(struct{}{}, tc.option)
		require.NoError(t, err)
		for _, n := range []int{tc.bytes, tc.bytes + 1} {
			body := io.NopCloser(strings.NewReader(strings.Repeat("a", n)))
			result := settings.Result(t.Context(), body, &fetch.Source{})
			data, err := io.ReadAll(result.Content)
			require.NoError(t, result.Content.Close())
			assert.Len(t, data, tc.bytes)
			if n == tc.bytes {
				require.NoError(t, err)
			} else {
				errortest.AssertError(t, err, fetch.ErrTooLarge)
			}
		}
	}
	collection.ForEachValues(func(opt fetch.FetchOption) {
		_, err := fetch.NewSettings(struct{}{}, opt)
		errortest.AssertError(t, err, commonerrors.ErrOutOfRange)
	}, fetch.WithMaxSize(-1), fetch.WithMaxSize(0.5), fetch.WithMaxSize(math.NaN()),
		fetch.WithMaxSize(math.Inf(1)), fetch.WithMaxSize(8*size.EiB),
		fetch.WithMaxSize("0.1 KiB"), fetch.WithMaxSize("9223372036854775808 B"))
	collection.ForEachValues(func(text string) {
		_, err := fetch.NewSettings(struct{}{}, fetch.WithMaxSize(text))
		errortest.AssertError(t, err, commonerrors.ErrInvalid)
	}, "", "10 unknown", "1 MiB extra", "invalid 2 MB")
}

func TestOptionGroupIsolation(t *testing.T) {
	type config struct{ enabled bool }
	disable := fetch.Option(func(c *config) error {
		c.enabled = false
		return nil
	})
	options := []fetch.FetchOption{disable, fetch.WithMaxBytes(0)}
	group := fetch.WithOptions(options...)
	options[0] = nil
	defaults, err := fetch.NewSettings(config{enabled: true}, fetch.WithMaxBytes(1))
	require.NoError(t, err)
	foreign := fetch.Option(func(*int) error { return nil })
	collection.ForEachValues(func(bad fetch.FetchOption) {
		_, err := defaults.Apply(fetch.WithOptions(group, bad))
		errortest.AssertError(t, err, fetch.ErrUnsupportedOption)
	}, nil, foreign)
	for _, tc := range []struct {
		opts    []fetch.FetchOption
		enabled bool
		want    error
	}{
		{[]fetch.FetchOption{fetch.WithMaxBytes(2), group}, false, fetch.ErrTooLarge},
		{[]fetch.FetchOption{group, fetch.WithMaxBytes(1)}, false, nil},
		{nil, true, nil},
	} {
		settings, err := defaults.Apply(tc.opts...)
		require.NoError(t, err)
		result := settings.Result(t.Context(), io.NopCloser(strings.NewReader("a")), &fetch.Source{})
		_, err = io.ReadAll(result.Content)
		_ = result.Content.Close()
		assert.Equal(t, tc.enabled, settings.Backend.enabled)
		if tc.want == nil {
			assert.NoError(t, err)
		} else {
			errortest.AssertError(t, err, tc.want)
		}
	}
}

func TestGroupedOptionsOnRawStream(t *testing.T) {
	f := mocks.NewMockIFetcher(gomock.NewController(t))
	req := fetch.File("file")
	body := &trackedStream{Reader: strings.NewReader("abc")}
	f.EXPECT().Fetch(t.Context(), req, gomock.Any()).Return(&fetch.Result{Content: body}, nil)
	data, _, err := fetch.FetchBytes(t.Context(), f, req, fetch.WithOptions(fetch.WithMaxBytes(2)))
	errortest.AssertError(t, err, fetch.ErrTooLarge)
	assert.Nil(t, data)
	assert.True(t, body.closed)
}
