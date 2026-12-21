// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package pagination

import (
	"context"
	"testing"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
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
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Stop())

	for _, want := range []string{"first", "second"} {
		if item, err := p.GetNext(); err != nil || item != want {
			t.Fatalf("expected %q, got %v, %v", want, item, err)
		}
	}
	if page, err := p.GetCurrentPage(); err != nil || page != last {
		t.Fatalf("expected the last page, got %v, %v", page, err)
	}
	if item, err := p.GetNext(); item != nil || !commonerrors.Any(err, commonerrors.ErrNotFound) {
		t.Fatalf("expected end of collection, got %v, %v", item, err)
	}
}

func TestCloseStopsIteration(t *testing.T) {
	p, err := newDynamicPagePaginator(t.Context(), &testPage{items: testItems{"unread"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	if p.HasNext() {
		t.Fatal("closed paginator still has items")
	}
	if _, err := p.GetNext(); !commonerrors.Any(err, commonerrors.ErrCancelled) {
		t.Fatalf("expected cancellation after close, got %v", err)
	}
}

type testStaticStream struct{ testPage }

func (*testStaticStream) HasFuture() bool { return true }

func TestStaticStreamCannotFetchFuturePages(t *testing.T) {
	stream, err := toDynamicStream(&testStaticStream{})
	if stream != nil || !commonerrors.Any(err, commonerrors.ErrInvalid) {
		t.Fatalf("expected an invalid stream error, got %v, %v", stream, err)
	}
}

func TestDryStreamSkipsFuturePagesAfterGracePeriod(t *testing.T) {
	p, err := newAbstractStreamPaginator(t.Context(), 0, 0, func(context.Context) (IStaticPage, error) {
		return &testStaticStream{}, nil
	}, nil, func(context.Context, IStaticPageStream) (IStaticPageStream, error) {
		t.Fatal("fetched a future page after the grace period expired")
		return nil, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Stop())
	if err := p.DryUp(); err != nil {
		t.Fatal(err)
	}
	if p.HasNext() {
		t.Fatal("expected iteration to stop after the grace period")
	}
}
