package prompt

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfirm_AutoApprove(t *testing.T) {
	// When auto-approve is true, should always return true without prompting
	result := Confirm("Test message", true)
	assert.True(t, result)
}

func TestConfirmWithDetails_AutoApprove(t *testing.T) {
	// When auto-approve is true, should always return true without prompting
	details := []string{"Detail 1", "Detail 2"}
	result := ConfirmWithDetails("Test title", details, true)
	assert.True(t, result)
}
