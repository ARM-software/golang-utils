// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package fetch

import (
	"bytes"
	"context"
	"crypto/sha256"
	"hash"
	"io"

	"github.com/ARM-software/golang-utils/utils/safecast"
	"github.com/ARM-software/golang-utils/utils/safeio"
)

type stream struct {
	io.Closer
	reader io.Reader
	policy
	h    hash.Hash
	done error
}

func (p policy) wrap(ctx context.Context, r io.ReadCloser) *stream {
	s := &stream{Closer: r, reader: safeio.NewContextualReader(ctx, r), policy: p}
	if len(p.digest) > 0 {
		s.h = sha256.New()
	}
	return s
}

func (s *stream) Read(b []byte) (int, error) {
	if s.done != nil {
		return 0, s.done
	}
	// Probe one byte beyond the limit, including when the last read filled it exactly.
	if safecast.ToInt64(len(b)) > s.limit {
		b = b[:s.limit+1]
	}
	n, err := s.reader.Read(b)
	read := safecast.ToInt64(n)
	if read > s.limit {
		s.done = ErrTooLarge
		return safecast.ToInt(s.limit), s.done
	}
	s.limit -= read
	if s.h != nil {
		_, _ = s.h.Write(b[:n])
		if err == io.EOF && !bytes.Equal(s.h.Sum(nil), s.digest) {
			err = ErrDigest
		}
	}
	s.done = err
	return n, err
}
