// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package commonerrors

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/go-faker/faker/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"
)

func TestAny(t *testing.T) {
	assert.True(t, Any(ErrNotImplemented, ErrInvalid, ErrNotImplemented, ErrUnknown))
	assert.False(t, Any(ErrNotImplemented, ErrInvalid, ErrUnknown))
	assert.True(t, Any(ErrNotImplemented, nil, ErrNotImplemented))
	assert.True(t, Any(nil, nil, ErrNotImplemented))
	assert.False(t, Any(ErrNotImplemented, nil, ErrInvalid, ErrUnknown))
	assert.False(t, Any(nil, ErrInvalid, ErrUnknown))
	assert.True(t, Any(fmt.Errorf("an error %w", ErrNotImplemented), ErrInvalid, ErrNotImplemented, ErrUnknown))
	assert.False(t, Any(fmt.Errorf("an error %w", ErrNotImplemented), ErrInvalid, ErrUnknown))
	assert.True(t, Any(WrapError(ErrUnexpected, WrapError(ErrNotFound, WrapError(ErrFailed, errors.New(faker.Sentence()), "failure!!!"), faker.Sentence()), faker.Sentence()), ErrFailed))
	assert.False(t, Any(WrapError(ErrUnexpected, WrapError(ErrNotFound, WrapError(ErrFailed, errors.New(faker.Sentence()), "failure!!!"), faker.Sentence()), faker.Sentence()), ErrUnexpected, ErrNotFound))
}

func TestNone(t *testing.T) {
	assert.False(t, None(ErrNotImplemented, ErrInvalid, ErrNotImplemented, ErrUnknown))
	assert.False(t, None(ErrNotImplemented, nil, ErrInvalid, ErrNotImplemented, ErrUnknown))
	assert.True(t, None(ErrNotImplemented, ErrInvalid, ErrUnknown))
	assert.True(t, None(ErrNotImplemented, nil, ErrInvalid, ErrUnknown))
	assert.True(t, None(nil, ErrInvalid, ErrUnknown))
	assert.False(t, None(nil, nil, ErrInvalid, ErrNotImplemented, ErrUnknown))
	assert.False(t, None(fmt.Errorf("an error %w", ErrNotImplemented), ErrInvalid, ErrNotImplemented, ErrUnknown))
	assert.True(t, None(fmt.Errorf("an error %w", ErrNotImplemented), ErrInvalid, ErrUnknown))
	assert.False(t, None(WrapError(ErrUnexpected, WrapError(ErrNotFound, WrapError(ErrFailed, errors.New(faker.Sentence()), "failure!!!"), faker.Sentence()), faker.Sentence()), ErrFailed, ErrUnauthorised))
}

func TestCorrespondTo(t *testing.T) {
	assert.False(t, CorrespondTo(nil))
	assert.False(t, CorrespondTo(nil, faker.Sentence()))
	assert.False(t, CorrespondTo(ErrNotImplemented, ErrInvalid.Error(), ErrUnknown.Error()))
	assert.True(t, CorrespondTo(ErrNotImplemented, ErrInvalid.Error(), ErrNotImplemented.Error()))
	assert.True(t, CorrespondTo(fmt.Errorf("%v %w", faker.Sentence(), ErrUndefined), ErrUndefined.Error()))
	assert.True(t, CorrespondTo(fmt.Errorf("%v %v", faker.Sentence(), strings.ToUpper(ErrUndefined.Error())), strings.ToLower(ErrUndefined.Error())))
}

func TestIgnoreCorrespondTo(t *testing.T) {
	assert.NoError(t, IgnoreCorrespondTo(errors.New("test"), "test"))
	assert.NoError(t, IgnoreCorrespondTo(errors.New("test 123"), "test"))
	assert.Error(t, IgnoreCorrespondTo(errors.New("test 123"), "abc", "def", faker.Word()))
	assert.NoError(t, IgnoreCorrespondTo(ErrCondition, "condition"))
}

