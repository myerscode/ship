package logger

import (
	"os"

	"github.com/charmbracelet/log"
)

var logger *log.Logger

// LogLevel represents the available log levels
type LogLevel int

const (
	SilentLevel LogLevel = iota
	ErrorLevel
	WarnLevel
	InfoLevel
	DebugLevel
)

// Initialize sets up the logger with the specified log level
func Initialize(level LogLevel) {
	logger = log.NewWithOptions(os.Stderr, log.Options{
		ReportCaller:    false,
		ReportTimestamp: true,
		TimeFormat:      "15:04:05",
	})

	switch level {
	case SilentLevel:
		logger.SetLevel(log.FatalLevel) // Effectively silent except for fatal errors
	case ErrorLevel:
		logger.SetLevel(log.ErrorLevel)
	case WarnLevel:
		logger.SetLevel(log.WarnLevel)
	case InfoLevel:
		logger.SetLevel(log.InfoLevel)
	case DebugLevel:
		logger.SetLevel(log.DebugLevel)
	default:
		logger.SetLevel(log.InfoLevel)
	}

	logger.Debug("Logger initialized", "logLevel", GetLogger().GetLevel().String())
}

// Debug logs a debug message
func Debug(msg any, keyvals ...any) {
	if logger != nil {
		logger.Debug(msg, keyvals...)
	}
}

// Info logs an info message
func Info(msg any, keyvals ...any) {
	if logger != nil {
		logger.Info(msg, keyvals...)
	}
}

// Warn logs a warning message
func Warn(msg any, keyvals ...any) {
	if logger != nil {
		logger.Warn(msg, keyvals...)
	}
}

// Error logs an error message
func Error(msg any, keyvals ...any) {
	if logger != nil {
		logger.Error(msg, keyvals...)
	}
}

// Fatal logs a fatal message and exits
func Fatal(msg any, keyvals ...any) {
	if logger != nil {
		logger.Fatal(msg, keyvals...)
	}
}

// Print logs a message without level (always visible unless silent)
func Print(msg any, keyvals ...any) {
	if logger != nil {
		logger.Print(msg, keyvals...)
	}
}

// Success logs a success message (using info level with green styling)
func Success(msg any, keyvals ...any) {
	if logger != nil {
		logger.Info(msg, keyvals...)
	}
}

// GetLogger returns the underlying logger instance for advanced usage
func GetLogger() *log.Logger {
	return logger
}
