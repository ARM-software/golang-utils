// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// Package fetch defines a common interface for retrieving one file and its
// resolved source metadata. Construct an [IRequest] with [File], [URL] or [Git]
// and pass it to an [IFetcher] from the fs, http or git submodule.
//
// # Reading content
//
// [FetchBytes] reads and closes the stream, returning the bytes and [Source].
// For streaming, call [IFetcher.Fetch] and close [Result.Content] after use.
// Size and digest checks complete only when the stream reaches EOF without
// error. Closing early does not verify the content.
//
// # Options
//
// The default limit is 16 MiB and digest verification is off. [WithMaxBytes]
// and [WithSHA256] apply to all backends. Per-call options override constructor
// defaults, with the last value taking precedence. [WithOptions] groups
// reusable options in the order supplied. Use commonerrors.Any to check for
// [ErrTooLarge], [ErrDigest] and [ErrUnsupportedOption].
//
// Backend authors can define options with [Option], initialise defaults with
// [NewSettings], apply per-call overrides with [Settings.Apply] and wrap the
// opened stream with [Settings.Result].
package fetch
