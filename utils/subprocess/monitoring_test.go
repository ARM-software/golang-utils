// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package subprocess

import (
	"context"
	"runtime"
	"sync/atomic"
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

func TestMonitoringParentCancellation(t *testing.T) {
	for _, tc := range []struct {
		name        string
		cancelEarly bool
	}{
		{"before start", true},
		{"while running", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				parent, cancel := context.WithCancel(t.Context())
				defer cancel()
				if tc.cancelEarly {
					cancel()
				}
				monitor := newSubprocessMonitoring(parent)
				var stops atomic.Int32
				monitor.RunMonitoring(func() error {
					stops.Add(1)
					return nil
				})
				if !tc.cancelEarly {
					synctest.Wait()
					assert.True(t, monitor.IsOn())
					assert.NoError(t, monitor.ProcessContext().Err())
					assert.Zero(t, stops.Load())
					cancel()
				}
				synctest.Wait()
				assert.ErrorIs(t, monitor.ProcessContext().Err(), context.Canceled)
				assert.False(t, monitor.IsOn())
				assert.Equal(t, int32(1), stops.Load())
			})
		})
	}
}

func TestMonitoringConcurrentCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		parent, cancel := context.WithCancel(t.Context())
		defer cancel()
		monitor := newSubprocessMonitoring(parent)
		var stops atomic.Int32
		monitor.RunMonitoring(func() error {
			stops.Add(1)
			// Stop can itself request cancellation.
			monitor.CancelSubprocess()
			return nil
		})
		for range 8 {
			go monitor.CancelSubprocess()
		}
		cancel()
		synctest.Wait()
		assert.False(t, monitor.IsOn())
		assert.Equal(t, int32(1), stops.Load())
	})
}

func TestMonitoringRestartWaitsForStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		monitor := newSubprocessMonitoring(t.Context())
		release := make(chan struct{})
		monitor.RunMonitoring(func() error {
			<-release
			return nil
		})
		first := monitor.ProcessContext()
		monitor.CancelSubprocess()
		synctest.Wait()

		restarted := make(chan struct{})
		var stops atomic.Int32
		go func() {
			monitor.RunMonitoring(func() error {
				stops.Add(1)
				return nil
			})
			close(restarted)
		}()
		synctest.Wait()
		select {
		case <-restarted:
			t.Error("monitor restarted before the previous stop completed")
		default:
		}
		close(release)
		<-restarted
		assert.ErrorIs(t, first.Err(), context.Canceled)
		assert.NoError(t, monitor.ProcessContext().Err())
		assert.True(t, monitor.IsOn())
		assert.Zero(t, stops.Load())

		monitor.CancelSubprocess()
		synctest.Wait()
		assert.Equal(t, int32(1), stops.Load())
		assert.False(t, monitor.IsOn())
	})
}
