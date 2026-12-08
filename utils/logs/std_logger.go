/*
 * Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package logs

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/platform"
)

type StdWriter struct {
}

func (w *StdWriter) Write(p []byte) (n int, err error) {
	return os.Stdout.Write(p)
}

func (w *StdWriter) Close() error {
	return nil
}

func (w *StdWriter) SetSource(source string) error {
	_, err := fmt.Fprintf(os.Stdout, "Source: %v%v", source, platform.LineSeparator())
	return err
}

// NewStdWriterWithSource returns a stdout writer that emits plaintext source headers.
//
// Deprecated: Use NewStdWriterWithoutSource and keep source metadata in logger records.
func NewStdWriterWithSource() WriterWithSource {
	return &StdWriter{}
}

// StdWriterWithoutSource writes to stdout without plaintext source headers.
// Closing it leaves stdout open.
type StdWriterWithoutSource struct {
	StdWriter
}

func (w *StdWriterWithoutSource) SetSource(_ string) error {
	return nil
}

// NewStdWriterWithoutSource returns a stdout writer suitable for structured logs.
// Source metadata is handled by the logger rather than printed by the writer.
func NewStdWriterWithoutSource() WriterWithSource {
	return &StdWriterWithoutSource{}
}

type StdErrWriter struct {
}

func (w *StdErrWriter) Write(p []byte) (n int, err error) {
	return os.Stderr.Write(p)
}

func (w *StdErrWriter) Close() error {
	return nil
}

func (w *StdErrWriter) SetSource(_ string) error {
	return nil
}

func NewStdErrWriterWithSource() WriterWithSource {
	return &StdErrWriter{}
}

// NewStdLogger creates a logger to standard output/error
func NewStdLogger(loggerSource string) (loggers Loggers, err error) {
	loggers = &GenericLoggers{
		Output: log.New(os.Stdout, fmt.Sprintf("[%v] Output: ", loggerSource), log.LstdFlags),
		Error:  log.New(os.Stderr, fmt.Sprintf("[%v] Error: ", loggerSource), log.LstdFlags),
	}
	return
}

// CreateStdLogger creates a logger to standard output/error
//
// Deprecated: use NewStdLogger instead
func CreateStdLogger(loggerSource string) (loggers Loggers, err error) {
	return NewStdLogger(loggerSource)
}

func NewAsynchronousStdLogger(loggerSource string, ringBufferSize int, pollInterval time.Duration, source string) (loggers Loggers, err error) {
	return NewAsynchronousLoggers(NewStdWriterWithSource(), NewStdErrWriterWithSource(), ringBufferSize, pollInterval, loggerSource, source, nil)
}

func NewGolangStdLoggerFromLoggers(loggers Loggers, toStdErr bool) StdLogger {
	return &stdAdaptor{
		loggers:  loggers,
		toStdErr: toStdErr,
	}
}

type stdAdaptor struct {
	loggers  Loggers
	toStdErr bool
	log.Logger
}

func (s *stdAdaptor) Output(_ int, logline string) error {
	if s.loggers == nil {
		return commonerrors.ErrNoLogger
	}
	if s.toStdErr {
		s.loggers.LogError(logline)
	} else {
		s.loggers.Log(logline)
	}
	return nil
}
