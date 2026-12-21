// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package http

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"strings"

	headernames "github.com/go-http-utils/headers"
	"github.com/hashicorp/go-cleanhttp"
	"github.com/hashicorp/go-retryablehttp"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/http/headers"
	"github.com/ARM-software/golang-utils/utils/reflection"
)

// GenericClient is an HTTP client similar to
// http.Client (in fact, entirely based on it), but with extended capabilities (e.g. Options, Delete and Put methods are defined)
// to cover most methods defined in HTTP.
type GenericClient struct {
	client *http.Client
}

// NewGenericClient returns a new HTTP client (GenericClient) based on a standard library client implementation.
// If the raw client is not provided, it will default to the plain HTTP client (See NewPlainHTTPClient).
func NewGenericClient(rawClient *http.Client) IClient {
	c := rawClient
	if c == nil {
		c = &http.Client{
			Transport: cleanhttp.DefaultPooledTransport(),
		}
	}
	return &GenericClient{
		client: c,
	}
}

// NewPlainHTTPClient creates an HTTP client similar to http.DefaultClient but with extended methods and no shared state.
func NewPlainHTTPClient() IClient {
	return NewGenericClient(nil)
}

func (c *GenericClient) Head(url string, opts ...RequestOptions) (*http.Response, error) {
	return doRequest(c, http.MethodHead, url, "", nil, opts...)
}

func (c *GenericClient) Post(url, contentType string, rawBody any, opts ...RequestOptions) (*http.Response, error) {
	return doRequest(c, http.MethodPost, url, contentType, rawBody, opts...)
}

func (c *GenericClient) PostForm(url string, data url.Values, opts ...RequestOptions) (*http.Response, error) {
	return c.Post(url, headers.MIMEXWWWFormURLEncoded, data.Encode(), opts...)
}

func (c *GenericClient) StandardClient() *http.Client {
	return c.client
}

func (c *GenericClient) Get(url string, opts ...RequestOptions) (*http.Response, error) {
	return doRequest(c, http.MethodGet, url, "", nil, opts...)
}

// Do sends the provided HTTP request using the underlying http.Client
// and returns the resulting response.
//
// Validation
// The method performs minimal defensive checks before dispatching:
//   - req must not be nil or empty
//   - req.URL must not be empty
//
// If either validation fails, an UndefinedVariable error is returned.
//
// Security considerations
// Callers validate the initial URL and decide which hosts are permitted.
// Without options, Do uses the underlying client's policies. With options,
// it applies overrides to a private request and client for this call only.
//
// Static analysis tools (e.g. gosec G704) flag direct execution of
// externally influenced requests as a potential Server-Side Request
// Forgery (SSRF) risk. This behaviour is deliberate: callers are
// responsible for validating and constraining req before invoking Do.
func (c *GenericClient) Do(req *http.Request, opts ...RequestOptions) (resp *http.Response, err error) {
	if reflection.IsEmpty(req) {
		err = commonerrors.UndefinedVariable("request")
		return
	}
	if reflection.IsEmpty(req.URL) || reflection.IsEmpty(req.URL.String()) {
		err = commonerrors.UndefinedVariable("request's target (URL)")
		return
	}
	if len(opts) != 0 {
		return doWithOptions(c, req, opts)
	}
	resp, err = c.client.Do(req) //nolint:gosec //G704: SSRF via taint analysis (gosec) It is user's responsibility to check the request
	return
}

// doWithOptions isolates all per-call state before using the shared transport.
func doWithOptions(client IClient, req *http.Request, opts []RequestOptions) (*http.Response, error) {
	if req == nil || req.URL == nil {
		return nil, commonerrors.UndefinedVariable("HTTP request URL")
	}
	request := req.Clone(req.Context())
	var settings requestOptions
	err := collection.EachSlice(opts, func(opt RequestOptions) error {
		if opt == nil {
			return commonerrors.UndefinedParameter("HTTP request option")
		}
		return opt(&settings)
	})
	if err != nil {
		return nil, err
	}
	private, err := requestClient(client, request, settings)
	if err != nil {
		return nil, err
	}
	if err = settings.apply(private, request); err != nil {
		return nil, err
	}
	return NewGenericClient(private).Do(request)
}

func (c *GenericClient) Delete(url string, opts ...RequestOptions) (*http.Response, error) {
	return doRequest(c, http.MethodDelete, url, "", nil, opts...)
}

func (c *GenericClient) Put(url string, rawBody any, opts ...RequestOptions) (*http.Response, error) {
	return doRequest(c, http.MethodPut, url, "", rawBody, opts...)
}

func (c *GenericClient) Options(url string, opts ...RequestOptions) (*http.Response, error) {
	return doRequest(c, http.MethodOptions, url, "", nil, opts...)
}

func (c *GenericClient) Close() error {
	c.client.CloseIdleConnections()
	return nil
}

func doRequest(client IClient, method, endpoint, contentType string, body any, opts ...RequestOptions) (*http.Response, error) {
	bodyReader, err := determineBodyReader(body)
	if err != nil {
		return nil, err
	}
	if closer, ok := bodyReader.(io.Closer); ok {
		defer closer.Close()
	}
	req, err := retryablehttp.NewRequest(method, endpoint, bodyReader)
	if err != nil {
		return nil, err
	}
	if method == http.MethodPost {
		req.Header.Set(headernames.ContentType, contentType)
	}
	// NewRequest sets GetBody, but only retryablehttp.Client.Do opens it.
	// Other clients need the first body on the embedded HTTP request.
	if retry, ok := client.(*RetryableClient); ok && len(opts) == 0 {
		return retry.client.Do(req)
	}
	if bodyReader != nil {
		req.Body, err = req.GetBody()
		if err != nil {
			return nil, err
		}
	}
	return client.Do(req.Request, opts...)
}

func determineBodyReader(rawBody any) (reader io.Reader, err error) {
	switch body := rawBody.(type) {
	case []byte:
		reader = bytes.NewReader(body)
	case *bytes.Buffer:
		reader = bytes.NewReader(body.Bytes())
	case string:
		reader = strings.NewReader(body)
	case io.Reader:
		reader = body
	case nil:

	default:
		err = commonerrors.Newf(commonerrors.ErrInvalid, "cannot handle body's type %T", rawBody)
	}
	return
}
