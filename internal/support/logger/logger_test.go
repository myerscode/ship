package logger

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoggerAvailableWithoutInitialize(t *testing.T) {
	// The package-level init() sets up a no-op logger.
	// Calling log functions before Initialize should not panic.
	assert.NotPanics(t, func() {
		Debug("test debug")
		Info("test info")
		Warn("test warn")
		Error("test error")
		Print("test print")
		Success("test success")
	})
}

func TestPrintIsPlainAndIgnoresSilent(t *testing.T) {
	var buf bytes.Buffer
	orig := printOut
	printOut = &buf
	t.Cleanup(func() { printOut = orig })

	Initialize(SilentLevel)
	Print("Hello Gerald")

	assert.Equal(t, "Hello Gerald\n", buf.String())
}

func TestGetLoggerNeverNil(t *testing.T) {
	assert.NotNil(t, GetLogger())
}

func TestInitializeReplacesDefaultLogger(t *testing.T) {
	Initialize(DebugLevel)
	assert.NotNil(t, GetLogger())

	// After initialization, logging still works without panic
	assert.NotPanics(t, func() {
		Debug("after init")
		Info("after init")
	})
}
