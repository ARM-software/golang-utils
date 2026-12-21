// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package paginationtest

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/collection/pagination"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
)

func TestStreamPaginator(t *testing.T) {
	tests := []struct {
		paginator    func(context.Context, pagination.IStream) (pagination.IGenericStreamPaginator, error)
		name         string
		generateFunc func() (firstPage pagination.IStream, itemTotal int64, err error)
		dryOut       bool
	}{
		{
			paginator: func(ctx context.Context, collection pagination.IStream) (pagination.IGenericStreamPaginator, error) {
				paginator, err := pagination.NewStaticPageStreamPaginator(ctx, time.Second, 10*time.Millisecond, func(context.Context) (pagination.IStaticPageStream, error) {
					return collection, nil
				}, fetchNextPage, fetchFuturePage)
				return paginator, err
			},
			generateFunc: GenerateMockStreamWithEnding,
			name:         "stream paginator over a stream of static pages with known ending",
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStream) (pagination.IGenericStreamPaginator, error) {
				paginator, err := pagination.NewStreamPaginator(ctx, time.Second, 10*time.Millisecond, func(context.Context) (pagination.IStream, error) {
					return collection, nil
				})
				return paginator, err
			},
			generateFunc: GenerateMockStreamWithEnding,
			name:         "stream paginator over a stream of dynamic pages but with a known ending",
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStream) (pagination.IGenericStreamPaginator, error) {
				paginator, err := pagination.NewStreamPaginator(ctx, time.Second, 10*time.Millisecond, func(context.Context) (pagination.IStream, error) {
					return collection, nil
				})
				return paginator, err
			},
			name:         "stream paginator over a running dry stream of dynamic pages",
			generateFunc: GenerateMockStream,
			dryOut:       true,
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStream) (pagination.IGenericStreamPaginator, error) {
				paginator, err := pagination.NewStaticPageStreamPaginator(ctx, time.Second, 10*time.Millisecond, func(context.Context) (pagination.IStaticPageStream, error) {
					return collection, nil
				}, fetchNextPage, fetchFuturePage)
				if paginator != nil {
					// Indicate the stream will run out.
					err = paginator.DryUp()
				}
				return paginator, err
			},
			name:         "stream paginator over a running dry stream of static pages",
			generateFunc: GenerateMockStream,
			dryOut:       true,
		},
	}

	for te := range tests {
		test := tests[te]
		for i := 0; i < 10; i++ {
			mockPages, expectedCount, err := test.generateFunc()
			require.NoError(t, err)
			t.Run(fmt.Sprintf("%v-#%v-[%v items]", test.name, i, expectedCount), func(t *testing.T) {
				paginator, err := test.paginator(context.TODO(), mockPages)
				require.NoError(t, err)
				count := int64(0)
				for {
					if !paginator.HasNext() { //nolint:staticcheck
						break
					}
					count += 1
					item, err := paginator.GetNext()
					require.NoError(t, err)
					require.NotNil(t, item)
					mockItem, ok := item.(*MockItem)
					require.True(t, ok)
					assert.Equal(t, int(count-1), mockItem.Index)
					if count >= expectedCount%2 {
						require.NoError(t, paginator.DryUp())
					}
				}
				assert.Equal(t, expectedCount, count)
			})
		}
	}
}

func TestEmptyStream(t *testing.T) {
	mockPages, expectedCount, err := GenerateMockEmptyStream()
	require.NoError(t, err)
	require.Zero(t, expectedCount)
	require.NotNil(t, mockPages)
	paginator, err := pagination.NewStreamPaginator(context.Background(), time.Second, 10*time.Millisecond, func(context.Context) (pagination.IStream, error) {
		return mockPages, nil
	})
	require.NoError(t, err)
	assert.False(t, paginator.HasNext())
	assert.False(t, paginator.IsRunningDry())
	item, err := paginator.GetNext()
	errortest.AssertError(t, err, commonerrors.ErrNotFound)
	assert.Nil(t, item)
}

func TestDryOutStream(t *testing.T) {
	mockPages, expectedCount, err := GenerateMockEmptyStream()
	require.NoError(t, err)
	require.Zero(t, expectedCount)
	require.NotNil(t, mockPages)
	paginator, err := pagination.NewStreamPaginator(context.Background(), time.Millisecond, 10*time.Millisecond, func(context.Context) (pagination.IStream, error) {
		return mockPages, nil
	})
	require.NoError(t, err)
	require.NoError(t, paginator.DryUp())
	assert.False(t, paginator.HasNext())
	assert.True(t, paginator.IsRunningDry())
}
