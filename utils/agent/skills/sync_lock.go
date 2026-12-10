// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package skills

import (
	"context"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/filesystem"
)

// The leading dot in the ID keeps the resulting lock directory from matching
// the skill name pattern if the parent is itself a skills directory.
const syncLockID = ".agent-skills-sync"

func lockSyncDestination(ctx context.Context, fs filesystem.FS, parent string) (func() error, error) {
	if fs.GetType() == filesystem.InMemoryFS {
		release, err := filesystem.AcquireMemoryLock(ctx, fs, parent)
		if err != nil {
			return nil, err
		}
		return func() error {
			release()
			return nil
		}, nil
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