func TestJoin(t *testing.T) {
	first, second := errors.New("read failed"), errors.New("read failed")
	base := Join(first, ErrCancelled)
	joined := Join(base, nil, first, second, ErrConflict)
	assert.EqualError(t, joined, "read failed: "+ErrCancelled.Error()+": conflict")
	assert.ErrorIs(t, joined, first)
	assert.ErrorIs(t, joined, second)
	assert.False(t, errors.Is(base, ErrConflict))
	assert.True(t, Any(Join(ErrFailed, ErrMarshalling, ErrCancelled), ErrFailed))
	assert.True(t, Any(Join(ErrFailed, ErrMarshalling, ErrCancelled), ErrCancelled))
	assert.False(t, Any(Join(ErrFailed, ErrMarshalling, nil, ErrCancelled), nil))
	assert.True(t, IsWarning(Join(ErrFailed, ErrMarshalling, NewWarningMessage("%s", faker.Sentence()), ErrCancelled)))
	require.NoError(t, Join(nil, nil, nil))
}

func TestContextErrorConversion(t *testing.T) {
	defer goleak.VerifyNone(t)
	task := func(ctx context.Context) {
		for {
			select {
			case <-ctx.Done():
				fmt.Println("Asked to stop:", ctx.Err())
				return
			default:
				time.Sleep(time.Second * 1)
			}
		}
	}
	ctx := context.Background()
	cancelCtx, cancelFunc := context.WithCancel(ctx)
	go task(cancelCtx)
	time.Sleep(time.Second * 3)
	cancelFunc()
	time.Sleep(time.Second * 1)
	err := ConvertContextError(cancelCtx.Err())
	require.NotNil(t, err)
	assert.True(t, Any(err, ErrTimeout, ErrCancelled))
}

func TestIsCommonError(t *testing.T) {
	commonErrors := []error{
		ErrNotImplemented,
		ErrNoExtension,
		ErrNoLogger,
		ErrNoLoggerSource,
		ErrNoLogSource,
		ErrUndefined,
		ErrInvalidDestination,
		ErrTimeout,
		ErrLocked,
		ErrStaleLock,
		ErrExists,
		ErrNotFound,
		ErrUnsupported,
		ErrUnavailable,
		ErrWrongUser,
		ErrUnauthorised,
		ErrUnknown,
		ErrInvalid,
		ErrConflict,
		ErrMarshalling,
		ErrCancelled,
		ErrEmpty,
		ErrUnexpected,
		ErrTooLarge,
		ErrForbidden,
		ErrCondition,
		ErrEOF,
		ErrMalicious,
		ErrWarning,
		ErrOutOfRange,
		ErrFailed,
	}
	for i := range commonErrors {
		assert.True(t, IsCommonError(commonErrors[i]))
		is, rawError := RetrieveCommonError(commonErrors[i])
		assert.True(t, is)
		assert.ErrorIs(t, rawError, commonErrors[i])
		assert.True(t, Any(rawError, commonErrors[i]))
	}

	assert.False(t, IsCommonError(errors.New(faker.Sentence())))
}

func TestRetrieveCommonError(t *testing.T) {
	is, rawError := RetrieveCommonError(nil)
	assert.True(t, is)
	assert.True(t, Any(rawError, nil))

	is, rawError = RetrieveCommonError(errors.New("        "))
	assert.True(t, is)
	assert.True(t, Any(rawError, nil))

	is, rawError = RetrieveCommonError(ErrUndefined)
	assert.True(t, is)
	assert.ErrorIs(t, rawError, ErrUndefined)
	assert.True(t, Any(rawError, ErrUndefined))

	is, rawError = RetrieveCommonError(fmt.Errorf("%w: %v", ErrInvalid, faker.Sentence()))
	assert.True(t, is)
	assert.ErrorIs(t, rawError, ErrInvalid)
	assert.True(t, Any(rawError, ErrInvalid))

	is, rawError = RetrieveCommonError(fmt.Errorf("%v: %v", ErrCondition.Error(), faker.Sentence()))
	assert.True(t, is)
	assert.ErrorIs(t, rawError, ErrCondition)
	assert.True(t, Any(rawError, ErrCondition))

	is, rawError = RetrieveCommonError(errors.New(faker.Sentence()))
	assert.False(t, is)
	assert.ErrorIs(t, rawError, ErrUnknown)
}

