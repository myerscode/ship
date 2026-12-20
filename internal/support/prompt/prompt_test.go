package prompt

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfirm_AutoApprove(t *testing.T) {
	// When auto-approve is true, should always return true without prompting
	result, err := Confirm("Test message", true)
	require.NoError(t, err)
	assert.True(t, result)
}

func TestConfirmWithDetails_AutoApprove(t *testing.T) {
	// When auto-approve is true, should always return true without prompting
	details := []string{"Detail 1", "Detail 2"}
	result, err := ConfirmWithDetails("Test title", details, true)
	require.NoError(t, err)
	assert.True(t, result)
}

func TestConfirm_NotInteractiveErrors(t *testing.T) {
	orig := isInteractive
	isInteractive = func() bool { return false }
	t.Cleanup(func() { isInteractive = orig })

	ok, err := Confirm("Proceed, Rupert?", false)
	assert.False(t, ok)
	assert.ErrorIs(t, err, ErrNotInteractive)

	ok, err = ConfirmWithDetails("Release", []string{"tag"}, false)
	assert.False(t, ok)
	assert.ErrorIs(t, err, ErrNotInteractive)
}

func TestConfirmModel_Keys(t *testing.T) {
	press := func(k tea.KeyMsg) confirmModel {
		m, _ := newConfirmModel("Proceed, Rupert?", nil).Update(k)
		return m.(confirmModel)
	}
	assert.True(t, press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")}).confirmed)
	assert.True(t, press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Y")}).confirmed)
	for name, k := range map[string]tea.KeyMsg{
		"n":      {Type: tea.KeyRunes, Runes: []rune("n")},
		"q":      {Type: tea.KeyRunes, Runes: []rune("q")},
		"esc":    {Type: tea.KeyEsc},
		"ctrl+c": {Type: tea.KeyCtrlC},
		"enter":  {Type: tea.KeyEnter}, // the default answer is no
	} {
		m := press(k)
		assert.False(t, m.confirmed, name)
		assert.True(t, m.cancelled, name)
	}
}

func TestRunConfirm_DrawsOnTheConfiguredOutputNotStdout(t *testing.T) {
	var drawn bytes.Buffer
	origOut, origIn := confirmOutput, confirmInput
	confirmOutput, confirmInput = &drawn, strings.NewReader("y")
	t.Cleanup(func() { confirmOutput, confirmInput = origOut, origIn })

	r, w, err := os.Pipe()
	require.NoError(t, err)
	origStdout := os.Stdout
	os.Stdout = w
	origInteractive := isInteractive
	isInteractive = func() bool { return true }
	t.Cleanup(func() { isInteractive = origInteractive })
	ok, runErr := ConfirmWithDetails("Ready to create release", []string{"tag v1.0.0"}, false)
	os.Stdout = origStdout
	require.NoError(t, w.Close())
	onStdout, err := io.ReadAll(r)
	require.NoError(t, err)

	require.NoError(t, runErr)
	assert.True(t, ok)
	assert.Empty(t, onStdout)
	assert.Contains(t, drawn.String(), "Ready to create release")
}
