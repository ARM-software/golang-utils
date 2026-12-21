// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// Package http retrieves files over HTTP and HTTPS using a caller-supplied
// HTTP client. Use [NewWithClient] for a golang-utils HTTP client or [New]
// for a standard library client. Identify the file with fetch.URL and supply
// credentials with [WithAuth] or [WithAuthorisation] rather than URL user information.
//
// Redirects follow the client's policy by default. [WithMaxRedirects] limits
// the number of hops after the initial request. [WithRedirects] can
// disable redirects but cannot override a refusal by the client. After an
// origin change, the fetcher strips forwarded headers on every subsequent
// hop. The client's cookie jar supplies cookies for the initial request only.
// The resolved source reports the final URL without query or fragment.
//
// # Example
//
// Import this package as fetchhttp and the standard library's net/http as
// http. This example streams up to 2 MiB to a temporary file. Supply a
// trusted, non-empty SHA-256 digest in expected. The reader compares the
// computed hash with that digest at EOF, so discard the temporary file if
// the copy fails, even if all the bytes appear to have arrived.
//
//	web, err := fetchhttp.New(http.DefaultClient, fetchhttp.WithMaxRedirects(3))
//	if err != nil {
//		return err
//	}
//	req := fetch.URL("https://example.org/models/item.json")
//	result, err := web.Fetch(ctx, req, fetch.WithMaxSize("2 MiB"), fetch.WithSHA256(expected))
//	if err != nil {
//		return err
//	}
//	n, copyErr := io.Copy(temp, result.Content)
//	if err := errors.Join(copyErr, result.Content.Close()); err != nil {
//		return err
//	}
//	fmt.Printf("%s: %d bytes\n", result.Source.URL, n)
package http
