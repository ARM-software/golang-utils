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
//
// # Example
//
// Import this package as fetchgit. This example reads a file from the main
// branch of a local repository and prints the commit ID. Use that ID in
// place of "main" to retrieve the same revision later. The commit ID
// identifies a revision; it is not the SHA-256 digest of the file.
// FetchBytes buffers the file and returns no bytes if its hash differs
// from the trusted digest in expected. Import size from utils/units/size.
//
//	repos, err := fetchgit.New()
//	if err != nil {
//		return err
//	}
//	req := fetch.Git("./models", "main", "item.json")
//	data, source, err := fetch.FetchBytes(ctx, repos, req,
//		fetch.WithMaxSize(2*size.MiB), fetch.WithSHA256(expected))
//	if err != nil {
//		return err
//	}
//	fmt.Printf("%s at %s: %d bytes\n", source.Path, source.Commit, len(data))
package git
