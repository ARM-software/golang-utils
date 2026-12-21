// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package http

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	"github.com/ARM-software/golang-utils/utils/fetch"
	httputils "github.com/ARM-software/golang-utils/utils/http"
	"github.com/ARM-software/golang-utils/utils/http/headers"
	"github.com/ARM-software/golang-utils/utils/safecast"
)

type transport func(*http.Request) (*http.Response, error)

func (fn transport) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func TestClientHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, html.EscapeString(r.Header.Get("X-Client")+":"+headers.FetchAuthorisation(r)))
	}))
	defer server.Close()
	client, err := httputils.NewHTTPClientWithHeaders("X-Client", "test", "Authorization", "Bearer default")
	require.NoError(t, err)
	defer client.Close()
	f, err := NewWithClient(client)
	require.NoError(t, err)
	auth := httputils.Auth{Enforced: true, Scheme: httputils.AuthorisationSchemeBearer, AccessToken: "override"}
	for _, tc := range []struct {
		opts []fetch.FetchOption
		want string
	}{
		{nil, "test:Bearer default"},
		{[]fetch.FetchOption{WithAuth(auth)}, "test:Bearer override"},
		{[]fetch.FetchOption{WithAuth(httputils.Auth{})}, "test:"},
		{nil, "test:Bearer default"},
	} {
		data, _, err := fetch.FetchBytes(t.Context(), f, fetch.URL(server.URL), tc.opts...)
		require.NoError(t, err)
		assert.Equal(t, tc.want, string(data))
	}
}

func TestRetryClientRedirectPolicy(t *testing.T) {
	var attempts, visits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		visits.Add(1)
		assert.Empty(t, headers.FetchAuthorisation(r))
		_, _ = io.WriteString(w, "ok")
	}))
	defer target.Close()
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test", headers.FetchAuthorisation(r))
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer origin.Close()
	cfg := httputils.DefaultRobustHTTPClientConfiguration()
	cfg.RetryPolicy.RetryMax = 1
	cfg.RetryPolicy.RetryWaitMin = time.Millisecond
	cfg.RetryPolicy.RetryWaitMax = time.Millisecond
	client := httputils.NewConfigurableRetryableOauthClient(cfg, "test")
	defer client.Close()
	f, err := NewWithClient(client)
	require.NoError(t, err)
	req := fetch.URL(origin.URL)
	_, _, err = fetch.FetchBytes(t.Context(), f, req, WithRedirects(false))
	assert.Error(t, err)
	assert.EqualValues(t, 2, attempts.Load())
	assert.Zero(t, visits.Load())
	data, _, err := fetch.FetchBytes(t.Context(), f, req)
	require.NoError(t, err)
	assert.Equal(t, "ok", string(data))
	assert.EqualValues(t, 1, visits.Load())
}

func TestInjectedTransport(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/cancel" {
			cancel()
			return nil, r.Context().Err()
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("abc")), ContentLength: -1}, nil
	})}
	f, err := New(client)
	require.NoError(t, err)
	data, src, err := fetch.FetchBytes(ctx, f, fetch.URL("https://example.org/file?token=secret"))
	require.NoError(t, err)
	require.NotNil(t, src)
	assert.Equal(t, "abc", string(data))
	assert.Equal(t, "https://example.org/file", src.URL)
	_, _, err = fetch.FetchBytes(ctx, f, fetch.URL("http://127.0.0.1:65536/file"))
	errortest.AssertError(t, err, commonerrors.ErrInvalid)
	_, err = f.Fetch(ctx, fetch.URL("https://example.org/cancel"))
	errortest.AssertError(t, err, context.Canceled)
	errortest.AssertError(t, err, commonerrors.ErrCancelled)
}

func TestHTTPErrorClassification(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	f, err := New(server.Client())
	require.NoError(t, err)
	_, err = f.Fetch(t.Context(), fetch.URL(server.URL+"/missing?token=secret"))
	errortest.RequireError(t, err, commonerrors.ErrNotFound)
	assert.NotContains(t, err.Error(), "secret")
}

func TestRedirects(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		collection.ForEachValues(func(key string) {
			assert.Empty(t, r.Header.Get(key), "forwarded %s", key)
		}, "Authorization", "Cookie", "Referer")
		_, _ = w.Write([]byte("ok"))
	}))
	defer target.Close()
	origin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test", headers.FetchAuthorisation(r))
		assert.NotEmpty(t, r.Cookies())
		http.Redirect(w, r, target.URL+"/file?signature=secret", http.StatusFound)
	}))
	defer origin.Close()
	client := origin.Client()
	jar, err := cookiejar.New(nil)
	require.NoError(t, err)
	client.Jar = jar
	u, err := url.Parse(origin.URL)
	require.NoError(t, err)
	client.Jar.SetCookies(u, []*http.Cookie{{Name: "session", Value: "private", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode}})
	f, err := New(client, WithRedirects(false))
	require.NoError(t, err)
	req := fetch.URL(origin.URL + "?token=secret")
	auth := WithAuthorisation("Bearer test")
	data, src, err := fetch.FetchBytes(t.Context(), f, req, auth, WithRedirects(true))
	require.NoError(t, err)
	require.NotNil(t, src)
	assert.Equal(t, "ok", string(data))
	assert.Equal(t, target.URL+"/file", src.URL)
	_, err = f.Fetch(t.Context(), req, auth)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "secret")
	assert.Nil(t, client.CheckRedirect)
	assert.Same(t, jar, client.Jar)
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return commonerrors.New(commonerrors.ErrForbidden, "secret")
	}
	_, err = f.Fetch(t.Context(), req, auth, WithRedirects(true))
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "secret")
}

