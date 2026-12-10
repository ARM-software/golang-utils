// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package filesystem

import (
	"context"
	"slices"

	"github.com/sasha-s/go-deadlock"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
	"github.com/ARM-software/golang-utils/utils/reflection"
)

type memoryPathLock struct {
	fs   FS
	path string
	done chan struct{}
}

// The mutex protects registration only; it is released before waiting for or
// returning a path lock.
var memoryPathLocks struct {
	deadlock.Mutex
	active []*memoryPathLock
}

// AcquireMemoryLock acquires an in-process lock for a path in fs. Equal
// filesystems and identical cleaned paths share a lock. The path does not need
// to exist. Relative paths stay relative and symbolic links are not resolved.
//
// The call waits until the lock is available or ctx is cancelled. Once the
// lock is acquired, the caller must call the returned release function, even
// if ctx is later cancelled. Repeated calls to release are safe. Use
// [NewRemoteLockFile] if separate processes need to coordinate.
func AcquireMemoryLock(ctx context.Context, fs FS, path string) (release func(), err error) {
	if reflection.IsNilInterface(fs) {
		return nil, commonerrors.UndefinedVariable("filesystem")
	}
	path = FilePathClean(fs, path)
	for {
		if err := parallelisation.DetermineContextError(ctx); err != nil {
			return nil, err
		}
		memoryPathLocks.Lock()
		active, found := collection.FirstBy(memoryPathLocks.active, func(lock *memoryPathLock) bool {
			return lock.path == path && fs.Equal(lock.fs)
		})
		if !found {
			lock := &memoryPathLock{fs: fs, path: path, done: make(chan struct{})}
			memoryPathLocks.active = append(memoryPathLocks.active, lock)
			memoryPathLocks.Unlock()
			return lock.release, nil
		}
		memoryPathLocks.Unlock()

		select {
		case <-active.done:
		case <-ctx.Done():
			return nil, parallelisation.DetermineContextError(ctx)
		}
	}
}

func (lock *memoryPathLock) release() {
	memoryPathLocks.Lock()
	defer memoryPathLocks.Unlock()
	select {
	case <-lock.done:
		return
	default:
	}
	memoryPathLocks.active = slices.DeleteFunc(memoryPathLocks.active, func(active *memoryPathLock) bool {
		return active == lock
	})
	close(lock.done)
}
