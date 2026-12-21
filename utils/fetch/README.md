<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# Read one file from a filesystem, a URL or a Git revision

Suppose your application validates orders against a JSON schema. Developers
keep a copy on disk, a build downloads it over HTTPS, and a release uses the
version from a specific Git commit. In all three cases you want to read the
schema, reject files larger than 2 MiB and, if you know the expected SHA-256
digest, check that you received the right bytes.

`utils/fetch` lets you write those rules once. You choose **where to read**
by pairing a fetcher with a request. The rest of your code can read the
content and check errors in the same way for all three sources.

| Where is the file? | Create the fetcher with | Describe the file with | What you can record after success |
| --- | --- | --- | --- |
| In a filesystem you supply | `fetchfs.New(root)` | `fetch.File("schemas/order.json")` | `source.Path` relative to the root |
| On a web server | `fetchhttp.New(client)` | `fetch.URL("https://example.org/schemas/order.json")` | `source.URL` after redirects, without query or fragment |
| In a Git repository | `fetchgit.New()` | `fetch.Git(repo, "main", "schemas/order.json")` | `source.Repository`, `source.Commit` and `source.Path` |

Choose `fetch` when the result you need is **one file**. Use
[`utils/filesystem`](../filesystem) to list or modify files,
[`utils/http`](../http) to work with response headers or other HTTP methods,
or [`utils/git`](../git) to work with a repository or checkout.

## Try it with a local file

In a Go module, install the filesystem fetcher. It brings in the shared
`fetch` package and the filesystem utilities:

```sh
go get github.com/ARM-software/golang-utils/utils/fetch/fs
```

Save the following program as `main.go`. Create `schemas/order.json` in the
current directory with the contents `{"type":"object"}`, then run `go run .`.
With no trailing newline, the output is `order.json: 17 bytes`. The program
reads the file without parsing or validating the JSON.

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/ARM-software/golang-utils/utils/fetch"
    fetchfs "github.com/ARM-software/golang-utils/utils/fetch/fs"
    "github.com/ARM-software/golang-utils/utils/filesystem"
)

func main() {
    if err := run(); err != nil {
        log.Fatal(err)
    }
}

func run() error {
    root, err := filesystem.NewOsBasePathFs("schemas")
    if err != nil {
        return err
    }
    defer root.Close()

    files, err := fetchfs.New(root, fetch.WithMaxSize("2 MiB"))
    if err != nil {
        return err
    }
    data, source, err := fetch.FetchBytes(context.Background(), files, fetch.File("order.json"))
    if err != nil {
        return err
    }
    fmt.Printf("%s: %d bytes\n", source.Path, len(data))
    return nil
}
```

The root is already `schemas`, so the request is `order.json`, not
`schemas/order.json`. `FetchBytes` opens the file, reads it into memory,
checks the limit and closes the stream. If the file is too large, it returns
`fetch.ErrTooLarge` and no bytes. Your application still owns the root.

## Choose a source

Import `github.com/ARM-software/golang-utils/utils/fetch` and the backend you
need. The following snippets assume `ctx` is the caller's `context.Context`.
They use aliases `fetchfs`, `fetchhttp` and `fetchgit` for the
`fs`, `http` and `git` submodules. Each constructor returns a `fetch.IFetcher`
implementation. The caller owns the supplied filesystem and HTTP client.

`fetch.File`, `fetch.URL` and `fetch.Git` return distinct request types that
implement `fetch.IRequest`. Each backend validates its request before I/O.
If the kind comes from configuration, use `fetch.NewRequest(kind, args...)`.
Pass one path for `fetch.RequestKindFile`, one URL for `fetch.RequestKindURL`,
or the repository, revision and path for `fetch.RequestKindGit`. The factory
checks the arguments and calls `Validate()` before returning the request.
It does not choose a client or open a connection. Pair the request with the
matching fetcher from the table above.

### Filesystem: follow links inside a root

The first example rejects symbolic links. If your schema directory uses a
link to select the current model, allow links for just that request:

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

### HTTP: download a file and check it against a release manifest

Here `endpoint` is the download URL, `token` is a bearer token and
`expectedHex` is the 64-character SHA-256 digest from a trusted manifest.
The fetcher below normally refuses redirects, but this download may follow up to
three, for example when a release service redirects to file storage.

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

### Git: repeat a build with the same file

The first request reads `item.json` from `main`. Save the resolved commit
ID alongside the build so that a later request can use the same revision
even after `main` moves. A commit ID identifies a repository revision;
it is not the SHA-256 digest of the individual file.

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

## Choose how to read the content

| If you need to… | Use | Who closes the stream? |
| --- | --- | --- |
| Decode a small document or inspect all its bytes | `fetch.FetchBytes(ctx, f, req, opts...)` | `FetchBytes` |
| Copy a file to disk without holding the whole file in memory | `f.Fetch(ctx, req, opts...)` and `io.Copy` | You close `result.Content`, even on failure |

Both paths enforce the same limit and optional digest check. The difference
is **when your code sees the bytes**. `FetchBytes` returns them only on
success. A streaming destination can receive bytes before verification
finishes.

### Set defaults and override them for one request

Constructor options set defaults. Per-call options override them for that
call only, with the last value taking precedence. The default limit is 16 MiB
and digest verification is off. `FetchBytes` returns `([]byte, *fetch.Source, error)`,
closes the stream and discards partial bytes on failure. Use
`commonerrors.Any(err, fetch.ErrDigest)` to check for a digest mismatch,
including when another error wraps it.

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

`WithMaxSize("2 MiB")` and `WithMaxSize(2 * size.MiB)` both allow 2,097,152
bytes. Import `github.com/ARM-software/golang-utils/utils/units/size` for
the numeric constants. `"2 MB"` allows 2,000,000 bytes. The limit must be
a non-negative whole number of bytes. `WithMaxBytes` and `WithMaxSize`
set the same limit. Strings use `size.ParseSize` and have `float64`
precision. Use `WithMaxBytes` for exact integer limits above 2⁵³ bytes.

### Stream and verify before publishing

Use `Fetch` to stream into a temporary file without buffering the entire
file in memory. Obtain `expected` from a trusted source such as a signed
manifest. An empty digest disables verification.

```go
result, err := files.Fetch(ctx, fetch.File("item.json"),
    fetch.WithMaxSize("2 MiB"), fetch.WithSHA256(expected))
if err != nil {
    return err
}
_, copyErr := io.Copy(temp, result.Content)
if err := errors.Join(copyErr, result.Content.Close()); err != nil {
    return err
}
```

The reader computes SHA-256 incrementally. At EOF it compares the computed
hash with the expected hexadecimal digest. `io.Copy` reports `fetch.ErrDigest`
on mismatch or `fetch.ErrTooLarge` if the stream exceeds the limit. The
destination may already contain unverified bytes. Discard it on failure;
close it successfully before publishing it. Closing the input early skips
verification. A matching digest detects changes relative to the trusted
value; it cannot authenticate a file if someone can replace both values.

## Implement a new backend

If you maintain a storage adapter, you can give its callers the same size,
cancellation and digest checks as the built-in fetchers.

To add a backend, define a private configuration type `config`, construct
defaults with `fetch.NewSettings(config{}, opts...)`, and define options with
`fetch.Option(func(c *config) error { ... })`. In `Fetch`, use
`fetch.RequestAs[*fetch.FileRequest](request)` (or the appropriate request
type) to check the type and validate the request before any I/O.
Call `defaults.Apply(opts...)`, read the copy's `Backend` field, then return
`settings.Result(ctx, body, source)`. This applies shared limits and verification
without requiring extra interface methods.
