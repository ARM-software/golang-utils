// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// Package fs retrieves files from a caller-owned filesystem.FS.
// Pass the filesystem to [New] and use fetch.File with a slash-separated
// path relative to its root.
//
// Symbolic links are rejected by default. To follow links within an OS
// directory, use filesystem.NewOsBasePathFs and [WithSymlinks] with true.
// The OS root confines access even if the tree changes during retrieval.
// Rejecting links relies on the tree remaining stable between inspection
// and opening. If the policy cannot be enforced, Fetch returns [ErrPolicy].
package fs
