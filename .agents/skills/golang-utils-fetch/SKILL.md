---
name: golang-utils-fetch
description: Retrieve a single file from a filesystem, HTTP(S) or Git revision, stream the content, enforce a byte limit or verify a SHA-256 digest.
metadata:
  scope: repo
  references: >-
    [Fetch guide](https://github.com/ARM-software/golang-utils/tree/master/utils/fetch)
    and [filesystem examples](https://github.com/ARM-software/golang-utils/blob/master/utils/fetch/fs/fs_test.go).
---

# Retrieve one file

Use `utils/fetch` for a common size limit, optional digest check and source
metadata across backends. For directory traversal, general HTTP calls or a
working tree, use `utils/filesystem`, `utils/http` or `utils/git` directly.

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
- Use `WithMaxSize("2 MiB")` or `WithMaxSize(2 * size.MiB)` for unit-based
  limits. Use `WithMaxBytes` for an integer byte count.
- `FetchBytes` closes the stream and discards partial data on failure.
  Supply `WithSHA256` with a trusted digest. Stage streamed output until
  verification succeeds; a mismatch can arrive after the last byte.
  For streaming, close `Result.Content` and check the read error through EOF
  before trusting a digest. Use `commonerrors.Any(err, fetch.ErrTooLarge)`
  or `commonerrors.Any(err, fetch.ErrDigest)` to distinguish policy failures.

References: [Fetch guide](https://github.com/ARM-software/golang-utils/tree/master/utils/fetch)
and [filesystem examples](https://github.com/ARM-software/golang-utils/blob/master/utils/fetch/fs/fs_test.go).
