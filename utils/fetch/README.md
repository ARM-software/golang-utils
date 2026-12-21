<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# Fetch one file

Import `github.com/ARM-software/golang-utils/utils/fetch` and the backend you
need. The examples use aliases `fetchfs`, `fetchhttp` and `fetchgit` for the
`fs`, `http` and `git` submodules. Each constructor returns a `fetch.IFetcher`
implementation. The caller owns the supplied filesystem and HTTP client.

`fetch.File`, `fetch.URL` and `fetch.Git` return distinct request types that
implement `fetch.IRequest`. Each backend validates its request before I/O.
If the kind comes from configuration, use `fetch.NewRequest(kind, args...)`.
Pass one path for `fetch.RequestKindFile`, one URL for `fetch.RequestKindURL`,
or the repository, revision and path for `fetch.RequestKindGit`. The factory
checks the arguments and calls `Validate()` before returning the request.

## Filesystem

```go
root, err := filesystem.NewOsBasePathFs("schemas")
if err != nil { return err }
defer root.Close()
files, err := fetchfs.New(root)
if err != nil { return err }
data, source, err := fetch.FetchBytes(ctx, files, fetch.File("models/item.json"),
    fetchfs.WithSymlinks(true))
```

Pass a `filesystem.FS` from `utils/filesystem`. Use slash-separated relative
paths without `.` or `..` components. Links are rejected by default. Following
links requires `NewOsBasePathFs`, which uses `os.Root` to contain targets.
In-memory and embedded filesystems have no links. For other implementations, rejection
requires `filesystem.IStater` with real link inspection; otherwise the call
fails with `fetchfs.ErrPolicy`. Component checks assume the tree is stable
between inspection and opening. Use an OS root for containment on mutable trees.

## HTTP

```go
client := httputils.NewDefaultPooledClient()
defer client.Close()
web, err := fetchhttp.NewWithClient(client, fetchhttp.WithRedirects(false))
if err != nil { return err }
auth := httputils.Auth{Enforced: true, Scheme: httputils.AuthorisationSchemeBearer, AccessToken: token}
data, source, err := fetch.FetchBytes(ctx, web, fetch.URL(endpoint),
    fetchhttp.WithAuth(auth), fetchhttp.WithRedirects(true), fetchhttp.WithMaxRedirects(3),
    fetch.WithMaxBytes(1<<20), fetch.WithSHA256(expectedHex))
```

Here `httputils` is `github.com/ARM-software/golang-utils/utils/http`.
Use `fetchhttp.New` for an existing `*http.Client`. Per-call authorisation
overrides constructor options and client headers. Redirects are allowed by
default, subject to the underlying client's `CheckRedirect` or Go's
default limit. `WithMaxRedirects(n)` counts hops after the initial request.
Zero stops at the first redirect. `WithRedirects(false)` takes precedence
over the limit and a custom client policy can still reject a redirect.
After an origin change, forwarded headers (including cookies and authorisation)
are removed on every hop. The client jar supplies initial cookies only. A
custom transport controls any credentials it adds itself. Use options rather
than URL user information. `source.URL` is the final URL without query or fragment.

## Git

```go
repos, err := fetchgit.New()
if err != nil { return err }
auth := fetchgit.WithBasicAuth(username, token)
data, source, err := fetch.FetchBytes(ctx, repos,
    fetch.Git("https://example.org/team/models.git", "main", "item.json"), auth)
if err != nil { return err }
pinned := fetch.Git(source.Repository, source.Commit, source.Path)
```

For GitHub HTTPS repositories use `fetchgit.WithGitHubAuthentication(token)`.
For a local repository pass its directory and omit `auth`. For `ssh://` use
`fetchgit.WithSSH` with a `utils/git.SSHAuthConfig`. Supply a branch, tag or
full commit ID. Short names prefer tags, then origin branches, then local
branches. A pinned commit must still be available in the repository. Remote
repositories are cloned in memory without checkout; the file limit applies
to the returned blob, not the repository transfer.

## Streams and options

Constructor options set defaults. Per-call options override them for that
call only, with the last value taking precedence. The default limit is 16 MiB
and digest verification is off. `FetchBytes` returns `([]byte, *fetch.Source, error)`,
closes the stream and discards partial bytes on failure. The source pointer
is the one returned by the backend. Use `commonerrors.Any` to check for `fetch.ErrTooLarge`,
`fetch.ErrDigest` or `fetch.ErrUnsupportedOption`.

Use `fetch.WithOptions` to group policies for reuse. A group applies its
members in order. For example, this call keeps redirects disabled and
overrides the group's 1 MiB limit with 2 MiB:

```go
profile := fetch.WithOptions(fetchhttp.WithRedirects(false), fetch.WithMaxBytes(1<<20))
data, source, err := fetch.FetchBytes(ctx, web, fetch.URL(endpoint),
    profile, fetch.WithMaxBytes(2<<20))
```

An empty group has no effect. A nil option or an option for a different
backend returns `fetch.ErrUnsupportedOption`. Failed overrides leave the
constructor defaults intact.

For streaming, call `result, err := files.Fetch(ctx, fetch.File("item.json"))`.
After checking `err`, defer `result.Content.Close()`. Read through successful
EOF (for example, check the error from `io.Copy`) before trusting the size or
digest. Closing early does not verify the stream.

To add a backend, define a private configuration type `config`, construct
defaults with `fetch.NewSettings(config{}, opts...)`, and define options with
`fetch.Option(func(c *config) error { ... })`. In `Fetch`, use
`fetch.RequestAs[*fetch.FileRequest](request)` (or the appropriate request
type) to check the type and validate the request before any I/O.
Call `defaults.Apply(opts...)`, read the copy's `Backend` field, then return
`settings.Result(ctx, body, source)`. This applies shared limits and verification
without requiring extra interface methods.
