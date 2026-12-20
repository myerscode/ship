package logger

import (
	"bytes"
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// captureStderr runs fn and returns what it wrote to os.Stderr (where Initialize points the logger).
func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	require.NoError(t, err)
	orig := os.Stderr
	os.Stderr = w
	t.Cleanup(func() { os.Stderr = orig })
	fn()
	os.Stderr = orig
	require.NoError(t, w.Close())
	out, err := io.ReadAll(r)
	require.NoError(t, err)
	return string(out)
}

func logAtEveryLevel() {
	Debug("debug-line")
	Info("info-line")
	Warn("warn-line")
	Success("success-line")
}

func TestLevelsDecideWhatIsLogged(t *testing.T) {
	t.Cleanup(func() { Initialize(SilentLevel) })

	var got string

	got = captureStderr(t, func() { Initialize(DebugLevel); logAtEveryLevel() })
	for _, line := range []string{"debug-line", "info-line", "warn-line", "success-line"} {
		assert.Contains(t, got, line)
	}

	got = captureStderr(t, func() { Initialize(InfoLevel); logAtEveryLevel() })
	assert.NotContains(t, got, "debug-line")
	for _, line := range []string{"info-line", "warn-line", "success-line"} {
		assert.Contains(t, got, line)
	}

	got = captureStderr(t, func() { Initialize(SilentLevel); logAtEveryLevel() })
	assert.Empty(t, got)
}

func TestLogsGoToStderrNotStdout(t *testing.T) {
	t.Cleanup(func() { Initialize(SilentLevel) })
	r, w, err := os.Pipe()
	require.NoError(t, err)
	origStdout := os.Stdout
	os.Stdout = w
	stderr := captureStderr(t, func() { Initialize(InfoLevel); Info("to-stderr") })
	os.Stdout = origStdout
	require.NoError(t, w.Close())
	onStdout, err := io.ReadAll(r)
	require.NoError(t, err)

	assert.Contains(t, stderr, "to-stderr")
	assert.Empty(t, onStdout)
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
