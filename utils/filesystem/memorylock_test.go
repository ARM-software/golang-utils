// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package filesystem

import (
	"context"
	"testing"
	"time"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
)

func TestAcquireMemoryLock(t *testing.T) {
	backend := afero.NewMemMapFs()
	fs := NewVirtualFileSystem(backend, InMemoryFS, IdentityPathConverterFunc)
	sameFS := NewVirtualFileSystem(backend, InMemoryFS, IdentityPathConverterFunc)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	release, err := AcquireMemoryLock(ctx, fs, "project")
	require.NoError(t, err)
	t.Cleanup(release)

	unrelated, err := AcquireMemoryLock(ctx, fs, "other")
	require.NoError(t, err)
	unrelated()
	unrelatedFS, err := AcquireMemoryLock(ctx, NewInMemoryFileSystem(), "project")
	require.NoError(t, err)
	unrelatedFS()

	alias := "." + string(fs.PathSeparator()) + "project"
	waiting, cancelWaiting := context.WithTimeout(ctx, 25*time.Millisecond)
	defer cancelWaiting()
	_, err = AcquireMemoryLock(waiting, sameFS, alias)
	errortest.RequireError(t, err, commonerrors.ErrTimeout)

	release()
	reacquired, err := AcquireMemoryLock(ctx, sameFS, alias)
	require.NoError(t, err)
	t.Cleanup(reacquired)
	release()

	stillWaiting, cancelStillWaiting := context.WithTimeout(ctx, 25*time.Millisecond)
	defer cancelStillWaiting()
	_, err = AcquireMemoryLock(stillWaiting, fs, "project")
	errortest.RequireError(t, err, commonerrors.ErrTimeout)
}
