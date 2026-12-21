<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# HTTP request options

Calls such as `client.Get(endpoint)` and `client.Do(req)` still work.
To override defaults for one request, pass options after the existing arguments:

```go
resp, err := client.Do(req, httputils.WithMaxRedirects(2))
if err != nil {
    return err
}
defer resp.Body.Close()
```

Here `httputils` is `github.com/ARM-software/golang-utils/utils/http`.
`WithMaxRedirects` counts hops after the initial request. Zero stops at the
first redirect. `WithRedirects(false)` takes precedence over the limit.
`WithAuthorisation` accepts a complete header value; an empty value clears
the client's default. The last value for each option wins.

## Custom implementations and mocks

Add `opts ...httputils.RequestOptions` to `Get`, `Head`, `Post`, `PostForm`,
`Put`, `Delete`, `Options` and `Do`. Forward `opts...` to the underlying
client, for example:

```go
func (c *Client) Do(req *http.Request, opts ...httputils.RequestOptions) (*http.Response, error) {
    return c.client.Do(req, opts...)
}
```

Use `httputils.NewGenericClient` to adapt a standard `*http.Client`. The
standard client's `Do` method has a different signature. When passing a
method value to code that expects `func(*http.Request) (*http.Response, error)`,
wrap the call in a function with that signature.

Regenerate mocks for `IClient` and interfaces that embed it. Update mock
expectations for calls that supply options. `Close` and `StandardClient`
retain their existing signatures.
