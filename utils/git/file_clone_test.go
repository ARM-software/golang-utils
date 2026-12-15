// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package git

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/format/packfile"
	"github.com/go-git/go-git/v5/plumbing/format/pktline"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/protocol/packp"
	"github.com/go-git/go-git/v5/plumbing/protocol/packp/capability"
	"github.com/go-git/go-git/v5/plumbing/protocol/packp/sideband"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
	"github.com/ARM-software/golang-utils/utils/filesystem"
)

func TestCloneWithPathFilter(t *testing.T) {
	t.Parallel()

	t.Run("downloads only selected blobs from the requested branch", func(t *testing.T) {
		fixture := newFileCloneFixture(t)
		var progress bytes.Buffer
		cfg := &GitActionConfig{URL: fixture.url, Reference: "master"}
		options := WithPathFilter("", "docs/**/lesson.md", "docs/overview.md")
		options.Progress = &progress
		checkout := filepath.Join(t.TempDir(), "checkout")

		clone := NewCloneObject()
		require.NoError(t, clone.CloneWithOptions(t.Context(), checkout, cfg, options))

		revision, err := clone.ResolveReference(t.Context(), "HEAD")
		require.NoError(t, err)
		assert.Equal(t, fixture.commit.String(), revision)
		assert.Contains(t, progress.String(), "sending pack")
		cloned, err := git.PlainOpen(checkout)
		require.NoError(t, err)
		assert.ErrorIs(t, cloned.Storer.HasEncodedObject(fixture.asset), plumbing.ErrObjectNotFound)
		assert.ErrorIs(t, cloned.Storer.HasEncodedObject(fixture.olderCommit), plumbing.ErrObjectNotFound)
		assert.NoFileExists(t, filepath.Join(checkout, "docs", "image.svg"))
		for _, name := range []string{"overview.md", "examples/lesson.md"} {
			body, err := filesystem.ReadFile(filepath.Join(checkout, "docs", filepath.FromSlash(name)))
			require.NoError(t, err)
			assert.Equal(t, "lesson text\n", string(body))
		}
		worktree, err := cloned.Worktree()
		require.NoError(t, err)
		status, err := worktree.Status()
		require.NoError(t, err)
		assert.True(t, status.IsClean(), "%v", status)
	})

	t.Run("rejects an invalid glob before cloning", func(t *testing.T) {
		cfg := NewGitActionConfig("https://example.invalid/repository")
		options := WithPathFilter("docs/**", "docs/**/[")
		checkout := filepath.Join(t.TempDir(), "checkout")

		err := NewCloneObject().CloneWithOptions(t.Context(), checkout, &cfg, options)

		errortest.RequireError(t, err, commonerrors.ErrInvalid)
		assert.ErrorContains(t, err, "docs/**/[")
		assert.NoDirExists(t, checkout)
	})

	t.Run("cleans up an empty selection", func(t *testing.T) {
		fixture := newFileCloneFixture(t)
		cfg := &GitActionConfig{URL: fixture.url, Reference: "refs/heads/master"}
		options := WithPathFilter("other/**")
		checkout := filepath.Join(t.TempDir(), "checkout")

		err := NewCloneObject().CloneWithOptions(t.Context(), checkout, cfg, options)

		errortest.RequireError(t, err, commonerrors.ErrNotFound)
		assert.NoDirExists(t, checkout)
	})

	t.Run("preserves an existing destination", func(t *testing.T) {
		fixture := newFileCloneFixture(t)
		cfg := &GitActionConfig{URL: fixture.url, Reference: "master"}
		options := WithPathFilter("**")
		checkout := t.TempDir()
		original := filepath.Join(checkout, "original.txt")
		require.NoError(t, filesystem.WriteFile(original, []byte("keep"), 0o600))

		err := NewCloneObject().CloneWithOptions(t.Context(), checkout, cfg, options)

		errortest.RequireError(t, err, commonerrors.ErrExists)
		body, err := filesystem.ReadFile(original)
		require.NoError(t, err)
		assert.Equal(t, "keep", string(body))
	})
}

type fileCloneFixture struct {
	url         string
	commit      plumbing.Hash
	olderCommit plumbing.Hash
	asset       plumbing.Hash
}

