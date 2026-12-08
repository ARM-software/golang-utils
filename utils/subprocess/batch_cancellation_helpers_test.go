/*
 * Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package subprocess

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/shirou/gopsutil/v4/process"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	batchHelperGuard    = "GO_SUBPROCESS_BATCH_HELPER"
	batchHelperTest     = "TestBatchCancellationHelperProcess"
	batchTestTimeout    = 10 * time.Second
	batchFixtureTimeout = 45 * time.Second
	batchPollInterval   = 10 * time.Millisecond
	batchPipeWaitDelay  = time.Second
)

func batchHelperArgs(role, dir string) []string {
	return []string{"-test.run=^" + batchHelperTest + "$", "--", role, dir}
}

func batchHelperCommand(t *testing.T, ctx context.Context, role, dir string) *exec.Cmd {
	t.Helper()
	executable, err := os.Executable()
	require.NoError(t, err)
	// #nosec G702 -- Re-executes this test binary with fixture-controlled arguments, without a shell.
	cmd := exec.CommandContext(ctx, executable, batchHelperArgs(role, dir)...)
	cmd.Env = append(os.Environ(), batchHelperGuard+"=1")
	return cmd
}

func startBatchFixtureCommand(t *testing.T, cmd *exec.Cmd) <-chan error {
	t.Helper()
	// This bounds the harness's pipes, not the production Execute path tested inside it.
	cmd.WaitDelay = batchPipeWaitDelay
	require.NoError(t, cmd.Start())
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
		close(done)
	}()
	return done
}

func waitBatchFixtureCommand(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(batchTestTimeout):
		t.Fatal("batch command did not finish before the deadline")
		return nil
	}
}

func waitBatchFixtureCleanup(t *testing.T, done <-chan error) {
	t.Helper()
	select {
	case err := <-done:
		_ = err // Cleanup accepts either normal completion or the fixture being killed.
	case <-time.After(batchTestTimeout):
		t.Error("batch command did not finish during cleanup")
	}
}

func writeBatchEvent(t *testing.T, dir, name, value string) {
	t.Helper()
	// #nosec G703 -- All paths belong to the parent test's private temporary fixture.
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(value+"\n"), 0o600))
}

func waitBatchEvent(t *testing.T, dir, name string) (value string) {
	t.Helper()
	require.Eventually(t, func() bool {
		// #nosec G703 -- All paths belong to the parent test's private temporary fixture.
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !strings.HasSuffix(string(data), "\n") {
			return false
		}
		value = strings.TrimSuffix(string(data), "\n")
		return true
	}, batchTestTimeout, batchPollInterval, "helper did not report %s", name)
	return
}

func releaseBatchHelper(t *testing.T, dir, role string) int {
	t.Helper()
	value := waitBatchEvent(t, dir, role+".pid")
	pid, err := strconv.Atoi(value)
	require.NoError(t, err)
	require.Positive(t, pid)
	writeBatchEvent(t, dir, role+".continue", "continue")
	return pid
}

func registerBatchHelper(t *testing.T, dir, role string) bool {
	t.Helper()
	// Spawners publish descendants immediately after Start so cleanup can always find them.
	if role != "child" && role != "grandchild" {
		writeBatchEvent(t, dir, role+".pid", strconv.Itoa(os.Getpid()))
	}
	require.Eventually(t, func() bool {
		// #nosec G703 -- The parent test supplies its private temporary fixture directory.
		_, err := os.Stat(filepath.Join(dir, role+".continue"))
		return err == nil || batchCleanupRequested(dir)
	}, batchTestTimeout, batchPollInterval)
	return !batchCleanupRequested(dir)
}

func stopBatchFixture(t *testing.T, dir string) {
	t.Helper()
	// Cooperative emergency cleanup never signals a PID that may have been recycled.
	writeBatchEvent(t, dir, "cleanup", "cleanup")
	ctx, cancel := context.WithTimeout(context.Background(), batchTestTimeout)
	defer cancel()
	// Quiesce the spawning parent before checking its child; no late descendant can be missed.
	for _, role := range []string{"parent", "child", "grandchild", "sibling"} {
		// #nosec G703 -- The parent test supplies its private temporary fixture directory.
		data, err := os.ReadFile(filepath.Join(dir, role+".pid"))
		if os.IsNotExist(err) {
			continue
		}
		if !assert.NoError(t, err) {
			continue
		}
		pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
		if !assert.NoError(t, err) || !assert.Positive(t, pid) {
			continue
		}
		waitBatchDescendantStopped(t, ctx, pid)
	}
}

func batchProcessStopped(t *testing.T, ctx context.Context, pid int) bool {
	t.Helper()
	// #nosec G115 -- The OS supplied this fixture PID; native process IDs fit the process API's int32.
	pid32 := int32(pid)
	exists, err := process.PidExistsWithContext(ctx, pid32)
	require.NoError(t, err, "could not observe descendant liveness")
	if !exists {
		return true
	}
	if runtime.GOOS == "windows" {
		// PidExists checks the native process handle's signalled state on Windows.
		return false
	}
	child, err := process.NewProcessWithContext(ctx, pid32)
	var status []string
	if err == nil {
		status, err = child.StatusWithContext(ctx)
	}
	if err != nil {
		// The process can disappear between queries; Darwin's ps may then return exit status 1.
		exists, checkErr := process.PidExistsWithContext(ctx, pid32)
		require.NoError(t, checkErr, "could not recheck descendant liveness")
		if !exists {
			return true
		}
	}
	require.NoError(t, err, "could not observe descendant state")
	// Orphans can remain zombies until the OS's reaper collects them; they are no longer executing.
	return slices.Contains(status, process.Zombie)
}

func waitBatchDescendantStopped(t *testing.T, ctx context.Context, pid int) {
	t.Helper()
	ticker := time.NewTicker(batchPollInterval)
	defer ticker.Stop()
	for {
		if batchProcessStopped(t, ctx, pid) {
			return
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
			t.Fatal("descendant survived cancellation")
		}
	}
}

func batchCleanupRequested(dir string) bool {
	// #nosec G703 -- The parent test supplies its private temporary fixture directory.
	_, err := os.Stat(filepath.Join(dir, "cleanup"))
	return err == nil
}

func waitBatchStop(dir string) {
	ticker := time.NewTicker(batchPollInterval)
	defer ticker.Stop()
	for range ticker.C {
		if batchCleanupRequested(dir) {
			return
		}
	}
}

func TestBatchCancellationHelperProcess(t *testing.T) {
	if os.Getenv(batchHelperGuard) != "1" {
		return
	}
	watchdog := time.AfterFunc(batchFixtureTimeout, func() { os.Exit(99) })
	defer watchdog.Stop()
	separator := slices.Index(os.Args, "--")
	require.NotEqual(t, -1, separator)
	args := os.Args[separator+1:]
	require.Len(t, args, 2)
	role, dir := args[0], args[1]
	if !registerBatchHelper(t, dir, role) {
		return
	}

	switch role {
	case "caller":
		runBatchCancellationScenario(t, dir)
	case "parent", "child":
		next := "child"
		if role == "child" {
			next = "grandchild"
		}
		child := batchHelperCommand(t, context.Background(), next, dir)
		child.Stdout, child.Stderr = os.Stdout, os.Stderr
		require.NoError(t, child.Start())
		writeBatchEvent(t, dir, next+".pid", strconv.Itoa(child.Process.Pid))
		go func() { _ = child.Wait() }()
		writeBatchEvent(t, dir, role+".ready", "ready")
		waitBatchStop(dir)
	case "grandchild":
		// Retain inherited pipes without writing again: broken pipes must not stop the fixture for us.
		_, err := fmt.Fprintln(os.Stdout, "batch child stdout")
		require.NoError(t, err)
		_, err = fmt.Fprintln(os.Stderr, "batch child stderr")
		require.NoError(t, err)
		writeBatchEvent(t, dir, role+".ready", "ready")
		waitBatchStop(dir)
	case "sibling":
		ticker := time.NewTicker(batchPollInterval)
		defer ticker.Stop()
		for range ticker.C {
			// #nosec G703 -- The parent test supplies its private temporary fixture directory.
			data, err := os.ReadFile(filepath.Join(dir, "ping"))
			if err == nil && strings.HasSuffix(string(data), "\n") {
				writeBatchEvent(t, dir, "pong", strings.TrimSuffix(string(data), "\n"))
			}
			// #nosec G703 -- The parent test supplies its private temporary fixture directory.
			if _, err = os.Stat(filepath.Join(dir, "stop")); err == nil {
				return
			}
			if batchCleanupRequested(dir) {
				return
			}
		}
	default:
		t.Fatalf("unknown batch helper role %q", role)
	}
}
