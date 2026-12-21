// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// Package commonerrors defines typical errors which can happen.
package commonerrors

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/hashicorp/go-multierror"
)

// List of common errors used to qualify and categorise go errors
// Note: if adding error types to this list, ensure mapping functions (below) are also updated.
var (
	ErrNotImplemented     = errors.New("not implemented")
	ErrNoExtension        = errors.New("missing extension")
	ErrNoLogger           = errors.New("missing logger")
	ErrNoLoggerSource     = errors.New("missing logger source")
	ErrNoLogSource        = errors.New("missing log source")
	ErrUndefined          = errors.New("undefined")
	ErrInvalidDestination = errors.New("invalid destination")
	ErrTimeout            = errors.New("timeout")
	ErrLocked             = errors.New("locked")
	ErrStaleLock          = errors.New("stale lock")
	ErrExists             = errors.New("already exists")
	ErrNotFound           = errors.New("not found")
	ErrUnsupported        = errors.New("unsupported")
	ErrUnavailable        = errors.New("unavailable")
	ErrWrongUser          = errors.New("wrong user")
	ErrUnauthorised       = errors.New("unauthorised")
	ErrUnknown            = errors.New("unknown")
	ErrInvalid            = errors.New("invalid")
	ErrConflict           = errors.New("conflict")
	ErrMarshalling        = errors.New("unserialisable")
	ErrCancelled          = errors.New("cancelled")
	ErrEmpty              = errors.New("empty")
	ErrUnexpected         = errors.New("unexpected")
	ErrTooLarge           = errors.New("too large")
	ErrForbidden          = errors.New("forbidden")
	ErrCondition          = errors.New("failed condition")
	ErrEOF                = errors.New("end of file")
	ErrMalicious          = errors.New("suspected malicious intent")
	ErrOutOfRange         = errors.New("out of range")
	ErrInterrupted        = errors.New("interrupted")
	// ErrFailed should be used as a generic error where an error is an expected and valid state.
	// For example a failing command may cause subprocess.Execute to return an error if the command exits with 1 but
	// this wouldn't be a system error, and you might want to distinguish between this and the subprocess wrapper erroring
	// when you pass the message up the stack.
	ErrFailed = errors.New(failureStr)
	// ErrWarning is a generic error that can be used when an error should be raised but it shouldn't necessary be
	// passed up the chain, for example in cases where an error should be logged but the program should continue. In
	// these situations it should be handled immediately and then ignored/set to nil.
	ErrWarning = errors.New(warningStr)
)

const (
	warningStr = "warning"
	failureStr = "failed"
)

var (
	warningStrPrepend = fmt.Sprintf("%v%v ", warningStr, string(TypeReasonErrorSeparator))
	failureStrPrepend = fmt.Sprintf("%v%v ", failureStr, string(TypeReasonErrorSeparator))
)

// IsCommonError returns whether an error is a commonerror
func IsCommonError(target error) bool {
	return Any(target, ErrNotImplemented, ErrNoExtension, ErrNoLogger, ErrNoLoggerSource, ErrNoLogSource, ErrUndefined, ErrInvalidDestination, ErrTimeout, ErrLocked, ErrStaleLock, ErrExists, ErrNotFound, ErrUnsupported, ErrUnavailable, ErrWrongUser, ErrUnauthorised, ErrUnknown, ErrInvalid, ErrConflict, ErrMarshalling, ErrCancelled, ErrEmpty, ErrUnexpected, ErrTooLarge, ErrForbidden, ErrCondition, ErrEOF, ErrMalicious, ErrWarning, ErrOutOfRange, ErrFailed, ErrInterrupted)
}

