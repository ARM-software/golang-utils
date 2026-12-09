// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package config

import (
	"context"
	"errors"
	"testing"

	"github.com/go-faker/faker/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/commonerrors/errortest"
)

type secretStringer string

func (s secretStringer) String() string {
	return string(s)
}

type secretStringerFunc func() string

func (f secretStringerFunc) String() string {
	return f()
}

type secretTextValue string

func (s secretTextValue) MarshalText() ([]byte, error) {
	return []byte(string(s)), nil
}

type secretFailingTextValue struct {
	value string
}

func (secretFailingTextValue) MarshalText() ([]byte, error) {
	return nil, errors.New("boom")
}

type taggedSecretNestedConfig struct {
	Token   string `mapstructure:"token" secret:"true"`
	Visible string `mapstructure:"visible"`
}

func (c *taggedSecretNestedConfig) Validate() error {
	return nil
}

type taggedSecretConfig struct {
	Username string                   `mapstructure:"username"`
	Password string                   `mapstructure:"password" mask:"redact"`
	APIKey   string                   `mapstructure:"api_key" sensitive:"true"`
	Nested   taggedSecretNestedConfig `mapstructure:"nested"`
}

func (c *taggedSecretConfig) Validate() error {
	return nil
}

func TestSecretConverter(t *testing.T) {
	t.Run("string", func(t *testing.T) {
		input := faker.Word() + faker.Word()
		converted, err := SecretConverter.ConvertValue(context.Background(), input)
		require.NoError(t, err)
		assert.Equal(t, string([]rune(input)[0])+"*****"+string([]rune(input)[len([]rune(input))-1]), converted)
	})

	t.Run("stringer", func(t *testing.T) {
		converted, err := SecretConverter.ConvertValue(context.Background(), secretStringer("secret"))
		require.NoError(t, err)
		assert.Equal(t, "s*****t", converted)
	})

	t.Run("text marshaler", func(t *testing.T) {
		converted, err := SecretConverter.ConvertValue(context.Background(), secretTextValue("secret"))
		require.NoError(t, err)
		assert.Equal(t, "s*****t", converted)
	})

	t.Run("nil", func(t *testing.T) {
		converted, err := SecretConverter.ConvertValue(context.Background(), nil)
		require.NoError(t, err)
		assert.Equal(t, "", converted)
	})

	t.Run("empty", func(t *testing.T) {
		converted, err := SecretConverter.ConvertValue(context.Background(), "")
		require.NoError(t, err)
		assert.Equal(t, "", converted)
	})

	t.Run("marshal error", func(t *testing.T) {
		_, err := SecretConverter.ConvertValue(context.Background(), secretFailingTextValue{value: "secret"})
		require.Error(t, err)
		errortest.AssertError(t, err, commonerrors.ErrMarshalling)
		errortest.AssertErrorDescription(t, err, "boom")
	})
}

func TestNewSecretConverter(t *testing.T) {
	tests := []struct {
		name    string
		input   any
		options []RedactionOption
		want    string
	}{
		{name: "full by default", input: "café", want: "*****"},
		{name: "explicit full", input: "café", options: []RedactionOption{WithFullRedaction()}, want: "*****"},
		{name: "middle", input: "éab界", options: []RedactionOption{WithMiddleRedaction()}, want: "é*****界"},
		{name: "short middle", input: "é界", options: []RedactionOption{WithMiddleRedaction()}, want: "*****"},
		{name: "no redaction", input: 42, options: []RedactionOption{WithNoRedaction()}, want: "42"},
		{name: "hash replacement", input: "what do ya want for nothing?", options: []RedactionOption{WithHashReplacement([]byte("Jefe"))},
			want: "5bdcc146bf60754e6a042426089575c75a003f089d2739839dec58b964ec3843"},
		{name: "hash replacement without a key", input: "café", options: []RedactionOption{WithHashReplacement(nil)}, want: "*****"},
		{name: "visible first two", input: "é界abc", options: []RedactionOption{WithFirstRunesVisible(2)}, want: "é界*****"},
		{name: "visible last two", input: "abcé界", options: []RedactionOption{WithLastRunesVisible(2)}, want: "*****é界"},
		{name: "count would expose entire value", input: "é界", options: []RedactionOption{WithLastRunesVisible(2)}, want: "*****"},
		{name: "non-positive visible count", input: "café", options: []RedactionOption{WithFirstRunesVisible(-1)}, want: "*****"},
		{name: "empty input", input: nil, options: []RedactionOption{WithMiddleRedaction()}, want: ""},
		{name: "last option wins", input: "café", options: []RedactionOption{WithNoRedaction(), WithFullRedaction(), nil}, want: "*****"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := NewSecretConverter(test.options...).ConvertValue(t.Context(), test.input)
			require.NoError(t, err)
			assert.Equal(t, test.want, got)
		})
	}
}

func TestSecretHashReplacementHonoursCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	input := secretStringerFunc(func() string {
		cancel()
		return "secret"
	})

	result, err := NewSecretConverter(WithHashReplacement([]byte("test key"))).ConvertValue(ctx, input)
	errortest.AssertError(t, err, commonerrors.ErrCancelled)
	assert.Nil(t, result)
}

