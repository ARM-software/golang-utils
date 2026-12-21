// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package http_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	httputils "github.com/ARM-software/golang-utils/utils/http"
	"github.com/ARM-software/golang-utils/utils/http/headers"
)

func TestRequestOptionsAcrossClients(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer override", headers.FetchAuthorisation(r))
		assert.Equal(t, strings.TrimPrefix(r.URL.Path, "/"), r.Method)
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		switch r.Method {
		case http.MethodPost:
			assert.Equal(t, "a=b", string(body))
			assert.Equal(t, headers.MIMEXWWWFormURLEncoded, r.Header.Get("Content-Type"))
		case http.MethodPut:
			assert.Equal(t, "data", string(body))
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	wrapped, err := httputils.NewHTTPClientWithUnderlyingClientWithHeaders(
		httputils.NewGenericClient(server.Client()), "Authorization", "Bearer default", "Content-Type", "text/plain")
	require.NoError(t, err)
	for name, client := range map[string]httputils.IClient{
		"generic":   httputils.NewGenericClient(server.Client()),
		"headers":   wrapped,
		"retryable": httputils.NewRetryableClient(),
	} {
		t.Run(name, func(t *testing.T) {
			defer client.Close()
			opts := []httputils.RequestOptions{httputils.WithAuthorisation("Bearer override"), httputils.WithMaxRedirects(1)}
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPatch, server.URL+"/PATCH", nil)
			require.NoError(t, err)
			requests := []func() (*http.Response, error){
				func() (*http.Response, error) { return client.Get(server.URL+"/GET", opts...) },
				func() (*http.Response, error) { return client.Head(server.URL+"/HEAD", opts...) },
				func() (*http.Response, error) { return client.Delete(server.URL+"/DELETE", opts...) },
				func() (*http.Response, error) { return client.Options(server.URL+"/OPTIONS", opts...) },
				func() (*http.Response, error) {
					return client.Post(server.URL+"/POST", headers.MIMEXWWWFormURLEncoded, "a=b", opts...)
				},
				func() (*http.Response, error) {
					return client.PostForm(server.URL+"/POST", url.Values{"a": {"b"}}, opts...)
				},
				func() (*http.Response, error) {
					return client.Put(server.URL+"/PUT", strings.NewReader("data"), opts...)
				},
				func() (*http.Response, error) { return client.Do(req, opts...) },
			}
			collection.ForEach(requests, func(send func() (*http.Response, error)) {
				resp, err := send()
				require.NoError(t, err)
				require.NoError(t, resp.Body.Close())
				assert.Equal(t, http.StatusNoContent, resp.StatusCode)
			})
		})
	}
}

func TestDoWithOptions(t *testing.T) {
	seen := make(chan string, 3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen <- headers.FetchAuthorisation(r)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	client := httputils.NewGenericClient(server.Client())
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL, nil)
	require.NoError(t, err)
	require.NoError(t, headers.SetAuthorisation(req, "Bearer original"))

	send := func(want string, opts ...httputils.RequestOptions) {
		t.Helper()
		resp, err := client.Do(req, opts...)
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
		assert.Equal(t, want, <-seen)
		assert.Equal(t, "Bearer original", headers.FetchAuthorisation(req))
	}
	send("Bearer second", httputils.WithAuthorisation("Bearer first"), httputils.WithAuthorisation("Bearer second"))
	send("", httputils.WithAuthorisation(""))
	send("Bearer original")

	resp, err := client.Do(req, httputils.WithAuthorisation("Bearer secret\r\nX-Test: invalid"))
	if resp != nil {
		require.NoError(t, resp.Body.Close())
	}
	errortest.RequireError(t, err, commonerrors.ErrInvalid)
	assert.NotContains(t, err.Error(), "secret")
	assert.Empty(t, seen)
}
