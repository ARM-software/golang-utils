// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// Package git retrieves regular files from Git repositories without checking
// out a working tree. Use [New] with fetch.Git to specify a local directory
// or remote URL, a branch, tag or full commit ID, and a repository-relative
// file path. The resolved source includes the commit ID so callers can
// repeat a fetch after a branch or tag moves.
//
// Local repositories are opened directly. Remote repositories are cloned
// in memory; the content limit applies to the file, not the repository
// transfer. Use [WithGitHubAuthentication] for GitHub tokens, [WithBasicAuth]
// for other HTTPS credentials or [WithSSH] for SSH authentication.
package git
