// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package subprocess

import (
	"runtime"
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/assert"
)

func TestMonitoringReadyOnReturn(t *testing.T) {
	previous := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(previous)

	synctest.Test(t, func(t *testing.T) {
		monitor := newSubprocessMonitoring(t.Context())
		stops := 0
		stop := func() error {
			stops++
			return nil
		}

		monitor.RunMonitoring(stop)
		assert.True(t, monitor.IsOn())
		monitor.RunMonitoring(stop)
		monitor.CancelSubprocess()
		synctest.Wait()

		assert.False(t, monitor.IsOn())
		assert.Equal(t, 1, stops)
	})
}
