package logger

import (
	"fmt"
	"io"
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/log"
)

var logger *log.Logger

// successLevel is a custom log level between Info and Warn, rendered in green.
const successLevel = log.Level(2)

// LogLevel represents the available log levels
type LogLevel int

const (
	SilentLevel LogLevel = iota
	ErrorLevel
	WarnLevel
	InfoLevel
	DebugLevel
)

func init() {
	// Start with a silent no-op logger so callers never hit a nil pointer.
	// Initialize() replaces this with a properly configured logger.
	logger = log.NewWithOptions(io.Discard, log.Options{})
	logger.SetLevel(log.FatalLevel)
}

// Initialize sets up the logger with the specified log level
func Initialize(level LogLevel) {
	logger = log.NewWithOptions(os.Stderr, log.Options{
		ReportCaller:    false,
		ReportTimestamp: true,
		TimeFormat:      "15:04:05",
	})

	// Register the custom success level style
	styles := log.DefaultStyles()
	styles.Levels[successLevel] = lipgloss.NewStyle().
		SetString("DONE").
		Bold(true).
		MaxWidth(4).
		Foreground(lipgloss.Color("42"))
	logger.SetStyles(styles)

	switch level {
	case SilentLevel:
		logger.SetLevel(log.FatalLevel)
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
	logger.Debug(msg, keyvals...)
}

// Info logs an info message
func Info(msg any, keyvals ...any) {
	logger.Info(msg, keyvals...)
}

// Warn logs a warning message
func Warn(msg any, keyvals ...any) {
	logger.Warn(msg, keyvals...)
}

// Error logs an error message
func Error(msg any, keyvals ...any) {
	logger.Error(msg, keyvals...)
}

// Fatal logs a fatal message and exits
func Fatal(msg any, keyvals ...any) {
	logger.Fatal(msg, keyvals...)
}

// printOut is where Print writes; nil means the current os.Stdout. Replaceable in tests.
var printOut io.Writer

// Print writes command output (previews, generated content) to stdout as plain
// text, without level or timestamp. Unlike log messages it ignores --silent.
func Print(msg any) {
	w := printOut
	if w == nil {
		w = os.Stdout
	}
	_, _ = fmt.Fprintln(w, msg)
}

// Success logs a success message with a distinct green "DONE" level prefix.
func Success(msg any, keyvals ...any) {
	logger.Log(successLevel, msg, keyvals...)
}

// GetLogger returns the underlying logger instance for advanced usage
func GetLogger() *log.Logger {
	return logger
}
