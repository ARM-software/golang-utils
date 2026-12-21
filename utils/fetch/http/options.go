// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package http

import (
	"strings"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/fetch"
	httputils "github.com/ARM-software/golang-utils/utils/http"
	"github.com/ARM-software/golang-utils/utils/http/headers"
)

type config struct {
	auth         httputils.RequestOptions
	redirects    bool
	maxRedirects httputils.RequestOptions
}

// WithAuthorisation sets the complete Authorization header, or clears it if empty.
func WithAuthorisation(value string) fetch.FetchOption {
	return fetch.Option(func(c *config) error {
		if strings.ContainsAny(value, "\r\n") {
			return commonerrors.New(commonerrors.ErrInvalid, "authorisation header")
		}
		c.auth = httputils.WithAuthorisation(value)
		return nil
	})
}

// WithAuth uses the repository's authentication configuration. An unenforced
// configuration clears any authorisation supplied by the client or constructor.
func WithAuth(auth httputils.Auth) fetch.FetchOption {
	if !auth.Enforced {
		return WithAuthorisation("")
	}
	value, err := headers.GenerateAuthorizationHeaderValue(auth.Scheme, auth.AccessToken)
	if err != nil {
		return fetch.Option(func(*config) error { return err })
	}
	return WithAuthorisation(value)
}

// WithRedirects(false) refuses all redirects, regardless of the redirect limit.
func WithRedirects(allow bool) fetch.FetchOption {
	return fetch.Option(func(c *config) error { c.redirects = allow; return nil })
}

// WithMaxRedirects caps redirects after the initial request. Zero disables
// redirects. By default the client's policy or Go's standard limit applies.
func WithMaxRedirects(maxRedirects int) fetch.FetchOption {
	return fetch.Option(func(c *config) error {
		if maxRedirects < 0 {
			return commonerrors.New(commonerrors.ErrOutOfRange, "negative redirect limit")
		}
		c.maxRedirects = httputils.WithMaxRedirects(maxRedirects)
		return nil
	})
}
