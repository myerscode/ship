package services

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"text/template"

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
	changelogExists := fsutil.Exists(outputPath)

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
// If tmpl is nil, the default template is used.
func (cs *ChangelogService) GeneratePreview(op *ChangelogOperation, upcomingVersion *version.Version, tmpl *template.Template) (string, error) {
	if op.Type != "update" {
		entries, err := cs.entriesWithUpcoming(op.Entries, upcomingVersion)
		if err != nil {
			return "", err
		}
		return cs.renderEntries(entries, tmpl)
	}

	entry, err := cs.generateEntry(upcomingVersion)
	if err != nil {
		return "", fmt.Errorf("failed to generate entry for preview: %w", err)
	}

	content, err := cs.previewUpdatedChangelog(op.OutputPath, *entry, tmpl)
	if err != nil {
		return "", fmt.Errorf("failed to generate preview: %w", err)
	}

	return content, nil
}

// ExecuteOperation executes the changelog operation.
// If upcomingVersion is nil, it uses the latest tag; otherwise the upcoming version.
// If tmpl is nil, the default template is used.
func (cs *ChangelogService) ExecuteOperation(op *ChangelogOperation, upcomingVersion *version.Version, tmpl *template.Template) error {
	if op.Type == "update" {
		entry, err := cs.generateEntry(upcomingVersion)
		if err != nil {
			return fmt.Errorf("failed to generate entry: %w", err)
		}

		err = cs.updateExistingChangelog(op.OutputPath, *entry, tmpl)
		if err != nil {
			return fmt.Errorf("failed to update existing changelog: %w", err)
		}
	} else {
		entries, err := cs.entriesWithUpcoming(op.Entries, upcomingVersion)
		if err != nil {
			return err
		}
		content, err := cs.renderEntries(entries, tmpl)
		if err != nil {
			return err
		}
		if err := fsutil.WriteFile(op.OutputPath, []byte(content)); err != nil {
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

// entriesWithUpcoming prepends an entry for upcomingVersion (commits since the
// latest tag) to entries when it is non-nil and not already present.
func (cs *ChangelogService) entriesWithUpcoming(entries []changelog.ChangelogEntry, upcomingVersion *version.Version) ([]changelog.ChangelogEntry, error) {
	if upcomingVersion == nil {
		return entries, nil
	}
	for _, e := range entries {
		if e.Version != nil && e.Version.String() == upcomingVersion.String() {
			return entries, nil
		}
	}
	entry, err := cs.generator.GenerateForUpcomingVersion(upcomingVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to generate entry for upcoming version: %w", err)
	}
	return append([]changelog.ChangelogEntry{*entry}, entries...), nil
}

// previewUpdatedChangelog shows what the updated changelog would look like
func (cs *ChangelogService) previewUpdatedChangelog(path string, newEntry changelog.ChangelogEntry, tmpl *template.Template) (string, error) {
	existingContent, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read existing changelog: %w", err)
	}

	return insertEntryIntoChangelog(string(existingContent), newEntry, tmpl)
}

// updateExistingChangelog reads existing changelog and prepends new entry
func (cs *ChangelogService) updateExistingChangelog(path string, newEntry changelog.ChangelogEntry, tmpl *template.Template) error {
	existingContent, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read existing changelog: %w", err)
	}

	updatedContent, err := insertEntryIntoChangelog(string(existingContent), newEntry, tmpl)
	if err != nil {
		return err
	}

	if err := fsutil.WriteFile(path, []byte(updatedContent)); err != nil {
		return fmt.Errorf("failed to write updated changelog: %w", err)
	}

	return nil
}

// renderEntries renders changelog entries using the given template (or default if nil).
func (cs *ChangelogService) renderEntries(entries []changelog.ChangelogEntry, tmpl *template.Template) (string, error) {
	if tmpl == nil {
		tmpl = changelog.DefaultTemplate()
	}
	result, err := changelog.Render(tmpl, changelog.NewChangelogData("", entries))
	if err != nil {
		return "", fmt.Errorf("failed to render changelog: %w", err)
	}
	return result, nil
}

// Reformat parses the changelog at the given path and re-renders it through the active template.
// Returns the reformatted content as a string. Does not write to disk — the caller handles I/O.
func (cs *ChangelogService) Reformat(path string, tmpl *template.Template) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read changelog: %w", err)
	}

	parsed, err := changelog.Parse(string(content))
	if err != nil {
		return "", fmt.Errorf("failed to parse changelog: %w", err)
	}

	if tmpl == nil {
		tmpl = changelog.DefaultTemplate()
	}

	data := changelog.NewChangelogData(parsed.Header, parsed.Entries)
	result, err := changelog.Render(tmpl, data)
	if err != nil {
		return "", fmt.Errorf("failed to render changelog: %w", err)
	}

	reparsed, err := changelog.Parse(result)
	if err != nil {
		return "", fmt.Errorf("reformatted changelog failed verification: %w", err)
	}
	if len(reparsed.Entries) != len(parsed.Entries) {
		return "", fmt.Errorf("reformat would lose data: input has %d entries, output has %d", len(parsed.Entries), len(reparsed.Entries))
	}

	for i := range parsed.Entries {
		for name, commits := range parsed.Entries[i].Sections {
			if got := len(reparsed.Entries[i].Sections[name]); got != len(commits) {
				return "", fmt.Errorf("reformat would lose data: section %q has %d commits, output has %d", name, len(commits), got)
			}
		}
	}

	return result, nil
}

// firstVersionHeading matches the first "## [" heading line in a changelog.
var firstVersionHeading = regexp.MustCompile(`(?m)^## \[`)

// insertEntryIntoChangelog renders only the new entry and splices it into the
// existing text before the first version heading (or at the end of the header
// when there is none). Every other byte of the existing content is untouched.
// Returns an error if the version already exists.
func insertEntryIntoChangelog(existingContent string, newEntry changelog.ChangelogEntry, tmpl *template.Template) (string, error) {
	parsed, err := changelog.Parse(existingContent)
	if err != nil {
		return "", fmt.Errorf("failed to parse existing changelog: %w", err)
	}

	for _, entry := range parsed.Entries {
		if entry.Version != nil && newEntry.Version != nil && entry.Version.String() == newEntry.Version.String() {
			return "", fmt.Errorf("version %s already exists in changelog", newEntry.Version.String())
		}
	}

	if tmpl == nil {
		tmpl = changelog.DefaultTemplate()
	}
	data := changelog.NewChangelogData("", []changelog.ChangelogEntry{newEntry})
	data.Header = ""
	rendered, err := changelog.Render(tmpl, data)
	if err != nil {
		return "", fmt.Errorf("failed to render changelog: %w", err)
	}
	rendered = strings.TrimRight(rendered, "\n") + "\n\n"

	if loc := firstVersionHeading.FindStringIndex(existingContent); loc != nil {
		return existingContent[:loc[0]] + rendered + existingContent[loc[0]:], nil
	}
	if strings.TrimSpace(existingContent) == "" {
		return changelog.NewChangelogData("", nil).Header + rendered, nil
	}
	return strings.TrimRight(existingContent, "\n") + "\n\n" + rendered, nil
}
