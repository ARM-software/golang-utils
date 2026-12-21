---
name: golang-utils-fetch
description: Load one file such as a schema, configuration file or release asset from a filesystem, HTTP(S) or Git revision. Apply the same size limit and SHA-256 checks across sources, stream downloads or pin a Git revision.
metadata:
  scope: repo
  references: >-
    [Fetch guide](https://github.com/ARM-software/golang-utils/tree/master/utils/fetch)
    and [filesystem example](https://github.com/ARM-software/golang-utils/blob/master/utils/fetch/fs/doc.go).
---

# Retrieve one file

Choose `utils/fetch` when the caller needs the contents of one file and a
record of where it came from. For example, a schema loader can read a local
copy during development, download the published schema over HTTPS in CI or
read a pinned Git revision for a reproducible build. Keep the size limit,
digest check and decoding logic in one place as the source changes.

Use `utils/filesystem` for directory traversal or writes, `utils/http` for
API calls or response headers, and `utils/git` for a working tree. Fetching
does not parse a document or validate its contents against a schema.

## Choose the source at the application boundary

When sources vary, pass a matching `fetch.IFetcher` and `fetch.IRequest`
to the code that consumes the file. `fetch.NewRequest` validates the
description of the file; it does not select or construct a fetcher.

Import `utils/fetch` and only the backend you need. For example, with
`utils/fetch/fs` imported as `fetchfs` and a caller-owned `filesystem.FS`:

```go
func readSchema(ctx context.Context, root filesystem.FS) ([]byte, error) {
    files, err := fetchfs.New(root, fetch.WithMaxBytes(1<<20))
    if err != nil {
        return nil, err
    }
    data, _, err := fetch.FetchBytes(ctx, files, fetch.File("schema.json"))
    return data, err
}
```

- Prefer `fetch.File`, `fetch.URL` or `fetch.Git` for a known source. When
  configuration selects the kind, use `fetch.NewRequest(kind, args...)` and
  check the error before passing the resulting `fetch.IRequest` to a backend.
- Use slash-separated relative paths. Symlinks are rejected by default.
- Pair `fetch.URL` with `utils/fetch/http` and a caller-owned HTTP client.
  Pass credentials through options, never in the URL.
  Use `WithMaxRedirects(n)` to limit hops after the initial request.
- Pair `fetch.Git` with `utils/fetch/git`. Save `Source.Commit` to pin a
  later request. The file limit does not bound an in-memory repository clone.
  For GitHub over HTTPS, pass `fetchgit.WithGitHubAuthentication(token)`.
## Decide when the caller may use the bytes

- Put limits shared by all downloads on the constructor. Override them per
  call for exceptions. The default is 16 MiB and no digest check.
- Use `WithMaxSize("2 MiB")` or `WithMaxSize(2 * size.MiB)` for unit-based
  limits. Use `WithMaxBytes` for an integer byte count.
- `FetchBytes` closes the stream and discards partial data on failure.
  Prefer it for small documents that a decoder needs in memory.
- For larger files, call `f.Fetch`, copy `Result.Content` to temporary
  storage and close the stream even on failure. Check the copy and close
  errors before publishing: a digest mismatch can arrive on the final read.
- Supply `WithSHA256` with a trusted file digest, for example from a signed
  release manifest. A Git commit ID pins a revision, not the file's digest.
  Use `commonerrors.Any(err, fetch.ErrTooLarge)`
  or `commonerrors.Any(err, fetch.ErrDigest)` to distinguish policy failures.

References: [Fetch guide](https://github.com/ARM-software/golang-utils/tree/master/utils/fetch)
and [filesystem example](https://github.com/ARM-software/golang-utils/blob/master/utils/fetch/fs/doc.go).