// RetrieveCommonError tries to return the common error of an error.
func RetrieveCommonError(target error) (isCommonError bool, commonError error) {
	switch {
	case IsEmpty(target):
		return true, nil
	case Any(target, ErrNotImplemented):
		return true, ErrNotImplemented
	case Any(target, ErrNoExtension):
		return true, ErrNoExtension
	case Any(target, ErrNoLogger):
		return true, ErrNoLogger
	case Any(target, ErrNoLoggerSource):
		return true, ErrNoLoggerSource
	case Any(target, ErrNoLogSource):
		return true, ErrNoLogSource
	case Any(target, ErrUndefined):
		return true, ErrUndefined
	case Any(target, ErrInvalidDestination):
		return true, ErrInvalidDestination
	case Any(target, ErrTimeout):
		return true, ErrTimeout
	case Any(target, ErrLocked):
		return true, ErrLocked
	case Any(target, ErrStaleLock):
		return true, ErrStaleLock
	case Any(target, ErrExists):
		return true, ErrExists
	case Any(target, ErrNotFound):
		return true, ErrNotFound
	case Any(target, ErrUnsupported):
		return true, ErrUnsupported
	case Any(target, ErrUnavailable):
		return true, ErrUnavailable
	case Any(target, ErrWrongUser):
		return true, ErrWrongUser
	case Any(target, ErrUnauthorised):
		return true, ErrUnauthorised
	case Any(target, ErrUnknown):
		return true, ErrUnknown
	case Any(target, ErrInvalid):
		return true, ErrInvalid
	case Any(target, ErrConflict):
		return true, ErrConflict
	case Any(target, ErrMarshalling):
		return true, ErrMarshalling
	case Any(target, ErrCancelled):
		return true, ErrCancelled
	case Any(target, ErrEmpty):
		return true, ErrEmpty
	case Any(target, ErrUnexpected):
		return true, ErrUnexpected
	case Any(target, ErrTooLarge):
		return true, ErrTooLarge
	case Any(target, ErrForbidden):
		return true, ErrForbidden
	case Any(target, ErrCondition):
		return true, ErrCondition
	case Any(target, ErrEOF):
		return true, ErrEOF
	case Any(target, ErrMalicious):
		return true, ErrMalicious
	case Any(target, ErrOutOfRange):
		return true, ErrOutOfRange
	case Any(target, ErrFailed):
		return true, ErrFailed
	case Any(target, ErrWarning):
		return true, ErrWarning
	case Any(target, ErrInterrupted):
		return true, ErrInterrupted
	}

	underlyingErr, parseError := GetUnderlyingErrorType(target)
	if parseError != nil {
		commonError = ErrUnknown
		return
	}
	if IsCommonError(underlyingErr) {
		commonError = underlyingErr
		isCommonError = true
	} else {
		commonError = ErrUnknown
	}
	return
}

// Any determines whether the target error is of the same type as any of the errors `err`
func Any(target error, err ...error) bool {
	return slices.ContainsFunc(err, func(candidate error) bool {
		return errors.Is(candidate, target) || errors.Is(target, candidate)
	})
}

// None determines whether the target error is of none of the types of the errors `err`
func None(target error, err ...error) bool {
	return !Any(target, err...)
}

// CorrespondTo determines whether a `target` error corresponds to a specific error described by `description`
// It will check whether the error contains the string in its description. It is not case-sensitive.
// ```code
//
//	  CorrespondTo(errors.New("feature a is not supported"), "not supported") = True
//	```
func CorrespondTo(target error, description ...string) bool {
	if target == nil {
		return false
	}
	desc := strings.ToLower(target.Error())
	return slices.ContainsFunc(description, func(candidate string) bool {
		return strings.Contains(desc, strings.ToLower(candidate))
	})
}

// RelatesTo determines whether an error description string could relate to a particular set of common errors
// This assumes that the error description follows the convention of placing the type of errors at the start of the string.
func RelatesTo(target string, candidates ...error) bool {
	return slices.ContainsFunc(candidates, func(candidate error) bool {
		return strings.HasPrefix(target, candidate.Error())
	})
}

