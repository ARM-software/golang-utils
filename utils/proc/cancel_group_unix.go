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
	"errors"
	"os/exec"
	"syscall"
	"time"
)

// cancelOwnedProcessGroup only targets groups created for this command, never an inherited or explicitly joined group.
func cancelOwnedProcessGroup(cmd *exec.Cmd) (handled bool, err error) {
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.Setpgid || cmd.SysProcAttr.Pgid != 0 {
		return false, nil
	}

	// Setpgid with Pgid zero establishes this ID at launch. Looking it up now would fail after the leader exits.
	pgid := cmd.Process.Pid
	interruptErr := signalOwnedProcessGroup(pgid, syscall.SIGINT)
	terminateErr := signalOwnedProcessGroup(pgid, syscall.SIGTERM)
	time.Sleep(SubprocessTerminationGracePeriod)

	// Always escalate synchronously, even if the leader has exited or graceful signalling failed.
	killErr := signalOwnedProcessGroup(pgid, syscall.SIGKILL)
	return true, errors.Join(interruptErr, terminateErr, killErr)
}

func signalOwnedProcessGroup(pgid int, signal syscall.Signal) error {
	err := syscall.Kill(-pgid, signal)
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}
