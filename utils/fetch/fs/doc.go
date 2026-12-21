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
//
// # Example
//
// Import this package as fetchfs. This example reads a five-byte file from
// an in-memory filesystem and prints "note.txt: hello".
// FetchBytes buffers the file. To stream it instead, call files.Fetch,
// read result.Content through EOF and close it. With fetch.WithSHA256,
// a digest mismatch is reported on the final read, not when opening the file.
//
//	root := filesystem.NewInMemoryFileSystem()
//	if err := root.WriteFile("note.txt", []byte("hello"), 0600); err != nil {
//		return err
//	}
//	files, err := fetchfs.New(root, fetch.WithMaxBytes(5))
//	if err != nil {
//		return err
//	}
//	data, source, err := fetch.FetchBytes(ctx, files, fetch.File("note.txt"))
//	if err != nil {
//		return err
//	}
//	fmt.Printf("%s: %s\n", source.Path, data)
package fs