// deserialiseCommonError returns the common error corresponding to its string value
func deserialiseCommonError(errStr string) (bool, error) {
	errStr = strings.TrimSpace(errStr)
	switch {
	case errStr == "":
		return true, nil
	case errStr == ErrInvalid.Error():
		return true, ErrInvalid
	case errStr == ErrNotFound.Error():
		return true, ErrNotFound
	case CorrespondTo(ErrNotImplemented, errStr):
		return true, ErrNotImplemented
	case CorrespondTo(ErrNoExtension, errStr):
		return true, ErrNoExtension
	case CorrespondTo(ErrNoLogger, errStr):
		return true, ErrNoLogger
	case CorrespondTo(ErrNoLoggerSource, errStr):
		return true, ErrNoLoggerSource
	case CorrespondTo(ErrNoLogSource, errStr):
		return true, ErrNoLogSource
	case CorrespondTo(ErrUndefined, errStr):
		return true, ErrUndefined
	case CorrespondTo(ErrInvalidDestination, errStr):
		return true, ErrInvalidDestination
	case CorrespondTo(ErrTimeout, errStr):
		return true, ErrTimeout
	case CorrespondTo(ErrLocked, errStr):
		return true, ErrLocked
	case CorrespondTo(ErrStaleLock, errStr):
		return true, ErrStaleLock
	case CorrespondTo(ErrExists, errStr):
		return true, ErrExists
	case CorrespondTo(ErrNotFound, errStr):
		return true, ErrExists
	case CorrespondTo(ErrUnsupported, errStr):
		return true, ErrUnsupported
	case CorrespondTo(ErrUnavailable, errStr):
		return true, ErrUnavailable
	case CorrespondTo(ErrWrongUser, errStr):
		return true, ErrWrongUser
	case CorrespondTo(ErrUnauthorised, errStr):
		return true, ErrUnauthorised
	case CorrespondTo(ErrUnknown, errStr):
		return true, ErrUnknown
	case CorrespondTo(ErrInvalid, errStr):
		return true, ErrInvalid
	case CorrespondTo(ErrConflict, errStr):
		return true, ErrConflict
	case CorrespondTo(ErrMarshalling, errStr):
		return true, ErrMarshalling
	case CorrespondTo(ErrCancelled, errStr):
		return true, ErrCancelled
	case CorrespondTo(ErrEmpty, errStr):
		return true, ErrEmpty
	case CorrespondTo(ErrUnexpected, errStr):
		return true, ErrUnexpected
	case CorrespondTo(ErrTooLarge, errStr):
		return true, ErrTooLarge
	case CorrespondTo(ErrForbidden, errStr):
		return true, ErrForbidden
	case CorrespondTo(ErrCondition, errStr):
		return true, ErrCondition
	case CorrespondTo(ErrEOF, errStr):
		return true, ErrEOF
	case CorrespondTo(ErrMalicious, errStr):
		return true, ErrMalicious
	case CorrespondTo(ErrWarning, errStr):
		return true, ErrWarning
	case CorrespondTo(ErrOutOfRange, errStr):
		return true, ErrOutOfRange
	case CorrespondTo(ErrFailed, errStr):
		return true, ErrFailed
	case CorrespondTo(ErrInterrupted, errStr):
		return true, ErrInterrupted
	}
	return false, ErrUnknown
}

// ErrFromContext extracts the error from the context. If the error has a cause that is a common error then
// that will be returned over the underlying context error
func ErrFromContext(ctx context.Context) error {
	if ctx.Err() == nil {
		return nil
	}
	// Note: at this point we know the context has been cancelled and therefore there is no case where
	// context.Cause returns nil as the only case where context.Cause returns nil is if the context
	// hasn't been cancelled. Therefore we will will receive an error from the below command, never nil.
	if isCommonError, commonError := RetrieveCommonError(context.Cause(ctx)); isCommonError {
		return commonError
	}
	return ConvertContextError(ctx.Err())
}

// ConvertContextError converts a context error into common errors.
func ConvertContextError(err error) error {
	if err == nil {
		return nil
	}
	if Any(err, context.Canceled) {
		return ErrCancelled
	}
	if Any(err, context.DeadlineExceeded) {
		return ErrTimeout
	}
	return err
}

// IsWarning will return whether an error is actually a warning
func IsWarning(target error) bool {
	return isSpecialCase(target, ErrWarning, warningStrPrepend)
}

// IsFailure returns whether an error is unexpected (i.e. deviation from an expected state) but not a system error e.g. test failure
func IsFailure(target error) bool {
	return isSpecialCase(target, ErrFailed, failureStrPrepend)
}

func isSpecialCase(target, specialErrorCase error, prefix string) bool {
	if target == nil {
		return false
	}

	if Any(target, specialErrorCase) {
		return true
	}

	if strings.HasPrefix(target.Error(), prefix) {
		return true
	}

	underlyingErr := errors.Unwrap(target)
	if underlyingErr == nil {
		return false
	}

	return strings.TrimSuffix(target.Error(), underlyingErr.Error()) == prefix
}

