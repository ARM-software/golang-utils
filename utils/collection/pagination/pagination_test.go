// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package pagination_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/collection/pagination"
	"github.com/ARM-software/golang-utils/utils/collection/pagination/paginationtest"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
)

func TestPaginator(t *testing.T) {
	tests := []struct {
		paginator func(context.Context, pagination.IStaticPageStream) (pagination.IGenericPaginator, error)
		name      string
		useStream bool
	}{
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				return pagination.NewAbstractPaginator(ctx, collection, func(fCtx context.Context, current pagination.IStaticPage) (pagination.IStaticPage, error) {
					c, err := pagination.ToDynamicPage(current)
					if err != nil {
						return nil, err
					}
					return c.GetNext(fCtx)
				})
			},
			name: "Abstract paginator",
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				return pagination.NewStaticPagePaginator(ctx, func(context.Context) (pagination.IStaticPage, error) {
					return collection, nil
				}, func(fCtx context.Context, current pagination.IStaticPage) (pagination.IStaticPage, error) {
					c, err := pagination.ToDynamicPage(current)
					if err != nil {
						return nil, err
					}
					return c.GetNext(fCtx)
				})
			},
			name: "Static page paginator",
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				return pagination.NewCollectionPaginator(ctx, func(context.Context) (pagination.IPage, error) {
					return pagination.ToDynamicPage(collection)
				})
			},
			name: "paginator over a collection of dynamic pages",
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				return pagination.NewStaticPageStreamPaginator(ctx, time.Second, 10*time.Millisecond, func(context.Context) (pagination.IStaticPageStream, error) {
					return collection, nil
				}, func(fCtx context.Context, current pagination.IStaticPage) (pagination.IStaticPage, error) {
					c, err := pagination.ToDynamicPage(current)
					if err != nil {
						return nil, err
					}
					return c.GetNext(fCtx)
				}, func(fCtx context.Context, current pagination.IStaticPageStream) (pagination.IStaticPageStream, error) {
					s, err := pagination.ToDynamicStream(current)
					if err != nil {
						return nil, err
					}
					return s.GetFuture(fCtx)
				})
			},
			name: "stream paginator over a collection of static pages",
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				return pagination.NewStreamPaginator(ctx, time.Second, 10*time.Millisecond, func(context.Context) (pagination.IStream, error) {
					return pagination.ToDynamicStream(collection)
				})
			},
			name: "stream paginator over a collection of dynamic pages",
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				paginator, err := pagination.NewStaticPageStreamPaginator(ctx, time.Second, 10*time.Millisecond, func(context.Context) (pagination.IStaticPageStream, error) {
					return collection, nil
				}, func(fCtx context.Context, current pagination.IStaticPage) (pagination.IStaticPage, error) {
					c, err := pagination.ToDynamicPage(current)
					if err != nil {
						return nil, err
					}
					return c.GetNext(fCtx)
				}, func(fCtx context.Context, current pagination.IStaticPageStream) (pagination.IStaticPageStream, error) {
					s, err := pagination.ToDynamicStream(current)
					if err != nil {
						return nil, err
					}
					return s.GetFuture(fCtx)
				})
				if paginator != nil {
					// Indicate the stream will run out.
					err = paginator.DryUp()
				}
				return paginator, err
			},
			name:      "stream paginator over a running dry stream of static pages",
			useStream: true,
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				paginator, err := pagination.NewStreamPaginator(ctx, 50*time.Millisecond, 10*time.Millisecond, func(context.Context) (pagination.IStream, error) {
					return pagination.ToDynamicStream(collection)
				})
				if paginator != nil {
					// Indicate the stream will run out.
					err = paginator.DryUp()
				}
				return paginator, err
			},
			name:      "stream paginator over a running dry stream of dynamic pages",
			useStream: true,
		},
	}

	for te := range tests {
		test := tests[te]
		for i := 0; i < 50; i++ {
			var mockPages pagination.IStream
			var expectedCount int64
			var err error
			if test.useStream {
				mockPages, expectedCount, err = paginationtest.GenerateMockStream()
			} else {
				mockPages, expectedCount, err = paginationtest.GenerateMockCollection()
			}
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
					mockItem, ok := item.(*paginationtest.MockItem)
					require.True(t, ok)
					assert.Equal(t, int(count-1), mockItem.Index)
				}
				assert.Equal(t, expectedCount, count)
			})
		}
	}
}

