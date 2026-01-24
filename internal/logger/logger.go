package logger

import (
	"io"
	"log"
	"os"
)

// Logger provides configurable logging for the SDK
type Logger struct {
	debug *log.Logger
	warn  *log.Logger
	info  *log.Logger
}

var (
	// Default is the default logger instance used by the SDK
	Default *Logger
)

func init() {
	Default = NewLogger()
}

// NewLogger creates a new logger instance
// By default, warnings and info are disabled unless GOKORECALC_DEBUG is set
func NewLogger() *Logger {
	debugEnabled := os.Getenv("GOKORECALC_DEBUG") == "1"

	var debugOut, warnOut, infoOut io.Writer

	if debugEnabled {
		debugOut = os.Stderr
		warnOut = os.Stderr
		infoOut = os.Stdout
	} else {
		// Discard all output by default (silent mode for tests and library usage)
		debugOut = io.Discard
		warnOut = io.Discard
		infoOut = io.Discard
	}

	return &Logger{
		debug: log.New(debugOut, "[DEBUG] ", log.Ldate|log.Ltime),
		warn:  log.New(warnOut, "[WARN] ", log.Ldate|log.Ltime),
		info:  log.New(infoOut, "[INFO] ", log.Ldate|log.Ltime),
	}
}

// Debug logs a debug message (only when GOKORECALC_DEBUG=1)
func (l *Logger) Debug(format string, v ...interface{}) {
	l.debug.Printf(format, v...)
}

// Warn logs a warning message (only when GOKORECALC_DEBUG=1)
func (l *Logger) Warn(format string, v ...interface{}) {
	l.warn.Printf(format, v...)
}

// Info logs an info message (only when GOKORECALC_DEBUG=1)
func (l *Logger) Info(format string, v ...interface{}) {
	l.info.Printf(format, v...)
}

// SetOutput configures the output destination for a specific log level
func (l *Logger) SetOutput(level string, w io.Writer) {
	switch level {
	case "debug":
		l.debug.SetOutput(w)
	case "warn":
		l.warn.SetOutput(w)
	case "info":
		l.info.SetOutput(w)
	}
}

// EnableDebug enables debug logging to stderr
func (l *Logger) EnableDebug() {
	l.debug.SetOutput(os.Stderr)
	l.warn.SetOutput(os.Stderr)
	l.info.SetOutput(os.Stdout)
}

// DisableAll disables all logging
func (l *Logger) DisableAll() {
	l.debug.SetOutput(io.Discard)
	l.warn.SetOutput(io.Discard)
	l.info.SetOutput(io.Discard)
}

// Package-level convenience functions using the default logger

// Debug logs a debug message using the default logger
func Debug(format string, v ...interface{}) {
	Default.Debug(format, v...)
}

// Warn logs a warning message using the default logger
func Warn(format string, v ...interface{}) {
	Default.Warn(format, v...)
}

// Info logs an info message using the default logger
func Info(format string, v ...interface{}) {
	Default.Info(format, v...)
}
