// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package fetch

import (
	"context"
	"errors"
	"io"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
	"github.com/ARM-software/golang-utils/utils/reflection"
	"github.com/ARM-software/golang-utils/utils/safeio"
)

// FetchBytes reads and closes a result. Backends should use Settings.Result to
// propagate constructor defaults. Raw streams also receive the common call limits.
func FetchBytes(ctx context.Context, f IFetcher, r IRequest, opts ...FetchOption) ([]byte, *Source, error) {
	if reflection.IsNilInterface(f) || reflection.IsNilInterface(r) {
		return nil, nil, commonerrors.UndefinedVariable("fetcher or request")
	}
	result, err := f.Fetch(ctx, r, opts...)
	if err != nil {
		return nil, nil, err
	}
	if result == nil || reflection.IsNilInterface(result.Content) {
		return nil, nil, commonerrors.UndefinedVariable("fetch content stream")
	}
	body, ok := result.Content.(*stream)
	if !ok {
		target := optionTarget{policy: defaultPolicy()}
		if err := target.apply(opts); err != nil {
			return nil, result.Source, commonerrors.Join(err, result.Content.Close())
		}
		body = target.wrap(ctx, result.Content)
	}
	data, err := safeio.ReadAll(ctx, body)
	// An empty file is valid only after the stream has verified EOF.
	switch {
	case body.done == io.EOF && commonerrors.Any(err, commonerrors.ErrEmpty):
		err = nil
	case body.done != nil && body.done != io.EOF && !errors.Is(err, body.done):
		// Check containment in this direction only: the original read error
		// may wrap safeio's classification and still need to be retained.
		err = commonerrors.Join(err, body.done)
	}
	if err != nil {
		if ctxErr := parallelisation.DetermineContextError(ctx); ctxErr != nil && commonerrors.None(err, ctxErr) {
			err = commonerrors.Join(err, ctxErr)
		}
	}
	if err = commonerrors.Join(err, body.Close()); err != nil {
		return nil, result.Source, err
	}
	return data, result.Source, nil
}
