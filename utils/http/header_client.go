// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package http

import (
	"net/http"
	"net/url"
	"slices"

	headers2 "github.com/go-http-utils/headers"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/http/headers"
)

type ClientWithHeaders struct {
	client  IClient
	headers *headers.Headers
}

func newClientWithHeaders(underlyingClient IClient, headerValues ...string) (c *ClientWithHeaders, err error) {
	c = &ClientWithHeaders{
		headers: headers.NewHeaders(),
	}

	if underlyingClient == nil {
		c.client = NewPlainHTTPClient()
	} else {
		c.client = underlyingClient
	}

	for header := range slices.Chunk(headerValues, 2) {
		if len(header) != 2 {
			err = commonerrors.New(commonerrors.ErrInvalid, "headers must be supplied in key-value pairs")
			return
		}

		c.headers.AppendHeader(header[0], header[1])
	}

	return
}

func NewHTTPClientWithHeaders(headers ...string) (clientWithHeaders IClientWithHeaders, err error) {
	return newClientWithHeaders(nil, headers...)
}

func NewHTTPClientWithEmptyHeaders() (c IClientWithHeaders, err error) {
	return NewHTTPClientWithHeaders()
}

func NewHTTPClientWithUnderlyingClientWithHeaders(underlyingClient IClient, headers ...string) (c IClientWithHeaders, err error) {
	return newClientWithHeaders(underlyingClient, headers...)
}

func NewHTTPClientWithUnderlyingClientWithEmptyHeaders(underlyingClient IClient) (c IClientWithHeaders, err error) {
	return newClientWithHeaders(underlyingClient)
}

func (c *ClientWithHeaders) Head(url string, opts ...RequestOptions) (*http.Response, error) {
	return doRequest(c, http.MethodHead, url, "", nil, opts...)
}

func (c *ClientWithHeaders) Post(url, contentType string, rawBody any, opts ...RequestOptions) (*http.Response, error) {
	return doRequest(c, http.MethodPost, url, contentType, rawBody, opts...)
}

func (c *ClientWithHeaders) PostForm(url string, data url.Values, opts ...RequestOptions) (*http.Response, error) {
	return c.Post(url, headers.MIMEXWWWFormURLEncoded, data.Encode(), opts...)
}

func (c *ClientWithHeaders) StandardClient() *http.Client {
	return c.client.StandardClient()
}

func (c *ClientWithHeaders) Get(url string, opts ...RequestOptions) (*http.Response, error) {
	return doRequest(c, http.MethodGet, url, "", nil, opts...)
}

func (c *ClientWithHeaders) Do(req *http.Request, opts ...RequestOptions) (*http.Response, error) {
	if req == nil {
		return nil, commonerrors.UndefinedVariable("request")
	}
	request := req.Clone(req.Context())
	if request.Header == nil {
		request.Header = make(http.Header)
	}
	c.headers.AppendToRequest(request)
	if req.Method == http.MethodPost && req.Header.Values(headers2.ContentType) != nil {
		request.Header.Set(headers2.ContentType, req.Header.Get(headers2.ContentType))
	}
	return c.client.Do(request, opts...)
}

func (c *ClientWithHeaders) Delete(url string, opts ...RequestOptions) (*http.Response, error) {
	return doRequest(c, http.MethodDelete, url, "", nil, opts...)
}

func (c *ClientWithHeaders) Put(url string, rawBody any, opts ...RequestOptions) (*http.Response, error) {
	return doRequest(c, http.MethodPut, url, "", rawBody, opts...)
}

func (c *ClientWithHeaders) Options(url string, opts ...RequestOptions) (*http.Response, error) {
	return doRequest(c, http.MethodOptions, url, "", nil, opts...)
}

func (c *ClientWithHeaders) Close() error {
	c.client.StandardClient().CloseIdleConnections()
	return nil
}

func (c *ClientWithHeaders) AppendHeader(key, value string) {
	if c.headers == nil {
		c.headers = headers.NewHeaders()
	}
	c.headers.AppendHeader(key, value)
}

func (c *ClientWithHeaders) RemoveHeader(key string) {
	if c.headers == nil {
		return
	}
	c.headers.RemoveHeader(key)
}

func (c *ClientWithHeaders) ClearHeaders() {
	c.headers = headers.NewHeaders()
}