func newFileCloneFixture(t *testing.T) (fixture fileCloneFixture) {
	t.Helper()

	parent := newRevisionFixture(t)
	worktree, err := parent.repo.Worktree()
	require.NoError(t, err)
	docs := filepath.Join(parent.directory, "docs")
	require.NoError(t, filesystem.MkDir(filepath.Join(docs, "examples")))
	for _, name := range []string{"overview.md", "examples/lesson.md"} {
		require.NoError(t, filesystem.WriteFile(filepath.Join(docs, filepath.FromSlash(name)), []byte("lesson text\n"), 0o600))
	}
	require.NoError(t, filesystem.WriteFile(filepath.Join(docs, "image.svg"), []byte("unneeded image"), 0o600))
	_, err = worktree.Add("docs")
	require.NoError(t, err)
	commitHash, err := worktree.Commit("Selected files", &git.CommitOptions{
		Author: &object.Signature{Name: "Clone Test", Email: "clone@example.invalid", When: time.Unix(2, 0)},
	})
	require.NoError(t, err)
	commit, err := parent.repo.CommitObject(commitHash)
	require.NoError(t, err)
	asset, err := commit.File("docs/image.svg")
	require.NoError(t, err)
	doc, err := commit.File("docs/overview.md")
	require.NoError(t, err)

	server := serveFileClone(t, parent.repo, commit, parent.headCommit, doc.Hash)
	t.Cleanup(server.Close)
	return fileCloneFixture{url: server.URL, commit: commitHash, olderCommit: parent.headCommit, asset: asset.Hash}
}

func serveFileClone(t *testing.T, repo *git.Repository, commit *object.Commit, defaultBranch, blob plumbing.Hash) (server *httptest.Server) {
	t.Helper()

	tree, err := commit.Tree()
	require.NoError(t, err)
	walker := object.NewTreeWalker(tree, true, nil)
	defer walker.Close()
	metadata := []plumbing.Hash{commit.Hash, tree.Hash}
	for {
		_, entry, err := walker.Next()
		if err == io.EOF {
			break
		}
		require.NoError(t, err)
		if entry.Mode == filemode.Dir {
			metadata = append(metadata, entry.Hash)
		}
	}

	refs := packp.NewAdvRefs()
	refs.Prefix = [][]byte{[]byte("# service=git-upload-pack"), pktline.Flush}
	refs.Head = &defaultBranch
	refs.References["refs/heads/main"] = defaultBranch
	refs.References["refs/heads/master"] = commit.Hash
	for _, cap := range []capability.Capability{capability.Filter, capability.Shallow, capability.Sideband64k} {
		require.NoError(t, refs.Capabilities.Set(cap))
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /info/refs", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/x-git-upload-pack-advertisement")
		assert.NoError(t, refs.Encode(w))
	})
	mux.HandleFunc("POST /git-upload-pack", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if !assert.NoError(t, err) {
			return
		}

		request := packp.NewUploadPackRequest()
		objects := []plumbing.Hash{blob}
		if bytes.Contains(body, []byte("filter blob:none\n")) {
			assert.Contains(t, string(body), "deepen 1\n")
			assert.Equal(t, []plumbing.Hash{commit.Hash}, fileCloneWants(t, body))
			request.Depth = packp.DepthCommits(1)
			objects = metadata
		} else {
			assert.Equal(t, objects, fileCloneWants(t, body))
		}

		w.Header().Set("Content-Type", "application/x-git-upload-pack-result")
		var packed bytes.Buffer
		_, err = packfile.NewEncoder(&packed, repo.Storer, false).Encode(objects, 0)
		if !assert.NoError(t, err) {
			return
		}
		if bytes.Contains(body, []byte("side-band-64k")) {
			var framed bytes.Buffer
			muxer := sideband.NewMuxer(sideband.Sideband64k, &framed)
			_, err = muxer.WriteChannel(sideband.ProgressMessage, []byte("sending pack\n"))
			assert.NoError(t, err)
			_, err = muxer.Write(packed.Bytes())
			assert.NoError(t, err)
			packed = framed
		}
		response := packp.NewUploadPackResponseWithPackfile(request, io.NopCloser(&packed))
		if !request.Depth.IsZero() {
			response.Shallows = []plumbing.Hash{commit.Hash}
		}
		assert.NoError(t, response.Encode(w))
	})
	return httptest.NewServer(mux)
}

func fileCloneWants(t *testing.T, body []byte) (hashes []plumbing.Hash) {
	t.Helper()

	scanner := pktline.NewScanner(bytes.NewReader(body))
	for scanner.Scan() {
		payload, found := strings.CutPrefix(string(scanner.Bytes()), "want ")
		if found {
			parts := strings.Fields(payload)
			if assert.NotEmpty(t, parts) {
				hashes = append(hashes, plumbing.NewHash(parts[0]))
			}
		}
	}
	assert.NoError(t, scanner.Err())
	return
}
