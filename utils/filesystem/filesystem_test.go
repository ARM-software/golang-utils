// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package filesystem

import (
	"context"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/go-faker/faker/v4"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
)

func TestConvertFileSystemError(t *testing.T) {
	errortest.AssertError(t, ConvertFileSystemError(errors.New("write /tmp/dot-env932398628/.env.896898355: bad file descriptor")), commonerrors.ErrConflict, commonerrors.ErrCondition)
	errortest.AssertError(t, ConvertFileSystemError(fmt.Errorf("write %v: bad file descriptor", faker.Sentence())), commonerrors.ErrConflict, commonerrors.ErrCondition)
	errortest.AssertError(t, ConvertFileSystemError(nil), nil)
	errortest.AssertError(t, ConvertFileSystemError(context.Canceled), commonerrors.ErrCancelled)
}

func TestConvertFileSystemIOErrors(t *testing.T) {
	require.ErrorIs(t, ConvertFileSystemError(io.EOF), io.EOF)
	for _, test := range []struct {
		input error
		want  error
	}{
		{io.ErrClosedPipe, commonerrors.ErrConflict},
		{io.ErrNoProgress, commonerrors.ErrUnexpected},
		{io.ErrShortBuffer, commonerrors.ErrInvalid},
		{io.ErrShortWrite, commonerrors.ErrUnexpected},
		{io.ErrUnexpectedEOF, commonerrors.ErrEOF},
	} {
		t.Run(test.input.Error(), func(t *testing.T) {
			err := ConvertFileSystemError(test.input)
			errortest.RequireError(t, err, test.want)
			require.ErrorContains(t, err, test.input.Error())
		})
	}
}
