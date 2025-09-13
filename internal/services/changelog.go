package services

import (
	"fmt"
	"os"
	"strings"

	"ship/internal/changelog"
	"ship/internal/git"
	"ship/internal/support/logger"
	"ship/internal/version"
)

// ChangelogService provides changelog operations
type ChangelogService struct {
	repo      *git.Repository
	generator *changelog.Generator
}

// NewChangelogService creates a new changelog service
func NewChangelogService(repo *git.Repository) *ChangelogService {
	return &ChangelogService{
		repo:      repo,
		generator: changelog.NewGenerator(repo),
	}
}

// ChangelogOperation represents the type of changelog operation
type ChangelogOperation struct {
	Type         string // "create", "update", "regenerate"
	OutputPath   string
	Entries      []changelog.ChangelogEntry
	VersionCount int
}

// DetermineOperation determines what type of changelog operation to perform
func (cs *ChangelogService) DetermineOperation(outputPath string, regenerate bool) (*ChangelogOperation, error) {
	changelogExists := changelog.FileExists(outputPath)

	var entries []changelog.ChangelogEntry
	var operation string

	if !changelogExists || regenerate {
		// Generate full changelog
		if regenerate {
			operation = "regenerate"
		} else {
			operation = "create"
		}

		logger.Info("Generating full changelog", "operation", operation)
		var err error
		entries, err = cs.generator.GenerateForAllTags()
		if err != nil {
			return nil, fmt.Errorf("failed to generate changelog for all tags: %w", err)
		}
	} else {
		// Update existing changelog with latest tag
		operation = "update"
		logger.Info("Updating changelog with latest tag")
		// For update operations, entries will be handled separately
		entries = []changelog.ChangelogEntry{}
	}

	return &ChangelogOperation{
		Type:         operation,
		OutputPath:   outputPath,
		Entries:      entries,
		VersionCount: len(entries),
	}, nil
}

// GeneratePreview generates a preview of what the changelog would look like
func (cs *ChangelogService) GeneratePreview(op *ChangelogOperation) (string, error) {
	var content string

	if op.Type == "update" {
		// Generate the latest entry for preview
		latestEntry, err := cs.generator.GenerateForLatestTag()
		if err != nil {
			return "", fmt.Errorf("failed to generate latest entry for preview: %w", err)
		}
		// For update operations, show preview of what the updated file would look like
		var err2 error
		content, err2 = cs.previewUpdatedChangelog(op.OutputPath, *latestEntry)
		if err2 != nil {
			return "", fmt.Errorf("failed to generate preview: %w", err2)
		}
	} else {
		// For create/regenerate operations, show the generated content
		content = changelog.FormatMarkdown(op.Entries)
	}

	return content, nil
}

// GeneratePreviewForUpcomingVersion generates a preview for an upcoming version
func (cs *ChangelogService) GeneratePreviewForUpcomingVersion(op *ChangelogOperation, upcomingVersion *version.Version) (string, error) {
	var content string

	if op.Type == "update" {
		// Generate entry for upcoming version for preview
		upcomingEntry, err := cs.generator.GenerateForUpcomingVersion(upcomingVersion)
		if err != nil {
			return "", fmt.Errorf("failed to generate upcoming entry for preview: %w", err)
		}
		// For update operations, show preview of what the updated file would look like
		var err2 error
		content, err2 = cs.previewUpdatedChangelog(op.OutputPath, *upcomingEntry)
		if err2 != nil {
			return "", fmt.Errorf("failed to generate preview: %w", err2)
		}
	} else {
		// For create/regenerate operations, show the generated content
		content = changelog.FormatMarkdown(op.Entries)
	}

	return content, nil
}

// ExecuteOperation executes the changelog operation
func (cs *ChangelogService) ExecuteOperation(op *ChangelogOperation) error {
	if op.Type == "update" {
		// Handle update operation
		latestEntry, err := cs.generator.GenerateForLatestTag()
		if err != nil {
			return fmt.Errorf("failed to generate latest entry: %w", err)
		}

		_, err = cs.updateExistingChangelog(op.OutputPath, *latestEntry)
		if err != nil {
			return fmt.Errorf("failed to update existing changelog: %w", err)
		}
	} else {
		// Handle create/regenerate operations
		if err := changelog.WriteChangelog(op.OutputPath, op.Entries); err != nil {
			return fmt.Errorf("failed to write changelog: %w", err)
		}
	}

	logger.Success("Changelog updated successfully", "file", op.OutputPath)
	return nil
}

