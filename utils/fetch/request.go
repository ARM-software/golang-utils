// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package fetch

import (
	"io/fs"
	"net/url"
	"strings"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/reflection"
)

//go:generate go tool enumer -type=RequestKind -linecomment -text -json -yaml

// RequestKind identifies the backend that can handle a request. Zero is invalid.
type RequestKind uint8

const (
	RequestKindFile RequestKind = iota + 1 // file
	RequestKindURL                         // url
	RequestKindGit                         // git
)

// NewRequest builds and validates a request when the kind is known at runtime.
// Supply a path for file, an endpoint for url, or repository, revision and path
// for git. Prefer [File], [URL] or [Git] when the kind is known at compile time.
func NewRequest(kind RequestKind, args ...string) (IRequest, error) {
	var request IRequest
	switch kind {
	case RequestKindFile:
		if len(args) != 1 {
			return nil, commonerrors.New(commonerrors.ErrInvalid, "expected one filesystem path")
		}
		request = File(args[0])
	case RequestKindURL:
		if len(args) != 1 {
			return nil, commonerrors.New(commonerrors.ErrInvalid, "expected one HTTP(S) URL")
		}
		request = URL(args[0])
	case RequestKindGit:
		if len(args) != 3 {
			return nil, commonerrors.New(commonerrors.ErrInvalid, "expected Git repository, revision and path")
		}
		request = Git(args[0], args[1], args[2])
	default:
		return nil, commonerrors.New(commonerrors.ErrUnsupported, "unknown request kind")
	}
	if err := request.Validate(); err != nil {
		return nil, err
	}
	return request, nil
}

// RequestAs checks that a backend received its expected request type and validates it.
func RequestAs[T IRequest](request IRequest) (T, error) {
	var zero T
	if reflection.IsNilInterface(request) {
		return zero, commonerrors.UndefinedVariable("fetch request")
	}
	r, ok := request.(T)
	if !ok {
		return zero, commonerrors.Newf(commonerrors.ErrInvalid, "expected %T, got %T", zero, request)
	}
	if err := r.Validate(); err != nil {
		return zero, err
	}
	return r, nil
}

// FileRequest identifies a file relative to a filesystem root.
type FileRequest struct{ Path string }

// File selects a slash-separated path relative to the supplied filesystem.
func File(path string) *FileRequest { return &FileRequest{Path: path} }

// Kind returns [RequestKindFile].
func (*FileRequest) Kind() RequestKind { return RequestKindFile }

// Validate checks the relative file path.
func (r *FileRequest) Validate() error {
	if r == nil {
		return commonerrors.UndefinedVariable("file request")
	}
	return validatePath(r.Path)
}

// URLRequest identifies an HTTP(S) resource.
type URLRequest struct{ URL string }

// URL selects an HTTP(S) resource. Supply credentials through backend options.
func URL(url string) *URLRequest { return &URLRequest{URL: url} }

// Kind returns [RequestKindURL].
func (*URLRequest) Kind() RequestKind { return RequestKindURL }

// Validate requires an absolute HTTP(S) URL without embedded credentials.
func (r *URLRequest) Validate() error {
	if r == nil {
		return commonerrors.UndefinedVariable("URL request")
	}
	u, err := url.Parse(r.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || reflection.IsEmpty(u.Hostname()) || u.User != nil {
		return commonerrors.New(commonerrors.ErrInvalid, "expected an HTTP(S) URL without user information")
	}
	return nil
}

// GitRequest identifies a file in a repository at a particular revision.
type GitRequest struct{ Repository, Revision, Path string }

// Git selects a repository-relative file at a branch, tag or full commit ID.
func Git(repository, revision, path string) *GitRequest {
	return &GitRequest{Repository: repository, Revision: revision, Path: path}
}

// Kind returns [RequestKindGit].
func (*GitRequest) Kind() RequestKind { return RequestKindGit }

// Validate checks that the repository, revision and relative file path are set.
func (r *GitRequest) Validate() error {
	if r == nil {
		return commonerrors.UndefinedVariable("Git request")
	}
	if reflection.IsEmpty(r.Repository) {
		return commonerrors.New(commonerrors.ErrInvalid, "missing Git repository")
	}
	if reflection.IsEmpty(r.Revision) {
		return commonerrors.New(commonerrors.ErrInvalid, "missing Git revision")
	}
	return validatePath(r.Path)
}

func validatePath(path string) error {
	if !fs.ValidPath(path) || path == "." || strings.ContainsAny(path, "\\:\x00") {
		return commonerrors.New(commonerrors.ErrInvalid, "expected a relative file path with slash separators")
	}
	return nil
}
