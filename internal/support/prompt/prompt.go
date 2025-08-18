package prompt

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"shipit/internal/support/logger"
)

// Confirm prompts the user for confirmation unless auto-approve is enabled
func Confirm(message string, autoApprove bool) bool {
	if autoApprove {
		logger.Debug("Auto-approve enabled, skipping confirmation", "message", message)
		return true
	}

	fmt.Printf("%s (y/N): ", message)

	reader := bufio.NewReader(os.Stdin)
	response, err := reader.ReadString('\n')
	if err != nil {
		logger.Error("Failed to read user input", "error", err)
		return false
	}

	response = strings.TrimSpace(strings.ToLower(response))
	return response == "y" || response == "yes"
}

// ConfirmWithDetails prompts the user with detailed information before confirmation
func ConfirmWithDetails(title string, details []string, autoApprove bool) bool {
	if autoApprove {
		logger.Debug("Auto-approve enabled, skipping detailed confirmation", "title", title)
		return true
	}

	fmt.Printf("\n%s\n", title)
	for _, detail := range details {
		fmt.Printf("  • %s\n", detail)
	}
	fmt.Print("\nDo you want to proceed? (y/N): ")

	reader := bufio.NewReader(os.Stdin)
	response, err := reader.ReadString('\n')
	if err != nil {
		logger.Error("Failed to read user input", "error", err)
		return false
	}

	response = strings.TrimSpace(strings.ToLower(response))
	return response == "y" || response == "yes"
}
