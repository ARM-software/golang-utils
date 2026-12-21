// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package http

import (
	"net/http"
	"net/url"
	"strings"

	headernames "github.com/go-http-utils/headers"
	"github.com/hashicorp/go-retryablehttp"
	"golang.org/x/oauth2"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/field"
	"github.com/ARM-software/golang-utils/utils/http/headers"
	"github.com/ARM-software/golang-utils/utils/reflection"
	"github.com/ARM-software/golang-utils/utils/validation"
)

// RequestOptions configures a single [IClient] request. Later options take precedence.
type RequestOptions func(*requestOptions) error

type requestOptions struct {
	authorisation *string
	redirects     *bool
	maxRedirects  *int
}

// Go's default policy permits ten requests, including the initial one.
const defaultMaxRedirects = 9

// WithAuthorisation overrides the complete Authorization header, including
// any OAuth default. An empty value clears the header.
func WithAuthorisation(value string) RequestOptions {
	return func(o *requestOptions) error {
		if strings.ContainsAny(value, "\r\n") {
			return commonerrors.New(commonerrors.ErrInvalid, "authorisation header")
		}
		o.authorisation = field.ToOptionalString(value)
		return nil
	}
}

// WithRedirects allows or refuses HTTP(S) redirects for one request. When
// allowed, the client's redirect policy still applies. Cookies are sent only
// on the initial request and headers are cleared after a change of origin.
func WithRedirects(allow bool) RequestOptions {
	return func(o *requestOptions) error {
		o.redirects = field.ToOptionalBool(allow)
		return nil
	}
}

// WithMaxRedirects limits the number of redirects followed after the initial
// request. Zero returns the first redirect response. A custom CheckRedirect
// may impose a stricter policy. WithRedirects(false) always takes precedence.
func WithMaxRedirects(maxRedirects int) RequestOptions {
	return func(o *requestOptions) error {
		if maxRedirects < 0 {
			return commonerrors.New(commonerrors.ErrOutOfRange, "negative redirect limit")
		}
		o.maxRedirects = field.ToOptionalInt(maxRedirects)
		return nil
	}
}

func (o requestOptions) apply(client *http.Client, req *http.Request) error {
	if o.authorisation != nil {
		if reflection.IsEmpty(*o.authorisation) {
			req.Header.Del(headernames.Authorization)
		} else if err := headers.SetAuthorisation(req, *o.authorisation); err != nil {
			return err
		}
	}
	if client.Jar != nil {
		collection.ForEach(client.Jar.Cookies(req.URL), req.AddCookie)
		client.Jar = nil
	}
	check := client.CheckRedirect
	limit := o.maxRedirects
	if limit == nil && check == nil {
		limit = field.ToOptionalInt(defaultMaxRedirects)
	}
	allow := field.Optional(o.redirects, true) && (limit == nil || *limit > 0)
	crossed := false
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if !allow || !validRedirect(next.URL) {
			return http.ErrUseLastResponse
		}
		if limit != nil && len(via) > *limit {
			return commonerrors.Newf(commonerrors.ErrOutOfRange, "exceeded %d redirects", *limit)
		}
		if check != nil {
			if err := check(next, via); err != nil {
				return err
			}
		}
		if !validRedirect(next.URL) {
			return http.ErrUseLastResponse
		}
		crossed = crossed || next.URL.Scheme != req.URL.Scheme || !strings.EqualFold(next.URL.Host, req.URL.Host)
		if crossed {
			// net/http may restore initial credentials on subsequent hops.
			clear(next.Header)
		} else {
			next.Header.Del(headernames.Cookie)
		}
		return nil
	}
	return nil
}

func validRedirect(u *url.URL) bool {
	return u != nil && (u.Scheme == "http" || u.Scheme == "https") && u.User == nil &&
		reflection.IsNotEmpty(u.Hostname()) && (reflection.IsEmpty(u.Port()) || validation.IsPort.Validate(u.Port()) == nil)
}

func requestClient(client IClient, req *http.Request, settings requestOptions) (*http.Client, error) {
	if reflection.IsNilInterface(client) {
		return nil, commonerrors.UndefinedVariable("HTTP client")
	}
	if req.Header == nil {
		req.Header = make(http.Header)
	}
	if c, ok := client.(IRetryableClient); ok {
		return settings.singleHopRetryClient(c.UnderlyingClient(), req)
	}
	base := client.StandardClient()
	if base == nil {
		return nil, commonerrors.UndefinedVariable("standard HTTP client")
	}
	private := *base
	if err := settings.applyOAuth(&private, req); err != nil {
		return nil, err
	}
	return &private, nil
}

// Set the token on the initial request so a redirect cannot silently
// reintroduce credentials that the caller's redirect policy removed.
func (o requestOptions) applyOAuth(client *http.Client, req *http.Request) error {
	transport, ok := client.Transport.(*oauth2.Transport)
	if !ok {
		return nil
	}
	client.Transport = transport.Base
	if o.authorisation != nil {
		return nil
	}
	if transport.Source == nil {
		return commonerrors.UndefinedVariable("OAuth token source")
	}
	token, err := transport.Source.Token()
	if err != nil || token == nil {
		return commonerrors.New(commonerrors.ErrUnauthorised, "cannot obtain OAuth token")
	}
	token.SetAuthHeader(req)
	return nil
}

// Keep redirects and cookies on the outer client. The retry transport must
// return each redirect to it, rather than following the redirect internally.
func (o requestOptions) singleHopRetryClient(base *retryablehttp.Client, req *http.Request) (*http.Client, error) {
	if base == nil || base.HTTPClient == nil {
		return nil, commonerrors.UndefinedVariable("retryable HTTP client")
	}
	outer := *base.HTTPClient
	if err := o.applyOAuth(&outer, req); err != nil {
		return nil, err
	}
	hop := outer
	hop.Jar = nil
	hop.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	// Construct fresh synchronisation state and avoid logging request URLs.
	retry := &retryablehttp.Client{
		HTTPClient:   &hop,
		RetryWaitMin: base.RetryWaitMin,
		RetryWaitMax: base.RetryWaitMax,
		RetryMax:     base.RetryMax,
		CheckRetry:   base.CheckRetry,
		Backoff:      base.Backoff,
		ErrorHandler: base.ErrorHandler,
		PrepareRetry: base.PrepareRetry,
	}
	outer.Transport = retry.StandardClient().Transport
	return &outer, nil
}
