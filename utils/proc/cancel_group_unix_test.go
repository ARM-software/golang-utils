/*
 * Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

//go:build darwin || linux

/*
 * Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package proc

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	cancelGroupHelperGuard   = "GO_PROC_CANCEL_GROUP_HELPER"
	cancelGroupHelperTest    = "TestCancelGroupHelperProcess"
	cancelGroupTestTimeout   = 5 * time.Second
	cancelGroupHelperTimeout = 20 * time.Second
	cancelGroupPollInterval  = 10 * time.Millisecond
)

func TestCancelExecCommandAfterLeaderExit(t *testing.T) {
	dir := t.TempDir()
	var child IProcess
	stopped := false
	t.Cleanup(func() {
		if !stopped {
			// Cooperative emergency cleanup cannot signal a recycled PID or group.
			assert.NoError(t, os.WriteFile(filepath.Join(dir, "cleanup"), nil, 0o600))
			if child != nil {
				assert.True(t, waitCancelGroupChild(child), "child survived emergency cleanup")
			}
		}
	})
	cmd := cancelGroupHelperCommand(t, t.Context(), "parent", dir)
	SetGroupAttrToCmd(cmd)
	_, err := DefineCmdCancel(cmd)
	require.NoError(t, err)
	done := startCancelGroupCommand(t, cmd)
	childPID := waitCancelGroupPID(t, dir)
	child, err = FindProcess(context.Background(), childPID)
	require.NoError(t, err)
	pgid, err := syscall.Getpgid(childPID)
	require.NoError(t, err)
	require.Equal(t, cmd.Process.Pid, pgid)
	require.NoError(t, waitCancelGroupCommand(t, done))
	require.ErrorIs(t, syscall.Kill(cmd.Process.Pid, 0), syscall.ESRCH)
	require.True(t, child.IsRunning(), "child must survive its leader")

	require.NoError(t, CancelExecCommand(cmd))
	require.True(t, waitCancelGroupChild(child), "owned child survived cancellation")
	stopped = true
}

func waitCancelGroupChild(child IProcess) bool {
	// Poll synchronously: an Eventually predicate may outlive its timeout and race with cleanup.
	timeout := time.NewTimer(cancelGroupTestTimeout)
	defer timeout.Stop()
	ticker := time.NewTicker(cancelGroupPollInterval)
	defer ticker.Stop()
	for child.IsRunning() && !child.IsAZombie() {
		select {
		case <-ticker.C:
		case <-timeout.C:
			return false
		}
	}
	return true
}

func cancelGroupHelperCommand(t *testing.T, ctx context.Context, role, dir string) *exec.Cmd {
	t.Helper()
	executable, err := os.Executable()
	require.NoError(t, err)
	// #nosec G702 -- Re-executes this test binary with fixture-controlled arguments, without a shell.
	cmd := exec.CommandContext(ctx, executable, "-test.run=^"+cancelGroupHelperTest+"$", "--", role, dir)
	cmd.Env = append(os.Environ(), cancelGroupHelperGuard+"=1")
	return cmd
}

func startCancelGroupCommand(t *testing.T, cmd *exec.Cmd) <-chan error {
	t.Helper()
	require.NoError(t, cmd.Start())
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
		close(done)
	}()
	t.Cleanup(func() {
		select {
		case <-done:
			return
		default:
			_ = cmd.Process.Kill()
		}
		select {
		case <-done:
		case <-time.After(cancelGroupTestTimeout):
			t.Error("command did not finish during cleanup")
		}
	})
	return done
}

func waitCancelGroupCommand(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(cancelGroupTestTimeout):
		t.Fatal("command did not finish before the deadline")
		return nil
	}
}

func waitCancelGroupPID(t *testing.T, dir string) (pid int) {
	t.Helper()
	require.Eventually(t, func() bool {
		data, err := os.ReadFile(filepath.Join(dir, "child.ready"))
		if err != nil || !strings.HasSuffix(string(data), "\n") {
			return false
		}
		pid, err = strconv.Atoi(strings.TrimSpace(string(data)))
		return err == nil && pid > 0
	}, cancelGroupTestTimeout, cancelGroupPollInterval, "child did not become ready")
	return
}

func TestCancelGroupHelperProcess(t *testing.T) {
	if os.Getenv(cancelGroupHelperGuard) != "1" {
		return
	}
	watchdog := time.AfterFunc(cancelGroupHelperTimeout, func() { os.Exit(99) })
	defer watchdog.Stop()
	separator := slices.Index(os.Args, "--")
	require.NotEqual(t, -1, separator)
	args := os.Args[separator+1:]
	require.Len(t, args, 2)
	role, dir := args[0], args[1]
	if role == "child" {
		// The public subprocess test covers live-parent cancellation; this fixture covers an exited leader.
		signal.Ignore(syscall.SIGINT, syscall.SIGTERM)
		// #nosec G703 -- The parent test supplies its private temporary fixture directory.
		require.NoError(t, os.WriteFile(filepath.Join(dir, "child.ready"), fmt.Appendf(nil, "%d\n", os.Getpid()), 0o600))
		ticker := time.NewTicker(cancelGroupPollInterval)
		defer ticker.Stop()
		for range ticker.C {
			// #nosec G703 -- The parent test supplies its private temporary fixture directory.
			if _, err := os.Stat(filepath.Join(dir, "cleanup")); err == nil {
				return
			}
		}
	}

	require.Equal(t, "parent", role)
	child := cancelGroupHelperCommand(t, context.Background(), "child", dir)
	child.Stdout, child.Stderr = os.Stdout, os.Stderr
	require.NoError(t, child.Start())
	// Deliberately leave the child alive when the leader exits.
	_ = waitCancelGroupPID(t, dir)
}
