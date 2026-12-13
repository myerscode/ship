package prompt

import (
	"testing"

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
