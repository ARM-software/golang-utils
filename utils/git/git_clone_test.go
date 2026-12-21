// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package git

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	"github.com/ARM-software/golang-utils/utils/filesystem"
	"github.com/ARM-software/golang-utils/utils/units/multiplication"
	"github.com/ARM-software/golang-utils/utils/units/size"
)

func TestCloneGitBomb(t *testing.T) {
	tests := []struct {
		name                  string
		url                   string
		err                   error
		limits                ILimits
		maxEntriesChannelSize int
	}{
		// /*
		// See: https://kate.io/blog/git-bomb/
		// {
		//	name:                  "git bomb small channel saturated",
		//	url:                   "https://github.com/Katee/git-bomb.git",
		//	err:                   commonerrors.New(commonerrors.ErrTooLarge, "entry channel saturated with tree entries"),
		//	limits:                NewLimits(10*units.GB, 10*units.GB, 1e10, 10, 1e10, 10*units.GB),
		//	maxEntriesChannelSize: 1000,
		// },
		// {
		//	name:                  "git bomb large channel",
		//	url:                   "https://github.com/Katee/git-bomb.git",
		//	err:                   commonerrors.New(commonerrors.ErrTooLarge, "maximum file count exceeded"),
		//	limits:                NewLimits(100*units.KB, 1*units.MB, 1e2, 100, 1e6, 10*units.GB), // max file size: 100KB, max repo size: 1MB, max file count: 1 hundred, max tree depth 10, max entries 1 million, max true size: 10gb
		//	maxEntriesChannelSize: 25000,
		// },
		// {
		//	name:                  "git bomb seg fault",
		//	url:                   "https://github.com/Katee/git-bomb-segfault.git",
		//	err:                   commonerrors.New(commonerrors.ErrTooLarge, "maximum tree depth exceeded"),
		//	limits:                NewLimits(100*units.KB, 1*units.MB, 1e4, 4, 1e6, 10*units.GB), // max file size: 100KB, max repo size: 1MB, max file count: 100 thousand, max tree depth 10, max entries 1 million, max true size: 10gb
		//	maxEntriesChannelSize: 25000,
		// },
		{
			name:                  "large file count",
			url:                   "https://github.com/way2autotesting/DVLA_AutoTest.git",
			err:                   commonerrors.New(commonerrors.ErrTooLarge, "maximum file count exceeded"),
			limits:                NewLimits(size.GB, size.GB, 10, 4, multiplication.Giga, 10*size.GB),
			maxEntriesChannelSize: 25000,
		},
		{
			name:                  "max true size",
			url:                   "https://github.com/way2autotesting/DVLA_AutoTest.git",
			err:                   commonerrors.New(commonerrors.ErrTooLarge, "maximum true size exceeded"),
			limits:                NewLimits(size.GB, size.GB, 10, 4, multiplication.Giga, 100*size.B),
			maxEntriesChannelSize: 25000,
		},

		{
			name:                  "known repo that can meet limits",
			url:                   "https://github.com/bulislaw/TrustZone-DevSummit22-Demo",
			err:                   nil,
			limits:                DefaultLimits(),
			maxEntriesChannelSize: 25000,
		},
	}
	fs := filesystem.NewFs(filesystem.StandardFS)
	destPath, err := fs.TempDirInTempDir("git-bomb")
	require.NoError(t, err)
	defer func() { _ = fs.Rm(destPath) }()
	for i := range tests {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {
			MaxEntriesChannelSize = test.maxEntriesChannelSize
			// Cleanup
			err = fs.Rm(destPath)
			require.NoError(t, err)
			empty, err := fs.IsEmpty(destPath)
			require.NoError(t, err)
			require.True(t, empty)
			// Run test
			cloneOptions := GitActionConfig{
				URL: test.url,
			}
			err = CloneWithLimits(context.Background(), destPath, test.limits, &cloneOptions)
			if test.err != nil {
				require.Error(t, err)
				require.ErrorContains(t, err, test.err.Error())
			} else {
				require.NoError(t, err)
			}
		})
	}

}

