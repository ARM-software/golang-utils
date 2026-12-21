// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package fetch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"math/big"
	"regexp"
	"slices"
	"strings"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/reflection"
	"github.com/ARM-software/golang-utils/utils/safecast"
	"github.com/ARM-software/golang-utils/utils/units/size"
)

const DefaultMaxBytes int64 = 16 << 20

var (
	ErrTooLarge          = commonerrors.New(commonerrors.ErrTooLarge, "fetch: maximum content size exceeded")
	ErrDigest            = commonerrors.New(commonerrors.ErrInvalid, "fetch: SHA-256 digest mismatch")
	ErrUnsupportedOption = commonerrors.New(commonerrors.ErrUnsupported, "fetch: unsupported option")
)

type policy struct {
	limit  int64
	digest []byte
}

func defaultPolicy() policy { return policy{limit: DefaultMaxBytes} }

type optionTarget struct {
	policy
	backend any
}

// FetchOption configures a backend default or a single fetch. Use [Option]
// to define an option for a backend outside this module.
type FetchOption func(*optionTarget) error

func (target *optionTarget) apply(opts []FetchOption) error {
	for i, opt := range collection.Enumerate(opts) {
		if opt == nil {
			return commonerrors.Errorf(ErrUnsupportedOption, "option %d", i+1)
		}
		if err := opt(target); err != nil {
			return commonerrors.Errorf(err, "option %d", i+1)
		}
	}
	return nil
}

// WithOptions groups options for reuse. The group is applied in order at
// its position in the option list. An empty group has no effect.
func WithOptions(opts ...FetchOption) FetchOption {
	group := slices.Clone(opts)
	return func(target *optionTarget) error { return target.apply(group) }
}

// Option defines a backend option. T should be a backend-private value type.
// Only modify the supplied copy; do not mutate shared maps, pointers or slices.
func Option[T any](apply func(*T) error) FetchOption {
	return func(target *optionTarget) error {
		if apply == nil {
			return ErrUnsupportedOption
		}
		// FetchBytes only needs shared policy when wrapping a raw stream.
		if target.backend == nil {
			return nil
		}
		cfg, ok := target.backend.(*T)
		if !ok {
			return ErrUnsupportedOption
		}
		return apply(cfg)
	}
}

// WithMaxBytes sets the inclusive content limit. Zero permits only empty files.
func WithMaxBytes(n int64) FetchOption {
	return func(p *optionTarget) error {
		if n < 0 {
			return commonerrors.New(commonerrors.ErrOutOfRange, "negative fetch limit")
		}
		p.limit = n
		return nil
	}
}

// WithMaxSize sets the same inclusive limit as [WithMaxBytes]. Pass a byte
// count such as 2*size.MiB or a string such as "1.5 MB" or "512 KiB".
// The result must be a non-negative whole number of bytes that fits in int64.
func WithMaxSize[T int | int64 | float64 | string](limit T) FetchOption {
	var count *big.Rat
	switch n := any(limit).(type) {
	case int:
		return WithMaxBytes(safecast.ToInt64(n))
	case int64:
		return WithMaxBytes(n)
	case float64:
		count = new(big.Rat).SetFloat64(n)
	case string:
		var ok bool
		count, ok = parseByteCount(n)
		if !ok {
			return func(*optionTarget) error {
				return commonerrors.New(commonerrors.ErrInvalid, "expected a byte count or a size such as 2 MiB")
			}
		}
	}
	// A size limit must be exact: truncating or clamping would change the policy.
	if count == nil || !count.IsInt() || !count.Num().IsInt64() {
		return func(*optionTarget) error {
			return commonerrors.New(commonerrors.ErrOutOfRange, "expected a whole byte count within int64 range")
		}
	}
	return WithMaxBytes(count.Num().Int64())
}

// Match the entire input: a valid prefix must not silently set a different limit.
var sizePattern = regexp.MustCompile(`^([+-]?[0-9]+(?:\.[0-9]+)?)\s*([a-zA-Z]*)$`)

func parseByteCount(text string) (*big.Rat, bool) {
	parts := sizePattern.FindStringSubmatch(strings.TrimSpace(text))
	if parts == nil {
		return nil, false
	}
	unit, _, err := size.FindUnit(strings.ToUpper(parts[2]))
	if err != nil {
		return nil, false
	}
	count, ok := new(big.Rat).SetString(parts[1])
	if !ok {
		return nil, false
	}
	return count.Mul(count, new(big.Rat).SetFloat64(unit)), true
}

// WithSHA256 sets a trusted hexadecimal SHA-256 digest. An empty string clears it.
// The stream hashes bytes as they are read and reports [ErrDigest] instead of
// EOF on mismatch. Earlier reads can return data before verification completes.
func WithSHA256(expected string) FetchOption {
	return func(p *optionTarget) error {
		b, err := hex.DecodeString(expected)
		if err != nil || reflection.IsNotEmpty(expected) && len(b) != sha256.Size {
			return commonerrors.New(commonerrors.ErrInvalid, "expected a hexadecimal SHA-256 digest")
		}
		p.digest = b
		return nil
	}
}

// Settings holds a backend configuration and the shared stream policy.
type Settings[T any] struct {
	Backend T
	policy  policy
}

// NewSettings applies constructor options to the backend defaults, a 16 MiB
// limit and no digest. Later options override earlier ones.
func NewSettings[T any](defaults T, opts ...FetchOption) (*Settings[T], error) {
	base := &Settings[T]{Backend: defaults, policy: defaultPolicy()}
	return base.Apply(opts...)
}

// Apply returns a per-call copy. Later options override earlier ones.
func (s *Settings[T]) Apply(opts ...FetchOption) (*Settings[T], error) {
	next := *s
	target := optionTarget{policy: s.policy, backend: &next.Backend}
	if err := target.apply(opts); err != nil {
		return nil, err
	}
	next.policy = target.policy
	return &next, nil
}

// Result wraps a backend stream with cancellation, size and digest checks.
func (s *Settings[T]) Result(ctx context.Context, body io.ReadCloser, source *Source) *Result {
	return &Result{Content: s.policy.wrap(ctx, body), Source: source}
}