// Join prints each distinct message once, in input order. Distinct errors with
// identical messages remain available to errors.Is and errors.As.
func Join(errs ...error) error {
	switch len(errs) {
	case 0:
		return nil
	case 1:
		return errs[0]
	default:
		err := multierror.Append(nil, errs...)
		seen := make(map[error]bool)
		err.Errors = slices.DeleteFunc(err.Errors, func(cause error) bool {
			if !reflect.ValueOf(cause).Comparable() {
				return false
			}
			if seen[cause] {
				return true
			}
			seen[cause] = true
			return false
		})
		err.ErrorFormat = func(e []error) string {
			messages := make([]string, 0, len(e))
			printed := make(map[string]bool)
			for _, cause := range e {
				msg := cause.Error()
				if !printed[msg] {
					printed[msg] = true
					messages = append(messages, msg)
				}
			}
			return strings.Join(messages, string(TypeReasonErrorSeparator)+" ")
		}
		return err.ErrorOrNil()
	}

}

// MarkAsFailure will tent an error as failure. It will retain its original error type but IsFailure should return true.
func MarkAsFailure(err error) error {
	if Any(err, nil, ErrFailed) {
		return err
	}
	return Join(ErrFailed, err)
}

// NewFailure creates a failure object.
func NewFailure(msgFormat string, args ...any) error {
	if len(args) == 0 {
		return New(ErrFailed, msgFormat)
	}
	return Newf(ErrFailed, msgFormat, args...)
}

// NewWarningMessage creates a warning message.
func NewWarningMessage(msgFormat string, args ...any) error {
	if len(args) == 0 {
		return New(ErrWarning, msgFormat)
	}
	return Newf(ErrWarning, msgFormat, args...)
}

// NewWarning will create a warning wrapper around an existing commonerror so that it can be easily recovered. If the
// underlying error is not a commonerror then ok will be set to false
func NewWarning(target error) (ok bool, err error) {
	if target == nil {
		return false, nil
	}

	if !IsCommonError(target) {
		return false, target
	}

	if IsWarning(target) {
		return true, target
	}

	return true, fmt.Errorf("%v%w", warningStrPrepend, target)
}

// ParseWarning will extract the error that has been wrapped by ErrWarning. It will return nil if the error was not
// one of ErrWarning with ok set to false. It will also set ok to false if the underlying error cannot be parsed
func ParseWarning(target error) (ok bool, err error) {
	if target == nil || !IsWarning(target) {
		return
	}

	return true, errors.Unwrap(target)
}

// Ignore will return nil if the target error matches one of the errors to ignore
func Ignore(target error, ignore ...error) error {
	if Any(target, ignore...) {
		return nil
	}
	return target
}

// IgnoreCorrespondTo will return nil if the target error matches one of the descriptions of errors to ignore
func IgnoreCorrespondTo(target error, ignore ...string) error {
	if CorrespondTo(target, ignore...) {
		return nil
	}
	return target
}

// IsEmpty states whether an error is empty or not.
// An error is considered empty if it is `nil` or has no description.
func IsEmpty(err error) bool {
	if err == nil {
		return true
	}
	if strings.TrimSpace(err.Error()) == "" {
		return true
	}
	return false
}

// Errorf is similar to fmt.Errorf although it will try to follow the error convention we use i.e. `errortype: message` but differs in that the wrapped error will be the targetErr
func Errorf(targetErr error, format string, args ...any) error {
	tErr := ConvertContextError(targetErr)
	if tErr == nil {
		tErr = ErrUnknown
	}
	msg := format
	if len(args) > 0 {
		msg = fmt.Sprintf(format, args...)
	}
	cleansedMsg := strings.TrimSpace(msg)
	if cleansedMsg == "" {
		return tErr
	} else {
		return fmt.Errorf("%w%v %v", tErr, string(TypeReasonErrorSeparator), cleansedMsg)
	}
}

// DescribeCircumstance adds some context to a particular error. If the error is of a known type (as in, a common error), it will be kept. Otherwise, it will be set as Unexpected.
func DescribeCircumstance(originalError error, circumstance string) error {
	origErr := ConvertContextError(originalError)
	isCommonError, commonError := RetrieveCommonError(origErr)
	if isCommonError {
		return WrapError(commonError, origErr, circumstance)
	}
	return WrapError(ErrUnexpected, origErr, circumstance)
}

// DescribeCircumstanceAndKeepType does almost the same as DescribeCircumstance but if the error is not a common error, it won't wrap it but just add the context string to it.
func DescribeCircumstanceAndKeepType(err error, circumstance string) error {
	origErr := ConvertContextError(err)
	isCommonError, commonError := RetrieveCommonError(origErr)
	if isCommonError {
		return WrapError(commonError, origErr, circumstance)
	}
	return New(origErr, circumstance)
}

