---
name: golang-utils-git
description: Use utils/git for repository access, bounded clones, authentication, branch and tag resolution and repeatable local Git tests.
metadata:
  scope: repo
  references: >-
    [Git helpers](https://github.com/ARM-software/golang-utils/tree/master/utils/git)
    and [go-git](https://pkg.go.dev/github.com/go-git/go-git/v5).
---

# Choose the smallest Git operation

Use `utils/git` instead of parsing shell output. For the current revision
of an existing checkout, use `git.LocalRevision(ctx, directory)`. For an
explicit access check use `CheckAccess`; avoid doubling network traffic by
checking access before every clone.

```go
cfg := git.NewGitActionConfig(repositoryURL)
return git.CloneWithLimits(ctx, destination, git.DefaultLimits(), &cfg)
```

Choose a fresh destination. Inspect the limit fields and the repository's
expected size before raising them. `NoLimits` is an explicit decision. For
path filtering inspect `CloneObject.CloneWithOptions` and its branch and
transport constraints rather than assuming it handles arbitrary revisions.

For repeatability, use `CloneObject.ResolveReference` on the completed clone
and retain the commit ID. Short names can match both tags and branches;
qualify the reference when that distinction matters. A shallow clone may
not contain an older commit.

For GitHub over HTTPS, use `cfg, err := cfg.WithGitHubAuthentication(token)`
and check the error. The returned copy replaces SSH and basic credentials.
For a single file use `fetchgit.WithGitHubAuthentication(token)` with
`utils/fetch/git`. Use `GitActionConfig.ResolveAuth` and the SSH configuration helpers. Keep
credentials out of repository URLs and logs. Test with a temporary local
repository: move a branch, resolve an annotated tag, check the original
commit and exercise a missing reference. See `utils/git/revision_test.go`.

References: [Git helpers](https://github.com/ARM-software/golang-utils/tree/master/utils/git)
and [go-git](https://pkg.go.dev/github.com/go-git/go-git/v5).