func TestCloneNormalRepo(t *testing.T) {
	tests := []struct {
		name   string
		url    string
		limits ILimits
	}{
		{
			name:   "with limits",
			url:    "https://github.com/Arm-Examples/Blinky_MIMXRT1064-EVK_RTX",
			limits: NewLimits(100*size.MB, 1*size.GB, multiplication.Mega, 20, multiplication.Mega, 10*size.GB),
		},
		{
			name:   "no limits",
			url:    "https://github.com/Arm-Examples/Blinky_MIMXRT1064-EVK_RTX",
			limits: NoLimits(),
		},
	}
	fs := filesystem.NewFs(filesystem.StandardFS)
	destPath, err := fs.TempDirInTempDir("git-test")
	require.NoError(t, err)
	defer func() { _ = fs.Rm(destPath) }()

	empty, err := fs.IsEmpty(destPath)
	require.NoError(t, err)
	require.True(t, empty)

	for i := range tests {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {
			// Cleanup
			err := fs.Rm(destPath)
			require.NoError(t, err)
			empty, err := fs.IsEmpty(destPath)
			require.NoError(t, err)
			require.True(t, empty)
			// Run test
			cloneOptions := GitActionConfig{
				URL:       test.url,
				Reference: "main",
			}
			err = CloneWithLimits(context.Background(), destPath, test.limits, &cloneOptions)
			require.NoError(t, err)
			isEmpty, err := filesystem.IsEmpty(destPath)
			require.NoError(t, err)
			require.False(t, isEmpty)
		})
	}
}

func TestValidationNormalReposErrors(t *testing.T) {
	tests := []struct {
		name   string
		url    string
		err    error
		limits ILimits
	}{
		{
			name:   "too big file",
			err:    commonerrors.New(commonerrors.ErrTooLarge, "maximum individual file size exceeded"),
			limits: NewLimits(size.B, 10*size.GB, 10*multiplication.Giga, 10*multiplication.Giga, 10*multiplication.Giga, 10*size.GB),
		},
		{
			name:   "too big repo",
			err:    commonerrors.New(commonerrors.ErrTooLarge, "maximum repository size exceeded"),
			limits: NewLimits(10*size.GB, 1*size.B, 10*multiplication.Giga, 10*multiplication.Giga, 10*multiplication.Giga, 10*size.GB),
		},
		{
			name:   "too many files",
			err:    commonerrors.New(commonerrors.ErrTooLarge, "maximum file count exceeded"),
			limits: NewLimits(10*size.GB, 10*size.GB, 1, 10*multiplication.Giga, 10*multiplication.Giga, 10*size.GB),
		},
		{
			name:   "too deep tree",
			err:    commonerrors.New(commonerrors.ErrTooLarge, "maximum tree depth exceeded"),
			limits: NewLimits(10*size.GB, 10*size.GB, 10*multiplication.Giga, 1, 10*multiplication.Giga, 10*size.GB),
		},
		{
			name:   "too many entries",
			err:    commonerrors.New(commonerrors.ErrTooLarge, "maximum entries count exceeded"),
			limits: NewLimits(10*size.GB, 10*size.GB, 10*multiplication.Giga, 10*multiplication.Giga, 10, 10*size.GB), // entries must be greater than MaxEntriesChannelSize
		},
		{
			name:   "too large true size",
			err:    commonerrors.New(commonerrors.ErrTooLarge, "maximum true size exceeded"),
			limits: NewLimits(10*size.GB, 10*size.GB, 10*multiplication.Giga, 10*multiplication.Giga, 10*multiplication.Giga, 10), // entries must be greater than MaxEntriesChannelSize
		},
	}

	fs := filesystem.NewFs(filesystem.StandardFS)
	destPath, err := fs.TempDirInTempDir("git-test")
	require.NoError(t, err)
	defer func() { _ = fs.Rm(destPath) }()

	// Re-run tests but saturate channel during population
	for i := range tests {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {

			c := NewCloneObject()
			c.repo = repoTest
			err = c.SetupLimits(test.limits)
			require.NoError(t, err)

			err = c.ValidateRepository(context.Background())
			assert.True(t, commonerrors.Any(err, commonerrors.ErrTooLarge))
			assert.ErrorContains(t, err, test.err.Error())
		})
	}

	// Check that small channel gets saturated before initialisation complete
	for i := range tests {
		test := tests[i]
		t.Run(fmt.Sprintf("%s (saturate channel)", test.name), func(t *testing.T) {
			MaxEntriesChannelSize = 10

			c := NewCloneObject()
			c.repo = repoTest
			err = c.SetupLimits(test.limits)
			require.NoError(t, err)

			err = c.ValidateRepository(context.Background())
			assert.True(t, commonerrors.Any(err, commonerrors.ErrTooLarge))
		})
	}

	// FIXME enable when a git bomb is created
	//// Check channel saturation during run
	// t.Run("channel saturation during run", func(t *testing.T) {
	//	MaxEntriesChannelSize = 1000
	//	err = fs.Rm(destPath)
	//	require.NoError(t, err)
	//
	//	c := NewCloneObject()
	//	c.repo = repoGitBomb
	//	err = c.SetupLimits(DefaultLimits())
	//	require.NoError(t, err)
	//
	//	err = c.ValidateRepository(context.Background())
	//	assert.True(t, commonerrors.Any(err, commonerrors.ErrTooLarge))
	// })
}

