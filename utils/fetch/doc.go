// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// Package fetch defines a common interface for retrieving one file and its
// resolved source metadata. Construct an [IRequest] with [File], [URL] or [Git]
// and pass it to an [IFetcher] from the fs, http or git submodule.
//
// # Reading content
//
// [FetchBytes] buffers the file in memory, closes the stream and returns no
// bytes on failure. To stream instead, call [IFetcher.Fetch]. For example,
// copy to a temporary destination using an expected digest from a trusted
// source, such as a signed release manifest:
//
//	result, err := f.Fetch(ctx, req, fetch.WithMaxSize("2 MiB"), fetch.WithSHA256(expected))
//	if err != nil {
//		return err
//	}
//	_, copyErr := io.Copy(temp, result.Content)
//	if err := errors.Join(copyErr, result.Content.Close()); err != nil {
//		return err
//	}
//
// The reader hashes each chunk with SHA-256 and compares the final hash
// with the expected hexadecimal digest at EOF. A mismatch returns [ErrDigest].
// Reading beyond the limit returns [ErrTooLarge], even if the destination
// already contains the allowed prefix. Closing early verifies neither check.
// Discard the temporary output on failure. Only publish it after a successful
// copy and close. A digest from the same untrusted source cannot establish
// authenticity: an attacker could replace both the file and its digest.
//
// # Options
//
// The default limit is 16 MiB and digest verification is off. [WithMaxSize]
// accepts "2 MiB" or 2*size.MiB from utils/units/size. [WithMaxBytes] accepts
// an integer byte count. Per-call options override constructor
// defaults, with the last value taking precedence. [WithOptions] groups
// reusable options in the order supplied. Use commonerrors.Any to check for
// [ErrTooLarge], [ErrDigest] and [ErrUnsupportedOption].
//
// Backend authors can define options with [Option], initialise defaults with
// [NewSettings], apply per-call overrides with [Settings.Apply] and wrap the
// opened stream with [Settings.Result].
package fetch
