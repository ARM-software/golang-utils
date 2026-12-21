// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package http

import (
	"context"
	"net/http"
	"net/url"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/fetch"
	httputils "github.com/ARM-software/golang-utils/utils/http"
	httperrors "github.com/ARM-software/golang-utils/utils/http/errors"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
	"github.com/ARM-software/golang-utils/utils/reflection"
	"github.com/ARM-software/golang-utils/utils/validation"
)

var _ fetch.IFetcher = (*Fetcher)(nil)

// Fetcher retrieves HTTP(S) resources with a caller-owned client.
type Fetcher struct {
	client   httputils.IClient
	defaults *fetch.Settings[config]
}

// New follows redirects by default. The client and transport stay caller-owned.
// Jar cookies are read for the initial URL only; responses do not update the jar.
func New(client *http.Client, opts ...fetch.FetchOption) (*Fetcher, error) {
	if client == nil {
		return nil, commonerrors.UndefinedVariable("HTTP client")
	}
	return NewWithClient(httputils.NewGenericClient(client), opts...)
}

// NewWithClient uses a caller-owned golang-utils HTTP client. Its default
// headers are applied before constructor and per-call authorisation options.
func NewWithClient(client httputils.IClient, opts ...fetch.FetchOption) (*Fetcher, error) {
	if reflection.IsNilInterface(client) {
		return nil, commonerrors.UndefinedVariable("HTTP client")
	}
	s, err := fetch.NewSettings(config{redirects: true}, opts...)
	if err != nil {
		return nil, err
	}
	return &Fetcher{client, s}, nil
}

func clean(u url.URL) string {
	u.User = nil
	u.RawQuery, u.Fragment, u.RawFragment, u.ForceQuery = "", "", "", false
	return u.String()
}

// Fetch returns the response body and the final URL without query or fragment.
func (f *Fetcher) Fetch(ctx context.Context, request fetch.IRequest, opts ...fetch.FetchOption) (*fetch.Result, error) {
	if err := parallelisation.DetermineContextError(ctx); err != nil {
		return nil, err
	}
	r, err := fetch.RequestAs[*fetch.URLRequest](request)
	if err != nil {
		return nil, err
	}
	s, err := f.defaults.Apply(opts...)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.URL, nil)
	if err != nil || (reflection.IsNotEmpty(req.URL.Port()) && validation.IsPort.Validate(req.URL.Port()) != nil) {
		return nil, commonerrors.New(commonerrors.ErrInvalid, "expected an HTTP(S) URL without user information")
	}
	options := []httputils.RequestOptions{httputils.WithRedirects(s.Backend.redirects)}
	if s.Backend.auth != nil {
		options = append(options, s.Backend.auth)
	}
	if s.Backend.maxRedirects != nil {
		options = append(options, s.Backend.maxRedirects)
	}
	final := clean(*req.URL)
	resp, err := f.client.Do(req, options...)
	if err != nil {
		return nil, convertError(ctx, err, final)
	}
	if resp.Request != nil && resp.Request.URL != nil {
		final = clean(*resp.Request.URL)
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		cause := httperrors.MapErrorToHTTPResponseCode(resp.StatusCode)
		if cause == nil {
			cause = commonerrors.ErrUnexpected
		}
		return nil, commonerrors.Newf(cause, "GET %s: HTTP %d", final, resp.StatusCode)
	}
	return s.Result(ctx, resp.Body, &fetch.Source{URL: final}), nil
}

func convertError(ctx context.Context, err error, cleanURL string) error {
	if ctxErr := parallelisation.DetermineContextError(ctx); ctxErr != nil {
		return commonerrors.Join(ctxErr, ctx.Err())
	}
	if cause, ok := collection.FirstBy([]error{context.Canceled, context.DeadlineExceeded}, func(cause error) bool {
		return commonerrors.Any(err, cause)
	}); ok {
		return commonerrors.Join(commonerrors.ConvertContextError(cause), cause)
	}
	if commonerrors.Any(err, commonerrors.ErrUnauthorised) {
		return commonerrors.ErrUnauthorised
	}
	if commonerrors.Any(err, commonerrors.ErrOutOfRange) {
		return commonerrors.New(commonerrors.ErrOutOfRange, "HTTP redirect limit exceeded")
	}
	// Transport errors may include credentials or a signed query string.
	return commonerrors.Newf(commonerrors.ErrUnavailable, "GET %s failed", cleanURL)
}
