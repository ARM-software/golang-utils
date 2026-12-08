/*
 * Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */
package logs

import (
	"fmt"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
)

// JSONLoggers defines a JSON logger
type JSONLoggers struct {
	Loggers
	mu           sync.RWMutex
	source       string
	loggerSource string
	writer       WriterWithSource
	zerologger   zerolog.Logger
	closerStore  *parallelisation.CloserStore
	structured   bool
}

func (l *JSONLoggers) SetLogSource(source string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.source = source
	return l.writer.SetSource(source)
}

func (l *JSONLoggers) SetLoggerSource(source string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.loggerSource = source
	return nil
}

func (l *JSONLoggers) GetSource() string {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.source
}

func (l *JSONLoggers) GetLoggerSource() string {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.loggerSource
}

// Check checks whether the logger is correctly defined or not.
func (l *JSONLoggers) Check() error {
	if l.GetSource() == "" {
		return commonerrors.ErrNoLogSource
	}
	if l.GetLoggerSource() == "" {
		return commonerrors.ErrNoLoggerSource
	}
	return nil
}

func (l *JSONLoggers) Configure() error {
	zerolog.TimestampFieldName = "ctime"
	zerolog.MessageFieldName = "message"
	zerolog.LevelFieldName = "severity"
	if !l.structured {
		l.zerologger = l.zerologger.With().Timestamp().Logger()
	}
	return nil
}

// Log logs to the output stream.
func (l *JSONLoggers) Log(output ...any) {
	if len(output) == 1 && output[0] == "\n" {
		return
	}
	if l.structured {
		l.logStructuredRecord(zerolog.LevelInfoValue, output...)
		return
	}
	l.zerologger.Info().Str("source", l.GetLoggerSource()).Msg(fmt.Sprint(output...))
}

// LogError logs to the error stream.
func (l *JSONLoggers) LogError(err ...any) {
	if len(err) == 1 && err[0] == "\n" {
		return
	}
	if l.structured {
		l.logStructuredRecord(zerolog.LevelErrorValue, err...)
		return
	}
	l.zerologger.Error().Str("source", l.GetLoggerSource()).Msg(fmt.Sprint(err...))
}

func (l *JSONLoggers) logStructuredRecord(severity string, output ...any) {
	content := zerolog.Dict().
		Str(zerolog.LevelFieldName, severity).
		Str("source", l.GetLoggerSource()).
		Timestamp().
		Str(zerolog.MessageFieldName, fmt.Sprint(output...))

	l.zerologger.Log().Str("source", l.GetSource()).Dict("content", content).Send()
}

// Close closes the logger
func (l *JSONLoggers) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.closerStore.Close()
}

// NewJSONLogger creates a Json logger.
//
// Deprecated: Use NewStructuredJSONLogger for source/content JSON envelopes.
func NewJSONLogger(writer WriterWithSource, loggerSource string, source string) (Loggers, error) {
	return newJSONLogger(true, writer, loggerSource, source, false)
}

// NewJSONLoggerWithWriter creates a Json logger. It is similar to NewJSONLogger but does not close the writer on Close().
//
// Deprecated: Use NewStructuredJSONLoggerWithWriter for source/content JSON envelopes.
func NewJSONLoggerWithWriter(writer WriterWithSource, loggerSource string, source string) (Loggers, error) {
	return newJSONLogger(false, writer, loggerSource, source, false)
}

func newJSONLogger(closeWriterOnClose bool, writer WriterWithSource, loggerSource string, source string, structured bool) (loggers Loggers, err error) {
	closeStore := parallelisation.NewCloserStore(false)
	if closeWriterOnClose {
		closeStore.RegisterCloser(writer)
	}

	zerroLogger := JSONLoggers{
		structured:   structured,
		source:       source,
		loggerSource: loggerSource,
		writer:       writer,
		zerologger:   zerolog.New(writer),
		closerStore:  closeStore,
	}
	err = zerroLogger.Check()
	if err != nil {
		return
	}
	err = writer.SetSource(source)
	if err != nil {
		return
	}
	err = zerroLogger.Configure()
	loggers = &zerroLogger
	return
}

