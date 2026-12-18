---
name: golang-utils-http-api
description: Handle generated API calls, HTTP headers, status mapping, response body ownership and redacted diagnostics with utils/http/api and utils/http/headers.
metadata:
  scope: repo
  references: >-
    [API helpers](https://github.com/ARM-software/golang-utils/blob/master/utils/http/api/api.go)
    and [header helpers](https://github.com/ARM-software/golang-utils/blob/master/utils/http/headers/headers.go).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Adapt an API response once

Keep generated client code separate from domain logic. Wrap the endpoint
call in a function accepting the supplied context. Choose a helper by the
result type and who needs the response:

- `api.CallAndCheckSuccess[T]` accepts `(*T, *http.Response, error)` from
  the callback and closes the response body.
- `GenericCallAndCheckSuccess[T]` handles interface results. Check that `T`
  is actually an interface.
- The `AndReturnRawResponse` variants transfer body ownership to the caller.
  Arrange closure whenever a non-nil body is returned, even on failure.
- `CheckAPICallSuccess` checks status and does not close the body.
  `IsCallSuccessful` accepts the full 2xx range. Check more narrowly when
  a partial or empty response would violate the endpoint contract.

Use `headers.SetAuthorisationToken` or `SetAuthorisation` on a private
request. Use `SanitiseHeaders` for diagnostics and separately redact query
parameters and payloads. Do not log raw API error bodies. Reuse
`utils/http/errors.MapErrorToHTTPResponseCode` for typed status failures.

Test a valid response, a successful status with malformed data, a non-2xx
response and a transport error with no response. Verify body closure.

References: [API helpers](https://github.com/ARM-software/golang-utils/blob/master/utils/http/api/api.go)
and [header helpers](https://github.com/ARM-software/golang-utils/blob/master/utils/http/headers/headers.go).