// TestPaginator_InitialisationError tests whether errors are correctly handled if API returns some error
func TestPaginator_InitialisationError(t *testing.T) {
	tests := []struct {
		paginator                 func(context.Context, pagination.IStaticPageStream) (pagination.IGenericPaginator, error)
		name                      string
		expectInitialisationError bool
	}{
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				return pagination.NewAbstractPaginator(ctx, collection, func(fCtx context.Context, current pagination.IStaticPage) (pagination.IStaticPage, error) {
					return nil, commonerrors.ErrUnexpected
				})
			},
			name:                      "Abstract paginator",
			expectInitialisationError: false,
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				return pagination.NewStaticPagePaginator(ctx, func(context.Context) (pagination.IStaticPage, error) {
					return nil, commonerrors.ErrUnexpected
				}, func(fCtx context.Context, current pagination.IStaticPage) (pagination.IStaticPage, error) {
					return nil, commonerrors.ErrUnexpected
				})
			},
			name:                      "Static page paginator",
			expectInitialisationError: true,
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				return pagination.NewCollectionPaginator(ctx, func(context.Context) (pagination.IPage, error) {
					return nil, commonerrors.ErrUnexpected
				})
			},
			name:                      "paginator over a collection of dynamic pages",
			expectInitialisationError: true,
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				return pagination.NewStaticPageStreamPaginator(ctx, time.Second, 10*time.Millisecond, func(context.Context) (pagination.IStaticPageStream, error) {
					return nil, commonerrors.ErrUnexpected
				}, func(fCtx context.Context, current pagination.IStaticPage) (pagination.IStaticPage, error) {
					return nil, commonerrors.ErrUnexpected
				}, func(fCtx context.Context, current pagination.IStaticPageStream) (pagination.IStaticPageStream, error) {
					return nil, commonerrors.ErrUnexpected
				})
			},
			name:                      "stream paginator over a collection of static pages",
			expectInitialisationError: true,
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				return pagination.NewStreamPaginator(ctx, time.Second, 10*time.Millisecond, func(context.Context) (pagination.IStream, error) {
					return nil, commonerrors.ErrUnexpected
				})
			},
			name:                      "stream paginator over a collection of dynamic pages",
			expectInitialisationError: true,
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				paginator, err := pagination.NewStaticPageStreamPaginator(ctx, time.Second, 10*time.Millisecond, func(context.Context) (pagination.IStaticPageStream, error) {
					return nil, commonerrors.ErrUnexpected
				}, func(fCtx context.Context, current pagination.IStaticPage) (pagination.IStaticPage, error) {
					return nil, commonerrors.ErrUnexpected
				}, func(fCtx context.Context, current pagination.IStaticPageStream) (pagination.IStaticPageStream, error) {
					return nil, commonerrors.ErrUnexpected
				})
				if paginator != nil {
					// Indicate the stream will run out.
					err = paginator.DryUp()
				}
				return paginator, err
			},
			name:                      "stream paginator over a running dry stream of static pages",
			expectInitialisationError: true,
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				paginator, err := pagination.NewStreamPaginator(ctx, 50*time.Millisecond, 10*time.Millisecond, func(context.Context) (pagination.IStream, error) {
					return nil, commonerrors.ErrUnexpected
				})
				if paginator != nil {
					// Indicate the stream will run out.
					err = paginator.DryUp()
				}
				return paginator, err
			},
			name:                      "stream paginator over a running dry stream of dynamic pages",
			expectInitialisationError: true,
		},
	}

	for te := range tests {
		test := tests[te]
		for i := 0; i < 50; i++ {
			var mockPages pagination.IStream
			t.Run(fmt.Sprintf("%v-#%v", test.name, i), func(t *testing.T) {
				paginator, err := test.paginator(context.TODO(), mockPages)
				if test.expectInitialisationError {
					assert.Error(t, err)
					assert.Nil(t, paginator)
				} else {
					assert.NoError(t, err)
					assert.NotNil(t, paginator)
					assert.False(t, paginator.HasNext())
					require.NoError(t, paginator.Close())
				}

			})
		}
	}
}

