// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package git

import (
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/transport"

	"github.com/ARM-software/golang-utils/utils/config"
)

// ILimits defines general GitLimits for actions performed during a git clone
type ILimits interface {
	config.IServiceConfiguration
	// Apply states whether the limit should be applied
	Apply() bool
	// GetMaxFileSize returns the maximum size in byte a file can have on a file system
	GetMaxFileSize() int64
	// GetMaxTotalSize returns the maximum size in byte a location can have on a file system (whether it is a file or a folder)
	GetMaxTotalSize() int64
	// GetMaxFileCount returns the maximum number of files allowed in a reposittory
	GetMaxFileCount() int64
	// GetMaxTreeDepth returns the maximum tree depth for a repository
	GetMaxTreeDepth() int64
	// GetMaxEntries returns the maximum total entries allowed in the it repo
	GetMaxEntries() int64
	// GetMaxTrueSize returns the maximum true size of the repo based on blobs
	GetMaxTrueSize() int64
}

// IGitFetchConfig contains the authentication, revision and depth used to fetch Git objects.
type IGitFetchConfig interface {
	// ResolveAuth returns whichever auth method is appropriate (SSH takes precedence over HTTP).
	ResolveAuth() (transport.AuthMethod, error)
	GetDepth() int
	GetReference() string
}

type IGitActionConfig interface {
	config.IServiceConfiguration
	IGitFetchConfig
	GetUrl() string
	// GetAuth returns the HTTP basic-auth transport.AuthMethod.
	GetAuth() transport.AuthMethod
	// GetSSHAuth returns the SSH transport.AuthMethod, or (nil, nil) when SSH is not configured.
	GetSSHAuth() (transport.AuthMethod, error)
	GetRecursiveSubModules() git.SubmoduleRescursivity
	GetTags() git.TagMode
	GetCreate() bool
	GetNoCheckout() bool
}

// ICloneConfig describes the remote source and clone settings for CloneWithOptions.
type ICloneConfig interface {
	IGitFetchConfig
	GetURL() string
	GetNoCheckout() bool
	GetRecursiveSubModules() bool
	GetTags() git.TagMode
}