func TestMaxRedirects(t *testing.T) {
	var visits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		visits.Add(1)
		switch r.URL.Path {
		case "/":
			http.Redirect(w, r, "/second", http.StatusFound)
		case "/second":
			http.Redirect(w, r, "/file", http.StatusFound)
		default:
			_, _ = io.WriteString(w, "ok")
		}
	}))
	defer server.Close()
	_, err := New(server.Client(), WithMaxRedirects(-1))
	errortest.AssertError(t, err, commonerrors.ErrOutOfRange)
	f, err := New(server.Client(), WithMaxRedirects(1))
	require.NoError(t, err)
	req := fetch.URL(server.URL)
	_, _, err = fetch.FetchBytes(t.Context(), f, req, WithMaxRedirects(0))
	assert.ErrorContains(t, err, "302")
	assert.EqualValues(t, 1, visits.Swap(0))
	data, _, err := fetch.FetchBytes(t.Context(), f, req, WithMaxRedirects(2))
	require.NoError(t, err)
	assert.Equal(t, "ok", string(data))
	assert.EqualValues(t, 3, visits.Swap(0))
	_, _, err = fetch.FetchBytes(t.Context(), f, req)
	errortest.AssertError(t, err, commonerrors.ErrOutOfRange)
	assert.EqualValues(t, 2, visits.Load())
}

func TestCancelDownload(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	disconnected := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "a")
		w.(http.Flusher).Flush()
		select {
		case <-r.Context().Done():
			close(disconnected)
		case <-time.After(5 * time.Second):
			assert.Fail(t, "server did not observe cancellation")
		}
	}))
	defer server.Close()
	defer cancel()
	f, err := NewWithClient(httputils.NewGenericClient(server.Client()))
	require.NoError(t, err)
	result, err := f.Fetch(ctx, fetch.URL(server.URL))
	require.NoError(t, err)
	defer result.Content.Close()
	var first [1]byte
	_, err = io.ReadFull(result.Content, first[:])
	require.NoError(t, err)
	assert.Equal(t, byte('a'), first[0])
	cancel()
	_, err = io.ReadAll(result.Content)
	errortest.AssertError(t, err, context.Canceled)
	select {
	case <-disconnected:
	case <-time.After(5 * time.Second):
		require.Fail(t, "client did not cancel the request before closing the stream")
	}
}

func TestDownloadVerification(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush() // No Content-Length.
		_, _ = io.WriteString(w, "abc")
	}))
	defer server.Close()
	const digest = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	f, err := New(server.Client(), fetch.WithMaxBytes(3), fetch.WithSHA256(digest))
	require.NoError(t, err)
	for _, tc := range []struct {
		name    string
		options []fetch.FetchOption
		want    error
	}{
		{"exact", nil, nil},
		{"oversized", []fetch.FetchOption{fetch.WithMaxBytes(2)}, fetch.ErrTooLarge},
		{"mismatch", []fetch.FetchOption{fetch.WithSHA256(strings.Repeat("0", 64))}, fetch.ErrDigest},
		{"defaults retained", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, src, err := fetch.FetchBytes(t.Context(), f, fetch.URL(server.URL+"/file"), tc.options...)
			require.NotNil(t, src)
			assert.Equal(t, server.URL+"/file", src.URL)
			if tc.want == nil {
				assert.NoError(t, err)
				assert.Equal(t, "abc", string(data))
			} else {
				errortest.AssertError(t, err, tc.want)
				assert.Nil(t, data)
			}
		})
	}
}

func TestConcurrentOverrides(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/final", http.StatusFound)
			return
		}
		w.(http.Flusher).Flush()
		_, _ = io.WriteString(w, html.EscapeString(headers.FetchAuthorisation(r)))
	}))
	defer server.Close()
	f, err := New(server.Client())
	require.NoError(t, err)
	shared := fetch.WithOptions(WithRedirects(true), fetch.WithMaxBytes(0))
	var wg sync.WaitGroup
	for i := range 30 {
		wg.Go(func() {
			token := fmt.Sprintf("Bearer %d", i)
			allow := i%3 != 0
			limit := safecast.ToInt64(len(token) - i%2)
			data, _, err := fetch.FetchBytes(t.Context(), f, fetch.URL(server.URL), shared, WithAuthorisation(token), WithRedirects(allow), fetch.WithMaxBytes(limit))
			switch {
			case !allow:
				assert.ErrorContains(t, err, "302")
			case i%2 != 0:
				errortest.AssertError(t, err, fetch.ErrTooLarge)
			default:
				assert.NoError(t, err)
				assert.Equal(t, token, string(data))
			}
		})
	}
	wg.Wait()
}
