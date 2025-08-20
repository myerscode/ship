package prompt

import (
	"shipit/internal/support/logger"
)

// Confirm prompts the user for confirmation unless auto-approve is enabled
func Confirm(message string, autoApprove bool) bool {
	if autoApprove {
		logger.Debug("Auto-approve enabled, skipping confirmation", "message", message)
		return true
	}

	return BubblesConfirm(message, autoApprove)
}

// ConfirmWithDetails prompts the user with detailed information before confirmation
func ConfirmWithDetails(title string, details []string, autoApprove bool) bool {
	if autoApprove {
		logger.Debug("Auto-approve enabled, skipping detailed confirmation", "title", title)
		return true
	}

	return BubblesConfirmWithDetails(title, details, autoApprove)
}