func TestFullSecretConverter(t *testing.T) {
	for _, input := range []any{"é", "two words", secretTextValue("credential")} {
		converted, err := FullSecretConverter.ConvertValue(t.Context(), input)
		require.NoError(t, err)
		assert.Equal(t, "*****", converted)
	}
	for _, input := range []any{nil, "", secretTextValue("")} {
		converted, err := FullSecretConverter.ConvertValue(t.Context(), input)
		require.NoError(t, err)
		assert.Empty(t, converted)
	}
}

func TestFieldTagSecretConverters(t *testing.T) {
	configValue := &taggedSecretConfig{
		Username: faker.Username(),
		Password: faker.Password(),
		APIKey:   faker.UUIDDigit(),
		Nested: taggedSecretNestedConfig{
			Token:   faker.UUIDHyphenated(),
			Visible: faker.Word(),
		},
	}

	t.Run("generic converter", func(t *testing.T) {
		defaults, err := DetermineConfigurationEnvironmentVariables("test", configValue, NewFieldTagSecretConverter(SensitiveFieldTagMask, SensitiveFieldTagSensitive))
		require.NoError(t, err)
		maskedPassword, err := SecretConverter.ConvertValue(context.Background(), configValue.Password)
		require.NoError(t, err)
		maskedAPIKey, err := SecretConverter.ConvertValue(context.Background(), configValue.APIKey)
		require.NoError(t, err)

		assert.Equal(t, configValue.Username, defaults["TEST_USERNAME"])
		assert.Equal(t, maskedPassword, defaults["TEST_PASSWORD"])
		assert.Equal(t, maskedAPIKey, defaults["TEST_API_KEY"])
		assert.Equal(t, configValue.Nested.Token, defaults["TEST_NESTED_TOKEN"])
		assert.Equal(t, configValue.Nested.Visible, defaults["TEST_NESTED_VISIBLE"])
	})

	t.Run("common converter", func(t *testing.T) {
		defaults, err := DetermineConfigurationEnvironmentVariables("test", configValue, CommonFieldTagSecretConverter)
		require.NoError(t, err)
		maskedPassword, err := SecretConverter.ConvertValue(context.Background(), configValue.Password)
		require.NoError(t, err)
		maskedAPIKey, err := SecretConverter.ConvertValue(context.Background(), configValue.APIKey)
		require.NoError(t, err)
		maskedToken, err := SecretConverter.ConvertValue(context.Background(), configValue.Nested.Token)
		require.NoError(t, err)

		assert.Equal(t, configValue.Username, defaults["TEST_USERNAME"])
		assert.Equal(t, maskedPassword, defaults["TEST_PASSWORD"])
		assert.Equal(t, maskedAPIKey, defaults["TEST_API_KEY"])
		assert.Equal(t, maskedToken, defaults["TEST_NESTED_TOKEN"])
		assert.Equal(t, configValue.Nested.Visible, defaults["TEST_NESTED_VISIBLE"])
	})
}

func TestFieldNameConverters(t *testing.T) {
	configValue := &taggedSecretConfig{
		Username: faker.Username(),
		Password: faker.Password(),
		APIKey:   faker.UUIDDigit(),
		Nested: taggedSecretNestedConfig{
			Token:   faker.UUIDHyphenated(),
			Visible: faker.Word(),
		},
	}

	t.Run("generic converter", func(t *testing.T) {
		defaults, err := DetermineConfigurationEnvironmentVariables("test", configValue, NewFieldNameConverter(func(fieldName string) bool {
			return fieldName == "Password" || fieldName == "APIKey"
		}, SecretConverter))
		require.NoError(t, err)
		maskedPassword, err := SecretConverter.ConvertValue(context.Background(), configValue.Password)
		require.NoError(t, err)
		maskedAPIKey, err := SecretConverter.ConvertValue(context.Background(), configValue.APIKey)
		require.NoError(t, err)

		assert.Equal(t, configValue.Username, defaults["TEST_USERNAME"])
		assert.Equal(t, maskedPassword, defaults["TEST_PASSWORD"])
		assert.Equal(t, maskedAPIKey, defaults["TEST_API_KEY"])
		assert.Equal(t, configValue.Nested.Token, defaults["TEST_NESTED_TOKEN"])
	})

	t.Run("secret converter", func(t *testing.T) {
		defaults, err := DetermineConfigurationEnvironmentVariables("test", configValue, NewFieldNameSecretConverter(func(fieldName string) bool {
			return fieldName == "Token"
		}))
		require.NoError(t, err)
		maskedToken, err := SecretConverter.ConvertValue(context.Background(), configValue.Nested.Token)
		require.NoError(t, err)

		assert.Equal(t, configValue.Password, defaults["TEST_PASSWORD"])
		assert.Equal(t, maskedToken, defaults["TEST_NESTED_TOKEN"])
		assert.Equal(t, configValue.Nested.Visible, defaults["TEST_NESTED_VISIBLE"])
	})
}