func TestIsWarning(t *testing.T) {
	assert.True(t, IsWarning(ErrWarning))
	assert.True(t, IsWarning(NewWarningMessage("%s", faker.Sentence())))
	assert.False(t, IsWarning(ErrUnexpected))
	assert.False(t, IsWarning(nil))
	assert.True(t, IsWarning(fmt.Errorf("%w: i am a warning", ErrWarning)))
	assert.True(t, IsWarning(fmt.Errorf("%w: i am a warning too: %v", ErrWarning, ErrUnknown)))
}

func TestIsFailure(t *testing.T) {
	assert.True(t, IsFailure(ErrFailed))
	assert.False(t, IsFailure(ErrUnexpected))
	assert.True(t, IsFailure(MarkAsFailure(ErrUnexpected)))
	assert.True(t, Any(MarkAsFailure(ErrUnexpected), ErrUnexpected))
	assert.True(t, Any(MarkAsFailure(ErrUnexpected), ErrFailed))
	assert.False(t, IsFailure(nil))
	assert.True(t, IsFailure(NewFailure("i am a failure and I know it")))
	assert.True(t, IsFailure(fmt.Errorf("%w: i am a failure", ErrFailed)))
	assert.True(t, IsFailure(fmt.Errorf("%w: i am a failure too: %v", ErrFailed, ErrUnknown)))
	assert.True(t, IsFailure(fmt.Errorf("%v: %w", ErrFailed, ErrUnknown)))
	assert.True(t, IsFailure(fmt.Errorf("%v: %w: i am a failure too too", ErrFailed, ErrUnknown)))
}

func TestNewWarning(t *testing.T) {
	testErr := fmt.Errorf("%w: i am a test error", ErrUnexpected)

	t.Run("Normal", func(t *testing.T) {
		ok, err := NewWarning(testErr)
		assert.True(t, ok)
		assert.Equal(t, fmt.Errorf("%v%w", warningStrPrepend, testErr), err)
	})

	t.Run("Nil", func(t *testing.T) {
		ok, err := NewWarning(nil)
		assert.False(t, ok)
		assert.Nil(t, err)
	})

	t.Run("Not commonerror", func(t *testing.T) {
		fakeError := errors.New(faker.Word())
		ok, err := NewWarning(fakeError)
		assert.False(t, ok)
		assert.Equal(t, fakeError, err)
	})

	t.Run("Warning on a warning", func(t *testing.T) {
		ok, err := NewWarning(testErr)
		assert.True(t, ok)
		ok, err = NewWarning(err)
		assert.True(t, ok)
		assert.Equal(t, fmt.Errorf("%v%w", warningStrPrepend, testErr), err)
	})
}

func TestParseWarning(t *testing.T) {
	t.Run("Normal", func(t *testing.T) {
		testErr := fmt.Errorf("%w: i am a test error", ErrUnexpected)
		ok, errWarning := NewWarning(testErr)
		require.True(t, ok)
		require.True(t, IsWarning(errWarning))
		ok, err := ParseWarning(errWarning)
		assert.True(t, ok)
		assert.Equal(t, testErr, err)
	})

	t.Run("Nil", func(t *testing.T) {
		ok, err := ParseWarning(nil)
		assert.False(t, ok)
		assert.Nil(t, err)
	})

	t.Run("Not Warning", func(t *testing.T) {
		testErr := fmt.Errorf("%w: i am a test error", ErrUnexpected)
		ok, err := ParseWarning(testErr)
		assert.False(t, ok)
		assert.Nil(t, err)
	})
}