func TestCloneNonExistentRepo(t *testing.T) {
	tests := []struct {
		url           string
		errorContains string
	}{
		{
			url:           "https://github.com/Arm-Examples/Fake-Repo",
			errorContains: "authentication required", // Because GitHub will assume it is a private repository
		},
		{
			url:           "fake.url.com/fake-repo",
			errorContains: "repository not found",
		},
	}
	fs := filesystem.NewFs(filesystem.StandardFS)
	destPath, err := fs.TempDirInTempDir("git-test")
	require.NoError(t, err)
	defer func() { _ = fs.Rm(destPath) }()
	limits := NewLimits(100*size.MB, size.GB, multiplication.Mega, 20, multiplication.Mega, 10*size.GB)

	empty, err := fs.IsEmpty(destPath)
	require.NoError(t, err)
	require.True(t, empty)

	for i := range tests {
		test := tests[i]
		t.Run(test.url, func(t *testing.T) {
			// Cleanup
			err := fs.Rm(destPath)
			require.NoError(t, err)
			empty, err := fs.IsEmpty(destPath)
			require.NoError(t, err)
			require.True(t, empty)
			// Run test
			cloneOptions := GitActionConfig{
				URL: test.url,
			}
			err = CloneWithLimits(context.Background(), destPath, limits, &cloneOptions)
			require.ErrorContains(t, err, test.errorContains)
		})
	}
}

// func TestClone(t *testing.T) {
//	// Setup
//	MaxEntriesChannelSize = 1000
//	fs := filesystem.NewFs(filesystem.StandardFS)
//	destPath, err := fs.TempDirInTempDir("git-test")
//	require.NoError(t, err)
//	isEmpty, err := filesystem.IsEmpty(destPath)
//	require.NoError(t, err)
//	require.True(t, isEmpty)
//	defer func() { _ = fs.Rm(destPath) }()
//	limits := NewLimits(100*units.MB, 1*units.GB, 1e6, 20, 1e6, 1e10) // max file size: 100MB, max repo size: 1GB, max file count: 1 million, max tree depth 1, max entries 1 million
//	c := NewCloneObject()
//
//	// Cleanup and make sure cloning git bomb with no checkout doesn't crash
//	t.Run("cloning git bomb with no checkout doesn't crash", func(t *testing.T) {
//		err = fs.Rm(destPath)
//		require.NoError(t, err)
//		empty, err := fs.IsEmpty(destPath)
//		require.NoError(t, err)
//		require.True(t, empty)
//		err = c.SetupLimits(limits)
//		require.NoError(t, err)
//		err = c.Clone(context.Background(), destPath, &GitActionConfig{
//			URL:        "https://github.com/Katee/git-bomb.git",
//			NoCheckout: true,
//		})
//		require.NoError(t, err)
//	})
// }

func TestCheckAccess(t *testing.T) {

	tests := []struct {
		name    string
		cfg     GitActionConfig
		wantErr bool
	}{
		{
			name:    "public repo - no auth succeeds",
			cfg:     NewGitActionConfig("https://github.com/Arm-Examples/Blinky_MIMXRT1064-EVK_RTX"),
			wantErr: false,
		},
		{
			name:    "non-existent repo - GitHub treats as private - auth error",
			cfg:     NewGitActionConfig("https://github.com/Arm-Examples/Fake-Repo-That-Does-Not-Exist"),
			wantErr: true,
		},
		{
			name:    "invalid URL - network error",
			cfg:     NewGitActionConfig("https://fake.invalid.example.com/repo"),
			wantErr: true,
		},
	}
	for i := range tests {
		tc := tests[i]
		t.Run(tc.name, func(t *testing.T) {
			err := CheckAccess(context.Background(), &tc.cfg)
			if tc.wantErr {
				require.Error(t, err)
				errortest.AssertError(t, err, commonerrors.ErrFailed, commonerrors.ErrInvalid)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestCheckAccessSSHKeyError(t *testing.T) {
	// Does not require network: ResolveAuth fails before any network call
	cfg := NewSSHGitActionConfig("git@github.com:Arm-Examples/Blinky_MIMXRT1064-EVK_RTX.git", "/nonexistent/id_rsa", "", "")
	err := CheckAccess(context.Background(), &cfg)
	errortest.AssertError(t, err, commonerrors.ErrFailed)
}
