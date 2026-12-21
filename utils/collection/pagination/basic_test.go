// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package pagination_test

import (
	"context"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/ARM-software/golang-utils/utils/collection/pagination"
	"github.com/ARM-software/golang-utils/utils/collection/pagination/mocks"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
)

func TestCollectionSkipsEmptyPage(t *testing.T) {
	ctrl := gomock.NewController(t)
	first, last := mocks.NewMockIPage(ctrl), mocks.NewMockIPage(ctrl)
	empty, items := mocks.NewMockIIterator(ctrl), mocks.NewMockIIterator(ctrl)
	first.EXPECT().GetItemIterator().Return(empty, nil)
	empty.EXPECT().HasNext().Return(false)
	first.EXPECT().HasNext().Return(true).MinTimes(1)
	first.EXPECT().GetNext(gomock.Any()).Return(last, nil)
	last.EXPECT().GetItemIterator().Return(items, nil)
	items.EXPECT().HasNext().Return(true)
	items.EXPECT().GetNext().Return("only item", nil)
	items.EXPECT().HasNext().Return(false)
	last.EXPECT().HasNext().Return(false)

	p, err := pagination.NewCollectionPaginator(t.Context(), func(context.Context) (pagination.IPage, error) {
		return first, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Stop()()

	if item, err := p.GetNext(); err != nil || item != "only item" {
		t.Fatalf("expected the item on the second page, got %v, %v", item, err)
	}
	if page, err := p.GetCurrentPage(); err != nil || page != last {
		t.Fatalf("expected the second page, got %v, %v", page, err)
	}
	if item, err := p.GetNext(); item != nil || !commonerrors.Any(err, commonerrors.ErrNotFound) {
		t.Fatalf("expected end of collection, got %v, %v", item, err)
	}
}

func TestCloseStopsIteration(t *testing.T) {
	ctrl := gomock.NewController(t)
	page := mocks.NewMockIPage(ctrl)
	page.EXPECT().GetItemIterator().Return(mocks.NewMockIIterator(ctrl), nil)
	p, err := pagination.NewCollectionPaginator(t.Context(), func(context.Context) (pagination.IPage, error) {
		return page, nil
	})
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

func TestDryStreamSkipsFuturePagesAfterGracePeriod(t *testing.T) {
	ctrl := gomock.NewController(t)
	stream := mocks.NewMockIStream(ctrl)
	items := mocks.NewMockIIterator(ctrl)
	stream.EXPECT().GetItemIterator().Return(items, nil)
	items.EXPECT().HasNext().Return(false)
	stream.EXPECT().HasNext().Return(false)
	stream.EXPECT().HasFuture().Return(true)

	// A zero grace period lets us check that GetFuture is never called without sleeping.
	p, err := pagination.NewStreamPaginator(t.Context(), 0, 0, func(context.Context) (pagination.IStream, error) {
		return stream, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Stop()()
	if err := p.DryUp(); err != nil {
		t.Fatal(err)
	}
	if p.HasNext() {
		t.Fatal("expected iteration to stop after the grace period")
	}
}
