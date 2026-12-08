/*
 * Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package subprocess

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/logs"
	"github.com/ARM-software/golang-utils/utils/proc"
)

func TestExecuteCancellationWithDescendant(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), batchFixtureTimeout)
	defer cancel()
	caller := batchHelperCommand(t, ctx, "caller", dir)
	// Isolate cancellation mistakes from the test runner.
	proc.SetGroupAttrToCmd(caller)
	caller.Stdout, caller.Stderr = os.Stdout, os.Stderr
	done := startBatchFixtureCommand(t, caller)
	complete := false
	t.Cleanup(func() {
		if !complete {
			_ = caller.Process.Kill()
			waitBatchFixtureCleanup(t, done)
			stopBatchFixture(t, dir)
		}
	})

	require.Equal(t, caller.Process.Pid, releaseBatchHelper(t, dir, "caller"))
	select {
	case err := <-done:
		require.NoError(t, err, "isolated cancellation scenario failed")
	case <-time.After(batchFixtureTimeout + batchPipeWaitDelay):
		t.Fatal("isolated caller did not finish before the deadline")
	}
	require.Equal(t, strconv.Itoa(caller.Process.Pid), waitBatchEvent(t, dir, "caller.complete"))
	complete = true
}

func runBatchCancellationScenario(t *testing.T, dir string) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	// An unrelated process must survive cancellation of the owned tree.
	sibling := batchHelperCommand(t, t.Context(), "sibling", dir)
	siblingDone := startBatchFixtureCommand(t, sibling)
	t.Cleanup(func() {
		_ = sibling.Process.Kill()
		waitBatchFixtureCleanup(t, siblingDone)
	})
	require.Equal(t, sibling.Process.Pid, releaseBatchHelper(t, dir, "sibling"))

	logger, err := logs.NewNoopLogger("batch-cancellation")
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, logger.Close()) })
	executable, err := os.Executable()
	require.NoError(t, err)

	// Exercise the public noninteractive constructor and Execute path.
	environment := []string{batchHelperGuard + "=1"}
	process, err := NewWithEnvironmentWithDir(ctx, logger, environment,
		"start", "success", "failure", dir, executable, batchHelperArgs("parent", dir)...)
	require.NoError(t, err)
	executeDone := make(chan error, 1)
	go func() {
		executeDone <- process.Execute()
		close(executeDone)
	}()
	complete := false
	t.Cleanup(func() {
		cancel()
		if !complete {
			// Never rely on the cancellation code under test to clean up a failed scenario.
			stopBatchFixture(t, dir)
		}
		waitBatchFixtureCleanup(t, executeDone)
	})

	// Inventory the entire ready tree before asking the library to cancel it.
	pids := make(map[string]int)
	for _, role := range []string{"parent", "child", "grandchild"} {
		pids[role] = releaseBatchHelper(t, dir, role)
		_ = waitBatchEvent(t, dir, role+".ready")
	}
	require.NotEqual(t, pids["parent"], pids["child"])
	require.NotEqual(t, pids["parent"], pids["grandchild"])
	require.NotEqual(t, pids["child"], pids["grandchild"])
	for role, pid := range pids {
		require.False(t, batchProcessStopped(t, ctx, pid), "%s must be alive before cancellation", role)
	}

	// Exercise public cancellation, not an OS-specific signal or a direct parent kill.
	process.Cancel()
	err = waitBatchFixtureCommand(t, executeDone)
	// The API preserves converted command errors; the precise exit signal depends on shutdown timing.
	require.Error(t, err, "cancelled command unexpectedly succeeded")

	// Assert the whole tree stopped before any emergency cleanup.
	deathCtx, cancelDeath := context.WithTimeout(t.Context(), batchTestTimeout)
	defer cancelDeath()
	for role, pid := range pids {
		t.Logf("checking %s [%d] stopped", role, pid)
		waitBatchDescendantStopped(t, deathCtx, pid)
	}

	// Only a fresh response proves the sibling survived the cancellation, rather than merely starting.
	token := strconv.FormatInt(time.Now().UnixNano(), 10)
	writeBatchEvent(t, dir, "ping", token)
	require.Equal(t, token, waitBatchEvent(t, dir, "pong"))
	writeBatchEvent(t, dir, "stop", "stop")
	require.NoError(t, waitBatchFixtureCommand(t, siblingDone))
	writeBatchEvent(t, dir, "caller.complete", strconv.Itoa(os.Getpid()))
	complete = true
}
