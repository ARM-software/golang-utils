// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package git

import (
	"io"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
)

var _ ICloneConfig = (*GitActionConfig)(nil)

// CloneOptions configures progress and optional path filtering for CloneWithOptions.
type CloneOptions struct {
	// Progress receives Git sideband progress when supported by the remote.
	Progress io.Writer

	pathGlobs []string
}

// WithPathFilter includes regular files that match any supplied glob. Use
// slash-separated paths relative to the repository root. A ** component
// matches across directories. With no non-empty globs, CloneWithOptions
// performs the ordinary clone.
func WithPathFilter(globs ...string) (options CloneOptions) {
	options.pathGlobs = collection.Filter(globs, func(glob string) bool { return glob != "" })
	return
}

func (o CloneOptions) validatePathGlobs() (err error) {
	for _, glob := range o.pathGlobs {
		if !doublestar.ValidatePattern(glob) {
			err = commonerrors.Newf(commonerrors.ErrInvalid, "invalid Git path glob %q", glob)
			return
		}
	}
	return
}

func (o CloneOptions) matchesPath(name string) bool {
	for _, glob := range o.pathGlobs {
		if doublestar.MatchUnvalidated(glob, name) {
			return true
		}
	}
	return false
}
