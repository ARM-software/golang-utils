---
name: golang-utils-http-clients
description: Choose and inject utils/http clients, manage connection pools, configure retries and authentication, and test redirect policies.
metadata:
  scope: repo
  references: >-
    [HTTP clients](https://github.com/ARM-software/golang-utils/tree/master/utils/http),
    [cleanhttp](https://github.com/hashicorp/go-cleanhttp) and [net/http](https://pkg.go.dev/net/http).
---

# Choose a client by lifetime and retry policy

Accept `http.IClient` from `utils/http` at a reusable boundary. Use an alias
such as `httputils` to distinguish it from `net/http`. Adapt an existing
standard client with `NewGenericClient`. For a long-lived pool create a
`NewDefaultPooledClient` once, share it and close it at the owner's shutdown.

```go
req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
if err != nil {
    return nil, err
}
return client.Do(req) // The caller owns the response body.
```

Choose `NewConfigurableRetryableClient` only for replayable operations.
Check the difference between attempts and retries. Bound the total time
with the caller's deadline and avoid stacking retries in the caller and
transport. Review `utils/retry/options.go` for standalone retry policies.

Pass `opts ...httputils.RequestOptions` to any request method, for example
`client.Do(req, opts...)` or `client.Get(endpoint, opts...)`.
`WithRedirects(false)` refuses redirects, `WithMaxRedirects(n)` caps hops
after the first request and `WithAuthorisation(value)` sets or clears the
complete header. With options, the cookie jar supplies initial cookies only.
Custom implementations must accept the variadic options on all eight request methods.
See `golang-utils-http-headers` for header construction and redaction.

Keep per-call credentials on the request. Inspect client wrappers before
calling `StandardClient()`: default headers can be applied in `Do`, and a
retry transport can follow redirects internally. Never mutate a shared
client to change one request. Use two local servers on different ports to
test cross-origin credential handling, cancellation and the caller's policy.

References: [HTTP clients](https://github.com/ARM-software/golang-utils/tree/master/utils/http),
[cleanhttp](https://github.com/hashicorp/go-cleanhttp) and [net/http](https://pkg.go.dev/net/http).