func TestIgnore(t *testing.T) {
	assert.Equal(t, nil, Ignore(ErrNotImplemented, ErrInvalid, ErrNotImplemented, ErrUnknown))
	assert.Equal(t, ErrNotImplemented, Ignore(ErrNotImplemented, ErrInvalid, ErrUnknown))
	assert.Equal(t, nil, Ignore(ErrNotImplemented, nil, ErrNotImplemented))
	assert.Equal(t, nil, Ignore(nil, nil, ErrNotImplemented))
	assert.Equal(t, ErrNotImplemented, Ignore(ErrNotImplemented, nil, ErrInvalid, ErrUnknown))
	assert.Equal(t, nil, Ignore(nil, ErrInvalid, ErrUnknown))
	assert.Equal(t, nil, Ignore(fmt.Errorf("an error %w", ErrNotImplemented), ErrInvalid, ErrNotImplemented, ErrUnknown))
	assert.Equal(t, fmt.Errorf("an error %w", ErrNotImplemented), Ignore(fmt.Errorf("an error %w", ErrNotImplemented), ErrInvalid, ErrUnknown))
}

func TestErrorRelatesTo(t *testing.T) {
	assert.True(t, RelatesTo(fmt.Errorf("%w: %v", ErrInvalid, faker.Sentence()).Error(), ErrInvalid))
	assert.True(t, RelatesTo(fmt.Errorf("%w: %v", ErrInvalid, faker.Sentence()).Error(), ErrInvalid, ErrCondition))
	assert.False(t, RelatesTo(fmt.Errorf("%w: %v", ErrUnauthorised, faker.Sentence()).Error(), ErrInvalid))
	assert.False(t, RelatesTo(fmt.Errorf("%w: %v", ErrUnauthorised, faker.Sentence()).Error(), ErrInvalid, ErrCondition))
	assert.True(t, RelatesTo(fmt.Sprint(fmt.Errorf("%w: %v", ErrInvalid, faker.Sentence())), ErrInvalid))
	assert.True(t, RelatesTo(fmt.Sprint(fmt.Errorf("%w: %v", ErrInvalid, faker.Sentence())), ErrInvalid, ErrCondition))
	assert.False(t, RelatesTo(fmt.Sprint(fmt.Errorf("%w: %v", ErrUnauthorised, faker.Sentence())), ErrInvalid))
	assert.False(t, RelatesTo(fmt.Sprint(fmt.Errorf("%w: %v", ErrUnauthorised, faker.Sentence())), ErrInvalid, ErrCondition))
	assert.True(t, RelatesTo(fmt.Sprintf("%v: %v", ErrInvalid.Error(), faker.Sentence()), ErrInvalid))
	assert.True(t, RelatesTo(fmt.Sprintf("%v: %v", ErrInvalid.Error(), faker.Sentence()), ErrInvalid, ErrCondition))
	assert.False(t, RelatesTo(fmt.Sprintf("%v: %v", ErrUnauthorised.Error(), faker.Sentence()), ErrInvalid))
	assert.False(t, RelatesTo(fmt.Sprintf("%v: %v", ErrUnauthorised.Error(), faker.Sentence()), ErrInvalid, ErrCondition))
}

func TestWrapError(t *testing.T) {
	assert.True(t, Any(WrapError(ErrUndefined, nil, faker.Sentence()), ErrUndefined))
	assert.True(t, Any(WrapError(ErrUndefined, ErrNotFound, faker.Sentence()), ErrUndefined))
	assert.True(t, Any(WrapError(nil, ErrNotFound, faker.Sentence()), ErrUnknown))
	assert.True(t, Any(WrapError(ErrUndefined, context.DeadlineExceeded, faker.Sentence()), ErrTimeout))
	assert.True(t, Any(WrapError(ErrUndefined, context.Canceled, faker.Sentence()), ErrCancelled))
	assert.True(t, Any(WrapError(ErrUndefined, ErrTimeout, faker.Sentence()), ErrTimeout))
	assert.True(t, Any(WrapError(ErrUndefined, ErrCancelled, faker.Sentence()), ErrCancelled))
	assert.True(t, Any(WrapErrorf(context.DeadlineExceeded, nil, "%s", faker.Sentence()), ErrTimeout))
	assert.True(t, Any(WrapError(context.Canceled, ErrConflict, faker.Sentence()), ErrCancelled))
	assert.True(t, Any(WrapErrorf(context.DeadlineExceeded, nil, "%v this is a test %v", faker.Name(), faker.Word()), ErrTimeout))
	assert.True(t, Any(Newf(context.DeadlineExceeded, "%v this is a test %v", faker.Name(), faker.Word()), ErrTimeout))
	assert.True(t, Any(WrapIfNotCommonError(context.Canceled, ErrConflict, faker.Sentence()), ErrCancelled))
	assert.True(t, Any(WrapIfNotCommonError(ErrUndefined, ErrConflict, faker.Sentence()), ErrConflict))
	assert.True(t, Any(WrapIfNotCommonErrorf(ErrUndefined, ErrConflict, "%s", faker.Sentence()), ErrConflict))
	assert.True(t, Any(WrapIfNotCommonError(ErrUndefined, errors.New(faker.Sentence()), faker.Sentence()), ErrUndefined))
	assert.True(t, Any(WrapIfNotCommonErrorf(ErrUndefined, errors.New(faker.Sentence()), "%s", faker.Sentence()), ErrUndefined))
}