func TestPaginator_stop(t *testing.T) {
	tests := []struct {
		paginator func(context.Context, pagination.IStaticPageStream) (pagination.IGenericPaginator, error)
		name      string
		useStream bool
	}{
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				return pagination.NewAbstractPaginator(ctx, collection, func(fCtx context.Context, current pagination.IStaticPage) (pagination.IStaticPage, error) {
					c, err := pagination.ToDynamicPage(current)
					if err != nil {
						return nil, err
					}
					return c.GetNext(fCtx)
				})
			},
			name: "Abstract paginator",
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				return pagination.NewStaticPagePaginator(ctx, func(context.Context) (pagination.IStaticPage, error) {
					return collection, nil
				}, func(fCtx context.Context, current pagination.IStaticPage) (pagination.IStaticPage, error) {
					c, err := pagination.ToDynamicPage(current)
					if err != nil {
						return nil, err
					}
					return c.GetNext(fCtx)
				})
			},
			name: "Static page paginator",
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				return pagination.NewCollectionPaginator(ctx, func(context.Context) (pagination.IPage, error) {
					return pagination.ToDynamicPage(collection)
				})
			},
			name: "paginator over a collection of dynamic pages",
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				return pagination.NewStaticPageStreamPaginator(ctx, time.Second, 10*time.Millisecond, func(context.Context) (pagination.IStaticPageStream, error) {
					return collection, nil
				}, func(fCtx context.Context, current pagination.IStaticPage) (pagination.IStaticPage, error) {
					c, err := pagination.ToDynamicPage(current)
					if err != nil {
						return nil, err
					}
					return c.GetNext(fCtx)
				}, func(fCtx context.Context, current pagination.IStaticPageStream) (pagination.IStaticPageStream, error) {
					s, err := pagination.ToDynamicStream(current)
					if err != nil {
						return nil, err
					}
					return s.GetFuture(fCtx)
				})
			},
			name: "stream paginator over a collection of static pages",
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				return pagination.NewStreamPaginator(ctx, time.Second, 10*time.Millisecond, func(context.Context) (pagination.IStream, error) {
					return pagination.ToDynamicStream(collection)
				})
			},
			name: "stream paginator over a collection of dynamic pages",
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				paginator, err := pagination.NewStaticPageStreamPaginator(ctx, time.Second, 10*time.Millisecond, func(context.Context) (pagination.IStaticPageStream, error) {
					return collection, nil
				}, func(fCtx context.Context, current pagination.IStaticPage) (pagination.IStaticPage, error) {
					c, err := pagination.ToDynamicPage(current)
					if err != nil {
						return nil, err
					}
					return c.GetNext(fCtx)
				}, func(fCtx context.Context, current pagination.IStaticPageStream) (pagination.IStaticPageStream, error) {
					s, err := pagination.ToDynamicStream(current)
					if err != nil {
						return nil, err
					}
					return s.GetFuture(fCtx)
				})
				if paginator != nil {
					// Indicate the stream will run out.
					err = paginator.DryUp()
				}
				return paginator, err
			},
			name:      "stream paginator over a running dry stream of static pages",
			useStream: true,
		},
		{
			paginator: func(ctx context.Context, collection pagination.IStaticPageStream) (pagination.IGenericPaginator, error) {
				paginator, err := pagination.NewStreamPaginator(ctx, 50*time.Millisecond, 10*time.Millisecond, func(context.Context) (pagination.IStream, error) {
					return pagination.ToDynamicStream(collection)
				})
				if paginator != nil {
					// Indicate the stream will run out.
					err = paginator.DryUp()
				}
				return paginator, err
			},
			name:      "stream paginator over a running dry stream of dynamic pages",
			useStream: true,
		},
	}

	for te := range tests {
		test := tests[te]
		var mockPages pagination.IStream
		var expectedCount int64
		var err error
		// Ensuring there are some items
		for {
			if test.useStream {
				mockPages, expectedCount, err = paginationtest.GenerateMockStream()
			} else {
				mockPages, expectedCount, err = paginationtest.GenerateMockCollection()
			}
			if expectedCount > 0 {
				break
			}
		}
		require.NoError(t, err)
		t.Run(fmt.Sprintf("%v", test.name), func(t *testing.T) {
			require.NoError(t, err)
			require.NotEmpty(t, expectedCount)
			paginator, err := test.paginator(context.TODO(), mockPages)
			require.NoError(t, err)
			paginator.Stop()()

			assert.False(t, paginator.HasNext())
			item, err := paginator.GetNext()
			assert.Error(t, err)
			assert.Empty(t, item)
			assert.True(t, commonerrors.Any(err, commonerrors.ErrTimeout, commonerrors.ErrCancelled))

			require.NoError(t, paginator.Close())
		})
	}
}
