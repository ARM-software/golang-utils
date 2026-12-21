// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package pagination

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
)

type testItems []string

func (items *testItems) HasNext() bool { return len(*items) > 0 }

func (items *testItems) GetNext() (any, error) {
	if !items.HasNext() {
		return nil, commonerrors.ErrNotFound
	}
	item := (*items)[0]
	*items = (*items)[1:]
	return item, nil
}

type testPage struct {
	items testItems
	next  *testPage
}

func (p *testPage) HasNext() bool                { return p.next != nil }
func (p *testPage) GetItemCount() (int64, error) { return int64(len(p.items)), nil }
func (p *testPage) GetItemIterator() (IIterator, error) {
	items := p.items
	return &items, nil
}

func (p *testPage) GetNext(context.Context) (IPage, error) {
	if p.next == nil {
		return nil, commonerrors.ErrNotFound
	}
	return p.next, nil
}

func TestCollectionSkipsEmptyPage(t *testing.T) {
	last := &testPage{items: testItems{"second"}}
	first := &testPage{items: testItems{"first"}, next: &testPage{next: last}}
	p, err := newDynamicPagePaginator(t.Context(), first)
	require.NoError(t, err)
	t.Cleanup(p.Stop())

	for _, want := range []string{"first", "second"} {
		item, err := p.GetNext()
		require.NoError(t, err)
		assert.Equal(t, want, item)
	}
	page, err := p.GetCurrentPage()
	require.NoError(t, err)
	assert.Same(t, last, page)

	item, err := p.GetNext()
	errortest.AssertError(t, err, commonerrors.ErrNotFound)
	assert.Nil(t, item)
}

func TestCloseStopsIteration(t *testing.T) {
	p, err := newDynamicPagePaginator(t.Context(), &testPage{items: testItems{"unread"}})
	require.NoError(t, err)
	require.NoError(t, p.Close())
	assert.False(t, p.HasNext())
	_, err = p.GetNext()
	errortest.AssertError(t, err, commonerrors.ErrCancelled)
}

type testStaticStream struct{ testPage }

func (*testStaticStream) HasFuture() bool { return true }

func TestStaticStreamCannotFetchFuturePages(t *testing.T) {
	stream, err := toDynamicStream(&testStaticStream{})
	errortest.AssertError(t, err, commonerrors.ErrInvalid)
	assert.Nil(t, stream)
}

func TestDryStreamSkipsFuturePagesAfterGracePeriod(t *testing.T) {
	p, err := newAbstractStreamPaginator(t.Context(), 0, 0, func(context.Context) (IStaticPage, error) {
		return &testStaticStream{}, nil
	}, nil, func(context.Context, IStaticPageStream) (IStaticPageStream, error) {
		assert.Fail(t, "fetched a future page after the grace period expired")
		return nil, nil
	})
	require.NoError(t, err)
	t.Cleanup(p.Stop())
	require.NoError(t, p.DryUp())
	assert.False(t, p.HasNext())
}
