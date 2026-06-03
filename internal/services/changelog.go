package services

import (
	"fmt"
	"os"
	"strings"

	"ship/internal/changelog"
	"ship/internal/git"
	"ship/internal/support/config"
	"ship/internal/support/fsutil"
	"ship/internal/support/logger"
	"ship/internal/version"
)

// ChangelogService provides changelog operations
type ChangelogService struct {
	generator *changelog.Generator
}

// NewChangelogService creates a new changelog service
func NewChangelogService(gitSvc *git.Service, types config.TypeMapping) *ChangelogService {
	return &ChangelogService{
		generator: changelog.NewGenerator(gitSvc, types),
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

// GeneratePreview generates a preview of what the changelog would look like.
// If upcomingVersion is nil, it previews the latest tag; otherwise the upcoming version.
func (cs *ChangelogService) GeneratePreview(op *ChangelogOperation, upcomingVersion *version.Version) (string, error) {
	if op.Type != "update" {
		return changelog.FormatMarkdown(op.Entries), nil
	}

	entry, err := cs.generateEntry(upcomingVersion)
	if err != nil {
		return "", fmt.Errorf("failed to generate entry for preview: %w", err)
	}

	content, err := cs.previewUpdatedChangelog(op.OutputPath, *entry)
	if err != nil {
		return "", fmt.Errorf("failed to generate preview: %w", err)
	}

	return content, nil
}

// ExecuteOperation executes the changelog operation.
// If upcomingVersion is nil, it uses the latest tag; otherwise the upcoming version.
func (cs *ChangelogService) ExecuteOperation(op *ChangelogOperation, upcomingVersion *version.Version) error {
	if op.Type == "update" {
		entry, err := cs.generateEntry(upcomingVersion)
		if err != nil {
			return fmt.Errorf("failed to generate entry: %w", err)
		}

		_, err = cs.updateExistingChangelog(op.OutputPath, *entry)
		if err != nil {
			return fmt.Errorf("failed to update existing changelog: %w", err)
		}
	} else {
		if err := changelog.WriteChangelog(op.OutputPath, op.Entries); err != nil {
			return fmt.Errorf("failed to write changelog: %w", err)
		}
	}

	logger.Success("Changelog updated successfully", "file", op.OutputPath)
	return nil
}

// generateEntry generates a changelog entry for either the latest tag or an upcoming version.
func (cs *ChangelogService) generateEntry(upcomingVersion *version.Version) (*changelog.ChangelogEntry, error) {
	if upcomingVersion != nil {
		return cs.generator.GenerateForUpcomingVersion(upcomingVersion)
	}
	return cs.generator.GenerateForLatestTag()
}

// previewUpdatedChangelog shows what the updated changelog would look like
func (cs *ChangelogService) previewUpdatedChangelog(path string, newEntry changelog.ChangelogEntry) (string, error) {
	existingContent, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read existing changelog: %w", err)
	}

	return insertEntryIntoChangelog(string(existingContent), newEntry)
}

// updateExistingChangelog reads existing changelog and prepends new entry
func (cs *ChangelogService) updateExistingChangelog(path string, newEntry changelog.ChangelogEntry) ([]changelog.ChangelogEntry, error) {
	existingContent, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read existing changelog: %w", err)
	}

	updatedContent, err := insertEntryIntoChangelog(string(existingContent), newEntry)
	if err != nil {
		return nil, err
	}

	if err := fsutil.WriteFile(path, []byte(updatedContent)); err != nil {
		return nil, fmt.Errorf("failed to write updated changelog: %w", err)
	}

	return []changelog.ChangelogEntry{newEntry}, nil
}

// insertEntryIntoChangelog inserts a new changelog entry into existing changelog
// content, placing it before the first existing version entry. Returns the
// merged content or an error if the version already exists.
func insertEntryIntoChangelog(existingContent string, newEntry changelog.ChangelogEntry) (string, error) {
	// Check if this version already exists
	newVersionStr := fmt.Sprintf("## [%s]", newEntry.Version.VersionString())
	if strings.Contains(existingContent, newVersionStr) {
		return "", fmt.Errorf("version %s already exists in changelog", newEntry.Version.VersionString())
	}

	// Generate and extract just the entry part (without the header)
	newEntryMarkdown := changelog.FormatMarkdown([]changelog.ChangelogEntry{newEntry})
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
	existingLines := strings.Split(existingContent, "\n")
	var result []string
	inserted := false

	for _, line := range existingLines {
		if !inserted && strings.HasPrefix(line, "## [") {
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
