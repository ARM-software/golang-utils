// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package skills

import (
	"context"
	"slices"

	"github.com/sasha-s/go-deadlock"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/filesystem"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
)

// The leading dot in the ID keeps the resulting lock directory from matching
// the skill name pattern if the parent is itself a skills directory.
const syncLockID = ".agent-skills-sync"

func lockSyncDestination(ctx context.Context, fs filesystem.FS, parent string) (func() error, error) {
	if fs.GetType() == filesystem.InMemoryFS {
		return lockMemorySyncDestination(ctx, fs, parent)
	}
	if err := fs.MkDirAll(parent, 0o755); err != nil {
		return nil, err
	}
	lock := fs.NewRemoteLockFile(syncLockID, parent)
	if err := lock.Lock(ctx); err != nil {
		return nil, commonerrors.DescribeCircumstancef(err, "could not lock skills directory parent %q", parent)
	}
	return func() error {
		return lock.Unlock(context.WithoutCancel(ctx))
	}, nil
}

type memorySyncLock struct {
	fs     filesystem.FS
	parent string
	done   chan struct{}
}

// The mutex protects registration only. It is never held during a sync or
// while waiting for another sync to release its lock.
var memorySyncLocks struct {
	deadlock.Mutex
	active []*memorySyncLock
}

func lockMemorySyncDestination(ctx context.Context, fs filesystem.FS, parent string) (func() error, error) {
	for {
		if err := parallelisation.DetermineContextError(ctx); err != nil {
			return nil, err
		}
		memorySyncLocks.Lock()
		active, found := collection.FirstBy(memorySyncLocks.active, func(lock *memorySyncLock) bool {
			return lock.parent == parent && fs.Equal(lock.fs)
		})
		if !found {
			lock := &memorySyncLock{fs: fs, parent: parent, done: make(chan struct{})}
			memorySyncLocks.active = append(memorySyncLocks.active, lock)
			memorySyncLocks.Unlock()
			return lock.release, nil
		}
		memorySyncLocks.Unlock()

		select {
		case <-active.done:
		case <-ctx.Done():
			return nil, parallelisation.DetermineContextError(ctx)
		}
	}
}

func (lock *memorySyncLock) release() error {
	memorySyncLocks.Lock()
	defer memorySyncLocks.Unlock()
	memorySyncLocks.active = slices.DeleteFunc(memorySyncLocks.active, func(active *memorySyncLock) bool {
		return active == lock
	})
	close(lock.done)
	return nil
}
