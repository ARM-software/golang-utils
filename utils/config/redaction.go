// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"slices"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/reflection"
	"github.com/ARM-software/golang-utils/utils/value"
)

const secretMask = "*****"

// SecretConverter uses the original masking scheme, preserving the first and
// last rune even for short values. For new callers, use [NewSecretConverter].
var SecretConverter = NewSecretConverter(withMiddleRedaction(1))

// FullSecretConverter replaces non-empty values with a fixed mask.
var FullSecretConverter = NewSecretConverter()

type secretRedaction struct {
	mask func(string) string
}

// RedactionOption configures the masking scheme used by [NewSecretConverter].
type RedactionOption func(*secretRedaction)

// NewSecretConverter converts values to strings using [value.StringConverter]
// and applies full redaction by default. The last non-nil option wins. When
// masking is enabled, empty inputs and empty string results stay empty.
func NewSecretConverter(options ...RedactionOption) value.IValueConverter {
	config := secretRedaction{mask: maskFullSecret}
	collection.ForEach(options, func(option RedactionOption) {
		if option != nil {
			option(&config)
		}
	})
	if config.mask == nil {
		return value.StringConverter
	}

	return value.ValueConverterFunc(func(ctx context.Context, input any) (any, error) {
		if reflection.IsEmpty(input) {
			return "", nil
		}
		converted, err := value.StringConverter.ConvertValue(ctx, input)
		if err != nil {
			return nil, err
		}
		text := fmt.Sprint(converted)
		if text == "" {
			return "", nil
		}
		return config.mask(text), nil
	})
}

// WithFullRedaction replaces the entire value with a fixed mask.
func WithFullRedaction() RedactionOption {
	return withSecretMask(maskFullSecret)
}

// WithMiddleRedaction preserves the first and last Unicode code points. Values
// shorter than three code points are fully masked.
func WithMiddleRedaction() RedactionOption {
	return withMiddleRedaction(3)
}

// WithNoRedaction disables masking and uses [value.StringConverter] unchanged.
func WithNoRedaction() RedactionOption {
	return withSecretMask(nil)
}

// WithHashReplacement replaces each value with its hexadecimal HMAC-SHA-256
// digest. Use a strong, private key. Equal values produce equal digests with
// the same key. An empty key selects full redaction.
func WithHashReplacement(key []byte) RedactionOption {
	if len(key) == 0 {
		return WithFullRedaction()
	}
	key = slices.Clone(key)
	return withSecretMask(func(text string) string {
		digest := hmac.New(sha256.New, key)
		_, _ = digest.Write([]byte(text))
		return fmt.Sprintf("%x", digest.Sum(nil))
	})
}

// WithFirstRunesVisible preserves the first count Unicode code points. Values
// with at most count code points, or a non-positive count, use full redaction.
func WithFirstRunesVisible(count int) RedactionOption {
	return withSecretMask(func(text string) string {
		runes := []rune(text)
		if count <= 0 || len(runes) <= count {
			return secretMask
		}
		return fmt.Sprintf("%s%s", string(runes[:count]), secretMask)
	})
}

// WithLastRunesVisible preserves the last count Unicode code points. Values
// with at most count code points, or a non-positive count, use full redaction.
func WithLastRunesVisible(count int) RedactionOption {
	return withSecretMask(func(text string) string {
		runes := []rune(text)
		if count <= 0 || len(runes) <= count {
			return secretMask
		}
		return fmt.Sprintf("%s%s", secretMask, string(runes[len(runes)-count:]))
	})
}

func withMiddleRedaction(minimumLength int) RedactionOption {
	return withSecretMask(func(text string) string {
		runes := []rune(text)
		if len(runes) < minimumLength {
			return secretMask
		}
		first, _ := collection.First(runes)
		last, _ := collection.Last(runes)
		return fmt.Sprintf("%c%s%c", first, secretMask, last)
	})
}

func withSecretMask(mask func(string) string) RedactionOption {
	return func(config *secretRedaction) {
		config.mask = mask
	}
}

func maskFullSecret(string) string {
	return secretMask
}
