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
// http. This example follows up to three redirects and prints the final
// URL and the number of bytes downloaded.
//
//	web, err := fetchhttp.New(http.DefaultClient, fetchhttp.WithMaxRedirects(3))
//	if err != nil {
//		return err
//	}
//	req := fetch.URL("https://example.org/models/item.json")
//	data, source, err := fetch.FetchBytes(ctx, web, req)
//	if err != nil {
//		return err
//	}
//	fmt.Printf("%s: %d bytes\n", source.URL, len(data))
package http