// DescribeCircumstanceAndKeepTypef is like DescribeCircumstanceAndKeepType but uses a message format to describe the error context.
func DescribeCircumstanceAndKeepTypef(err error, circumstanceFormat string, args ...any) error {
	return DescribeCircumstanceAndKeepType(err, fmt.Sprintf(circumstanceFormat, args...))
}

// DescribeCircumstancef is the same as DescribeCircumstance but uses a format for capturing the error context.
func DescribeCircumstancef(err error, circumstanceFormat string, args ...any) error {
	return DescribeCircumstance(err, fmt.Sprintf(circumstanceFormat, args...))
}

// WrapError wraps an error into a particular targetError. However, if the original error has to do with a contextual error (i.e. ErrCancelled or ErrTimeout) or should be considered as a failure rather than an error, it will be passed through without having its type changed.
// Same is true with warnings.
// This method should be used to safely wrap errors without losing information about context control information.
// If the target error is not set, the wrapped error will be of type ErrUnknown.
func WrapError(targetError, originalError error, msg string) error {
	tErr := targetError
	if tErr == nil {
		tErr = ErrUnknown
	}
	origErr := ConvertContextError(originalError)
	if Any(origErr, ErrTimeout, ErrCancelled, ErrWarning, ErrFailed, ErrInterrupted) || IsWarning(origErr) || IsFailure(origErr) {
		tErr = origErr
	}
	if originalError == nil {
		return New(tErr, msg)
	} else {
		cleansedMsg := strings.TrimSpace(msg)
		if cleansedMsg == "" {
			if Any(tErr, originalError) {
				// The error is already wrapped and of the same type.
				return originalError
			}
			return New(tErr, originalError.Error())
		} else {
			return Errorf(
				tErr, "%v%v %v", cleansedMsg, string(TypeReasonErrorSeparator), originalError.Error())
		}
	}
}

// WrapIfNotCommonError is similar to WrapError but only wraps an error if it is not a common error.
func WrapIfNotCommonError(targetError, originalError error, msg string) error {
	if Any(ConvertContextError(targetError), ErrTimeout, ErrCancelled) {
		return WrapError(targetError, originalError, msg)
	}
	if IsCommonError(originalError) {
		return DescribeCircumstance(originalError, msg)
	}
	return WrapError(targetError, originalError, msg)
}

// WrapErrorf is similar to WrapError but uses a format for the message
func WrapErrorf(targetError, originalError error, msgFormat string, args ...any) error {
	if len(args) == 0 {
		return WrapError(targetError, originalError, msgFormat)
	}
	return WrapError(targetError, originalError, fmt.Sprintf(msgFormat, args...))
}

// WrapIfNotCommonErrorf is similar to WrapError but only wraps an error if it is not a common error.
func WrapIfNotCommonErrorf(targetError, originalError error, msgFormat string, args ...any) error {
	if Any(ConvertContextError(targetError), ErrTimeout, ErrCancelled) {
		return WrapErrorf(targetError, originalError, msgFormat, args...)
	}
	if IsCommonError(originalError) {
		return DescribeCircumstancef(originalError, msgFormat, args...)
	}
	return WrapErrorf(targetError, originalError, msgFormat, args...)
}

// New is similar to errors.New or fmt.Errorf but creates an error of type targetError
func New(targetError error, msg string) error {
	return Errorf(targetError, "%s", msg)
}

// Newf is similar to New but allows to format the message
func Newf(targetError error, msgFormat string, args ...any) error {
	return WrapErrorf(targetError, nil, msgFormat, args...)
}

// UndefinedVariable returns an undefined error related to a variable.
func UndefinedVariable(variableName string) error {
	return undefinedVariable(variableName, "")
}

// UndefinedVariableWithMessage returns an undefined error with a message.
func UndefinedVariableWithMessage(variableName string, msg string) error {
	return undefinedVariable(variableName, msg)
}

// UndefinedParameter returns an undefined error with a message
func UndefinedParameter(msg string) error {
	return undefinedVariable("", msg)
}

// UndefinedParameterf returns an undefined error with a message
func UndefinedParameterf(msgFormat string, args ...any) error {
	return Newf(ErrUndefined, msgFormat, args...)
}

func undefinedVariable(variableName, msg string) error {
	if msg == "" {
		return Newf(ErrUndefined, "missing %v", variableName)
	}
	if variableName == "" {
		return New(ErrUndefined, msg)
	}
	return Newf(ErrUndefined, "missing %v: %v", variableName, msg)
}