// ExecuteOperationForUpcomingVersion executes the changelog operation for an upcoming version
func (cs *ChangelogService) ExecuteOperationForUpcomingVersion(op *ChangelogOperation, upcomingVersion *version.Version) error {
	if op.Type == "update" {
		// Handle update operation for upcoming version
		upcomingEntry, err := cs.generator.GenerateForUpcomingVersion(upcomingVersion)
		if err != nil {
			return fmt.Errorf("failed to generate entry for upcoming version: %w", err)
		}

		_, err = cs.updateExistingChangelog(op.OutputPath, *upcomingEntry)
		if err != nil {
			return fmt.Errorf("failed to update existing changelog: %w", err)
		}
	} else {
		// Handle create/regenerate operations
		if err := changelog.WriteChangelog(op.OutputPath, op.Entries); err != nil {
			return fmt.Errorf("failed to write changelog: %w", err)
		}
	}

	logger.Success("Changelog updated successfully", "file", op.OutputPath)
	return nil
}

// previewUpdatedChangelog shows what the updated changelog would look like
func (cs *ChangelogService) previewUpdatedChangelog(path string, newEntry changelog.ChangelogEntry) (string, error) {
	// Read existing changelog content
	existingContent, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read existing changelog: %w", err)
	}

	// Check if this version already exists
	newVersionStr := fmt.Sprintf("## [%s]", newEntry.Version.VersionString())
	if strings.Contains(string(existingContent), newVersionStr) {
		return "", fmt.Errorf("version %s already exists in changelog", newEntry.Version.VersionString())
	}

	// Generate new entry markdown
	newEntryMarkdown := changelog.FormatMarkdown([]changelog.ChangelogEntry{newEntry})

	// Extract just the entry part (without the header)
	newEntryLines := strings.Split(newEntryMarkdown, "\n")
	var entryContent []string
	inEntry := false

	for _, line := range newEntryLines {
		if strings.HasPrefix(line, "## [") {
			inEntry = true
		}
		if inEntry && line != "" {
			entryContent = append(entryContent, line)
		}
	}

	// Find where to insert the new entry in existing content
	existingLines := strings.Split(string(existingContent), "\n")
	var result []string
	inserted := false

	for _, line := range existingLines {
		if !inserted && strings.HasPrefix(line, "## [") {
			// Insert new entry before the first existing version entry
			result = append(result, entryContent...)
			result = append(result, "")
			inserted = true
		}
		result = append(result, line)
	}

	// If no existing entries found, append at the end
	if !inserted {
		result = append(result, "")
		result = append(result, entryContent...)
	}

	return strings.Join(result, "\n"), nil
}

// updateExistingChangelog reads existing changelog and prepends new entry
func (cs *ChangelogService) updateExistingChangelog(path string, newEntry changelog.ChangelogEntry) ([]changelog.ChangelogEntry, error) {
	// Read existing changelog content
	existingContent, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read existing changelog: %w", err)
	}

	// Check if this version already exists
	newVersionStr := fmt.Sprintf("## [%s]", newEntry.Version.VersionString())
	if strings.Contains(string(existingContent), newVersionStr) {
		return []changelog.ChangelogEntry{}, fmt.Errorf("version %s already exists in changelog", newEntry.Version.VersionString())
	}

	// Generate new entry markdown
	newEntryMarkdown := changelog.FormatMarkdown([]changelog.ChangelogEntry{newEntry})

	// Extract just the entry part (without the header)
	newEntryLines := strings.Split(newEntryMarkdown, "\n")
	var entryContent []string
	inEntry := false

	for _, line := range newEntryLines {
		if strings.HasPrefix(line, "## [") {
			inEntry = true
		}
		if inEntry && line != "" {
			entryContent = append(entryContent, line)
		}
	}

	// Find where to insert the new entry in existing content
	existingLines := strings.Split(string(existingContent), "\n")
	var result []string
	inserted := false

	for _, line := range existingLines {
		if !inserted && strings.HasPrefix(line, "## [") {
			// Insert new entry before the first existing version entry
			result = append(result, entryContent...)
			result = append(result, "")
			inserted = true
		}
		result = append(result, line)
	}

	// If no existing entries found, append at the end
	if !inserted {
		result = append(result, "")
		result = append(result, entryContent...)
	}

	// Write the updated content back to file
	updatedContent := strings.Join(result, "\n")
	if err := os.WriteFile(path, []byte(updatedContent), 0644); err != nil {
		return nil, fmt.Errorf("failed to write updated changelog: %w", err)
	}

	// Return the new entry as a slice for consistency
	return []changelog.ChangelogEntry{newEntry}, nil
}