// NewJSONLoggerForSlowWriter creates a lock free, non-blocking & thread safe logger
// wrapped around slowWriter. The slowWriter is closed on Close.
//
// params:
// slowWriter : writer used to write data streams
// ringBufferSize : size of ring buffer used to receive messages
// pollInterval : polling duration to check buffer content
// loggerSource : logger application name
// source : source string
// droppedMessagesLogger : logger for dropped messages
// If pollInterval is greater than 0, a poller is used otherwise a waiter is used.
//
// Deprecated: Use NewStructuredJSONLoggerForSlowWriter for source/content JSON envelopes.
func NewJSONLoggerForSlowWriter(slowWriter WriterWithSource, ringBufferSize int, pollInterval time.Duration, loggerSource string, source string, droppedMessagesLogger Loggers) (loggers Loggers, err error) {
	return NewJSONLogger(NewDiodeWriterForSlowWriter(slowWriter, ringBufferSize, pollInterval, droppedMessagesLogger), loggerSource, source)
}

// NewJSONLoggerForSlowWriterWithoutClosingWriter creates a lock free, non-blocking & thread safe logger
// wrapped around slowWriter. It is similar to NewJSONLoggerForSlowWriter but does not close the writer on Close().
//
// params:
// slowWriter : writer used to write data streams
// ringBufferSize : size of ring buffer used to receive messages
// pollInterval : polling duration to check buffer content
// loggerSource : logger application name
// source : source string
// droppedMessagesLogger : logger for dropped messages
// If pollInterval is greater than 0, a poller is used otherwise a waiter is used.
//
// Deprecated: Use NewStructuredJSONLoggerForSlowWriterWithoutClosingWriter for source/content JSON envelopes.
func NewJSONLoggerForSlowWriterWithoutClosingWriter(slowWriter WriterWithSource, ringBufferSize int, pollInterval time.Duration, loggerSource string, source string, droppedMessagesLogger Loggers) (loggers Loggers, err error) {
	// We call NewJSONLogger which closes the writer, because in this case the writer is a DiodeWriter that doesn't close the writer that is passed to it.
	// JSONLogger.Close()
	//   -> DiodeWriterWithoutClosing.Close()
	//      -> does the proper steps for closing it's own goroutines
	//      -> does not close the writer passed as it's passed a non-closeable writer
	return NewJSONLogger(NewDiodeWriterForSlowWriterWithoutClosing(slowWriter, ringBufferSize, pollInterval, droppedMessagesLogger), loggerSource, source)
}

// NewStructuredJSONLogger emits source/content envelopes and closes the writer.
// Use NewStructuredStdWriter for stdout without plaintext source headers.
func NewStructuredJSONLogger(writer WriterWithSource, loggerSource string, source string) (Loggers, error) {
	return newJSONLogger(true, writer, loggerSource, source, true)
}

// NewStructuredJSONLoggerWithWriter emits source/content envelopes without closing the writer.
func NewStructuredJSONLoggerWithWriter(writer WriterWithSource, loggerSource string, source string) (Loggers, error) {
	return newJSONLogger(false, writer, loggerSource, source, true)
}

// NewStructuredJSONLoggerForSlowWriter buffers envelopes and closes the writer.
func NewStructuredJSONLoggerForSlowWriter(writer WriterWithSource, ringBufferSize int, pollInterval time.Duration, loggerSource string, source string, droppedMessagesLogger Loggers) (Loggers, error) {
	return NewStructuredJSONLogger(NewDiodeWriterForSlowWriter(writer, ringBufferSize, pollInterval, droppedMessagesLogger), loggerSource, source)
}

// NewStructuredJSONLoggerForSlowWriterWithoutClosingWriter buffers envelopes without closing the writer.
func NewStructuredJSONLoggerForSlowWriterWithoutClosingWriter(writer WriterWithSource, ringBufferSize int, pollInterval time.Duration, loggerSource string, source string, droppedMessagesLogger Loggers) (Loggers, error) {
	return NewStructuredJSONLogger(NewDiodeWriterForSlowWriterWithoutClosing(writer, ringBufferSize, pollInterval, droppedMessagesLogger), loggerSource, source)
}
