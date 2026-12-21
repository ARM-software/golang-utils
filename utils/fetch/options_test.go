// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package fetch_test

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	"github.com/ARM-software/golang-utils/utils/fetch"
	"github.com/ARM-software/golang-utils/utils/fetch/mocks"
)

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
