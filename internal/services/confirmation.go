package services

import (
	"fmt"

	"shipit/internal/support/logger"
	"shipit/internal/support/prompt"
)

// ConfirmationService handles user confirmations and dry-run logic
type ConfirmationService struct{}

// NewConfirmationService creates a new confirmation service
func NewConfirmationService() *ConfirmationService {
	return &ConfirmationService{}
}

// ConfirmAction asks the user to confirm an action with details
func (cs *ConfirmationService) ConfirmAction(title string, details []string, autoApprove bool) bool {
	return prompt.ConfirmWithDetails(title, details, autoApprove)
}

// HandleDryRun handles dry-run logic - returns true if this is a dry-run and execution should stop
func (cs *ConfirmationService) HandleDryRun(dryRun bool, message string) bool {
	if dryRun {
		logger.Success(message)
		return true
	}
	return false
}

// LogDryRunPreview logs a dry-run preview message
func (cs *ConfirmationService) LogDryRunPreview(content string) {
	logger.Info("Dry run - showing generated content:")
	logger.Print(content)
}

// ConfirmBumpAction creates a confirmation for version bump operations
func (cs *ConfirmationService) ConfirmBumpAction(tagName string, push bool, autoApprove bool) bool {
	var details []string
	details = append(details, fmt.Sprintf("Create tag: %s", tagName))
	if push {
		details = append(details, "Push tag to remote repository")
	}

	return cs.ConfirmAction("Ready to bump version", details, autoApprove)
}

// ConfirmChangelogAction creates a confirmation for changelog operations
func (cs *ConfirmationService) ConfirmChangelogAction(operation, outputPath string, versionCount int, autoApprove bool) bool {
	var details []string
	details = append(details, fmt.Sprintf("%s %s", operation, outputPath))
	if operation == "update" {
		details = append(details, "Add entry for latest version")
	} else {
		details = append(details, fmt.Sprintf("Include %d version entries", versionCount))
	}

	return cs.ConfirmAction("Ready to update changelog", details, autoApprove)
}

// ConfirmReleaseAction creates a confirmation for release operations
func (cs *ConfirmationService) ConfirmReleaseAction(currentVersion, newVersion string, push, commit bool, outputPath string, releaseCommit bool, autoApprove bool) bool {
	var details []string
	details = append(details, fmt.Sprintf("Bump version: %s → %s", currentVersion, newVersion))
	details = append(details, fmt.Sprintf("Update changelog: %s", outputPath))
	details = append(details, "Commit changelog to git")

	if releaseCommit {
		details = append(details, "Create empty release commit")
		details = append(details, fmt.Sprintf("Tag release commit: %s", newVersion))
	} else {
		details = append(details, fmt.Sprintf("Tag changelog commit: %s", newVersion))
	}

	if push {
		details = append(details, "Push tag to remote")
	}

	return cs.ConfirmAction("Ready to create release", details, autoApprove)
}