func TestDescribeCircumstance(t *testing.T) {
	tmpErr := errors.New(faker.Name())
	assert.False(t, IsCommonError(tmpErr))
	assert.True(t, Any(DescribeCircumstance(context.Canceled, faker.Sentence()), ErrCancelled))
	assert.True(t, Any(DescribeCircumstance(ErrConflict, faker.Sentence()), ErrConflict))
	assert.True(t, Any(DescribeCircumstance(New(ErrConflict, faker.Sentence()), faker.Sentence()), ErrConflict))
	assert.True(t, Any(DescribeCircumstance(errors.New(ErrConflict.Error()), faker.Sentence()), ErrConflict))
	assert.True(t, Any(DescribeCircumstance(tmpErr, faker.Sentence()), ErrUnexpected))
	assert.Equal(t, "conflict: some context: conflict: initial error", DescribeCircumstance(New(ErrConflict, "initial error"), "some context").Error())
	assert.True(t, Any(DescribeCircumstancef(context.Canceled, "%v", faker.Sentence()), ErrCancelled))
	assert.True(t, Any(DescribeCircumstancef(ErrConflict, "%v", faker.Sentence()), ErrConflict))
	assert.True(t, Any(DescribeCircumstancef(New(ErrConflict, faker.Sentence()), "%v", faker.Sentence()), ErrConflict))
	assert.True(t, Any(DescribeCircumstancef(errors.New(ErrConflict.Error()), "%v", faker.Sentence()), ErrConflict))
	assert.True(t, Any(DescribeCircumstancef(tmpErr, "%v", faker.Sentence()), ErrUnexpected))
	assert.True(t, Any(DescribeCircumstanceAndKeepType(context.Canceled, faker.Sentence()), ErrCancelled))
	assert.True(t, Any(DescribeCircumstanceAndKeepType(ErrConflict, faker.Sentence()), ErrConflict))
	assert.True(t, Any(DescribeCircumstanceAndKeepType(New(ErrConflict, faker.Sentence()), faker.Sentence()), ErrConflict))
	assert.True(t, Any(DescribeCircumstanceAndKeepType(errors.New(ErrConflict.Error()), faker.Sentence()), ErrConflict))
	assert.False(t, Any(DescribeCircumstanceAndKeepType(tmpErr, faker.Sentence()), ErrUnexpected))
	assert.ErrorIs(t, DescribeCircumstanceAndKeepType(tmpErr, faker.Sentence()), tmpErr)
	assert.True(t, Any(DescribeCircumstanceAndKeepTypef(context.Canceled, "%v", faker.Sentence()), ErrCancelled))
	assert.True(t, Any(DescribeCircumstanceAndKeepTypef(ErrConflict, "%v", faker.Sentence()), ErrConflict))
	assert.True(t, Any(DescribeCircumstanceAndKeepTypef(New(ErrConflict, faker.Sentence()), "%v", faker.Sentence()), ErrConflict))
	assert.True(t, Any(DescribeCircumstanceAndKeepTypef(errors.New(ErrConflict.Error()), "%v", faker.Sentence()), ErrConflict))
	assert.False(t, Any(DescribeCircumstanceAndKeepTypef(tmpErr, "%v", faker.Sentence()), ErrUnexpected))
	assert.ErrorIs(t, DescribeCircumstanceAndKeepTypef(tmpErr, "%v", faker.Sentence()), tmpErr)

}

