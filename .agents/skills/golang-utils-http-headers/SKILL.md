---
name: golang-utils-http-headers
description: Set, read and sanitise HTTP headers with utils/http/headers, handle bearer tokens, override client authorisation and prevent credentials crossing redirect origins.
metadata:
  scope: repo
  references: >-
    [Header helpers](https://github.com/ARM-software/golang-utils/blob/master/utils/http/headers/headers.go)
    and [HTTP clients](https://github.com/ARM-software/golang-utils/tree/master/utils/http).
---

# Work with HTTP headers

Use `github.com/ARM-software/golang-utils/utils/http/headers` before writing
header parsing or formatting code. Use `net/http` for the request itself and
alias `utils/http` as `httputils`. Keep request-specific headers off shared clients.

```go
value, err := headers.GenerateAuthorizationHeaderValue("Bearer", token)
if err != nil {
    return nil, err
}
return client.Do(req,
    httputils.WithAuthorisation(value), httputils.WithMaxRedirects(2))
```

The caller closes the response body. `WithAuthorisation("")` clears a client
default. For a private request without client overrides, use
`headers.SetAuthorisationToken(req, scheme, token)` or `SetAuthorisation`
for a complete value. `SetAuthorisationIfNotPresent` preserves an existing
value. Start with `http.NewRequestWithContext` so the header map is initialised.

- Read the complete value with `FetchAuthorisation`. Use `ParseAuthorisationValue`
  for a scheme and token, or `ParseAuthorizationHeader` for a request that
  may also carry WebSocket credentials.
- `FromRequest` and `FromResponse` keep only the first value per header.
  Use the native `http.Header.Values` when repeated values matter.
- Use `SanitiseHeaders` on a header map for diagnostics. Redact URL queries,
  credentials and bodies separately. Never include tokens in error messages.
- When testing redirects, check that credentials are absent on subsequent
  hops after an origin change and that the original client is reusable.

References: [Header helpers](https://github.com/ARM-software/golang-utils/blob/master/utils/http/headers/headers.go)
and [HTTP clients](https://github.com/ARM-software/golang-utils/tree/master/utils/http).