func TestString(t *testing.T) {
	assert.Equal(t, "unknown", New(nil, "").Error())
	assert.Equal(t, "unknown", Newf(nil, "").Error())
	assert.Equal(t, "unknown", WrapError(nil, nil, "").Error())
	assert.Equal(t, "unknown", WrapErrorf(nil, nil, "").Error())
	assert.Equal(t, "unsupported", New(ErrUnsupported, "").Error())
	assert.Equal(t, "unsupported", Newf(ErrUnsupported, "").Error())
	assert.Equal(t, "unsupported", WrapError(ErrUnsupported, nil, "").Error())
	assert.Equal(t, "unsupported", WrapErrorf(ErrUnsupported, nil, "").Error())
	assert.Equal(t, "unsupported: test", New(ErrUnsupported, "test").Error())
	assert.Equal(t, "unknown: test", New(nil, "test").Error())
	assert.Equal(t, "unsupported: test 56", Newf(ErrUnsupported, "test %v", 56).Error())
	assert.Equal(t, "unsupported: test", WrapError(ErrUnsupported, nil, "test").Error())
	assert.Equal(t, "unsupported: not found", WrapError(ErrUnsupported, ErrNotFound, "").Error())
	assert.Equal(t, "unknown: test: unsupported", WrapError(nil, ErrUnsupported, "test").Error())
	assert.Equal(t, "unsupported: test 56: not found", WrapErrorf(ErrUnsupported, ErrNotFound, "test %v", 56).Error())
	assert.Equal(t, "unsupported: test", WrapError(ErrUnsupported, Newf(ErrUnsupported, "test"), "").Error())
}

func TestErrFromContext(t *testing.T) {
	for _, cause := range []error{ErrUnexpected, ErrConflict, ErrEOF, ErrForbidden, ErrCancelled, ErrInterrupted} {
		t.Run(fmt.Sprintf("%v (cancel)", cause.Error()), func(t *testing.T) {
			ctx, cancel := context.WithCancelCause(context.Background())
			require.NoError(t, ErrFromContext(ctx))
			cancel(cause)
			err := ErrFromContext(ctx)
			assert.True(t, Any(err, cause))
		})

		t.Run(fmt.Sprintf("%v (timeout)", cause.Error()), func(t *testing.T) {
			ctx, cancel := context.WithTimeoutCause(context.Background(), time.Nanosecond, cause)
			defer cancel()
			<-ctx.Done()
			err := ErrFromContext(ctx)
			assert.True(t, Any(err, cause))
		})
	}

	t.Run("nil cause (cancel)", func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(context.Background())
		require.NoError(t, ErrFromContext(ctx))
		cancel(nil)
		err := ErrFromContext(ctx)
		assert.True(t, Any(err, ErrCancelled))
	})

	t.Run("non-commonerror (cancel)", func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(context.Background())
		require.NoError(t, ErrFromContext(ctx))
		cancel(errors.New(faker.Sentence()))
		err := ErrFromContext(ctx)
		assert.True(t, Any(err, ErrCancelled))
	})

	t.Run("nil cause (timeout)", func(t *testing.T) {
		ctx, cancel := context.WithTimeoutCause(context.Background(), time.Nanosecond, nil)
		defer cancel()
		<-ctx.Done()
		err := ErrFromContext(ctx)
		assert.True(t, Any(err, ErrTimeout))
	})

	t.Run("non-commonerror (timeout)", func(t *testing.T) {
		ctx, cancel := context.WithTimeoutCause(context.Background(), time.Nanosecond, errors.New(faker.Sentence()))
		defer cancel()
		<-ctx.Done()
		err := ErrFromContext(ctx)
		assert.True(t, Any(err, ErrTimeout))
	})
}
