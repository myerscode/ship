package services

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"text/template"

	"github.com/myerscode/ship/internal/changelog"
	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/support/config"
	"github.com/myerscode/ship/internal/support/fsutil"
	"github.com/myerscode/ship/internal/support/logger"
	"github.com/myerscode/ship/internal/version"
)

// ErrAlreadyExists is returned (wrapped) when a version to add is already in the changelog.
var ErrAlreadyExists = errors.New("already exists in changelog")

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

	entries, err := cs.updateEntries(op.OutputPath, upcomingVersion)
	if err != nil {
		return "", fmt.Errorf("failed to generate entry for preview: %w", err)
	}

	return cs.previewUpdatedChangelog(op.OutputPath, entries, tmpl)
}

// ExecuteOperation executes the changelog operation.
// If upcomingVersion is nil, it uses the latest tag; otherwise the upcoming version.
// If tmpl is nil, the default template is used.
func (cs *ChangelogService) ExecuteOperation(op *ChangelogOperation, upcomingVersion *version.Version, tmpl *template.Template) error {
	if op.Type == "update" {
		entries, err := cs.updateEntries(op.OutputPath, upcomingVersion)
		if err != nil {
			return fmt.Errorf("failed to generate entry: %w", err)
		}

		err = cs.updateExistingChangelog(op.OutputPath, entries, tmpl)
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

// updateEntries returns the entries (newest first) an update should add. For an
// upcoming version that is the one new entry. Otherwise it is every tag newer
// than the newest versioned entry in the file that the file does not have yet,
// falling back to the latest tag (so "already exists" is still reported) when
// there is nothing newer. A file with no versioned entry gets every tag.
func (cs *ChangelogService) updateEntries(path string, upcomingVersion *version.Version) ([]changelog.ChangelogEntry, error) {
	if upcomingVersion != nil {
		entry, err := cs.generator.GenerateForUpcomingVersion(upcomingVersion)
		if err != nil {
			return nil, err
		}
		return []changelog.ChangelogEntry{*entry}, nil
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read existing changelog: %w", err)
	}
	existing, err := changelog.ParseQuiet(string(content))
	if err != nil {
		return nil, fmt.Errorf("failed to parse existing changelog: %w", err)
	}
	var newest *version.Version
	present := map[string]bool{}
	for _, e := range existing.Entries {
		if e.Version == nil {
			continue
		}
		present[e.Version.String()] = true
		if newest == nil || e.Version.IsGreaterThan(newest) {
			newest = e.Version
		}
	}
	// With no versioned entry (only Unreleased, or empty) every tag is missing.
	missing, err := cs.generator.GenerateForTagsAfter(newest, present)
	if err != nil {
		return nil, err
	}
	if len(missing) > 0 {
		return missing, nil
	}
	entry, err := cs.generator.GenerateForLatestTag()
	if err != nil {
		return nil, err
	}
	return []changelog.ChangelogEntry{*entry}, nil
}

// HasVersionedEntry reports whether the changelog at path has an entry with a
// semantic version (an Unreleased-only or empty file has none).
func (cs *ChangelogService) HasVersionedEntry(path string) bool {
	parsed, err := cs.parseFile(path)
	if err != nil {
		return false
	}
	for _, e := range parsed.Entries {
		if e.Version != nil {
			return true
		}
	}
	return false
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
func (cs *ChangelogService) previewUpdatedChangelog(path string, newEntries []changelog.ChangelogEntry, tmpl *template.Template) (string, error) {
	existingContent, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read existing changelog: %w", err)
	}

	return insertEntriesIntoChangelog(string(existingContent), newEntries, tmpl)
}

// updateExistingChangelog reads existing changelog and prepends new entry
func (cs *ChangelogService) updateExistingChangelog(path string, newEntries []changelog.ChangelogEntry, tmpl *template.Template) error {
	existingContent, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read existing changelog: %w", err)
	}

	updatedContent, err := insertEntriesIntoChangelog(string(existingContent), newEntries, tmpl)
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

	data := changelog.NewChangelogData(parsed.Header, parsed.Entries).WithFooter(parsed.Footer)
	result, err := changelog.Render(tmpl, data)
	if err != nil {
		return "", fmt.Errorf("failed to render changelog: %w", err)
	}

	if err := changelog.VerifyNoLoss(parsed, string(content), result); err != nil {
		return "", err
	}

	return parsed.Restore(result), nil
}

// insertEntryIntoChangelog is insertEntriesIntoChangelog for a single entry.
func insertEntryIntoChangelog(existingContent string, newEntry changelog.ChangelogEntry, tmpl *template.Template) (string, error) {
	return insertEntriesIntoChangelog(existingContent, []changelog.ChangelogEntry{newEntry}, tmpl)
}

// insertEntriesIntoChangelog renders only the new entries (newest first) and
// splices them in below any Unreleased entry and above the newest released one,
// or before the link footer / at the end when the file has no released entry.
// Every other byte of the existing content is untouched. It returns an error,
// before anything can be written, if a version already exists or if the
// template does not produce a heading the parser recognises (which would make
// the next update insert a duplicate).
func insertEntriesIntoChangelog(existingContent string, newEntries []changelog.ChangelogEntry, tmpl *template.Template) (string, error) {
	parsed, err := changelog.Parse(existingContent)
	if err != nil {
		return "", fmt.Errorf("failed to parse existing changelog: %w", err)
	}

	for _, newEntry := range newEntries {
		for _, entry := range parsed.Entries {
			if entry.Version != nil && newEntry.Version != nil && entry.Version.String() == newEntry.Version.String() {
				return "", fmt.Errorf("version %s %w", newEntry.Version.String(), ErrAlreadyExists)
			}
		}
	}

	if tmpl == nil {
		tmpl = changelog.DefaultTemplate()
	}
	data := changelog.NewChangelogData("", newEntries)
	data.Header = ""
	rendered, err := changelog.Render(tmpl, data)
	if err != nil {
		return "", fmt.Errorf("failed to render changelog: %w", err)
	}

	check, err := changelog.ParseQuiet(rendered)
	if err != nil {
		return "", fmt.Errorf("failed to read back rendered entry: %w", err)
	}
	if len(check.Entries) != len(newEntries) {
		return "", fmt.Errorf("the template does not render a version heading ship can recognise (use e.g. \"## [{{.Version}}]\"); refusing to write because the next update would add a duplicate")
	}
	for i, e := range check.Entries {
		if e.DisplayVersion() != newEntries[i].DisplayVersion() {
			return "", fmt.Errorf("the template renders heading %q where %q was expected; refusing to write", e.DisplayVersion(), newEntries[i].DisplayVersion())
		}
	}

	rendered = changelog.ToEOL(strings.TrimRight(rendered, "\n")+"\n\n", parsed.EOL)
	if strings.TrimSpace(existingContent) == "" {
		return parsed.Restore(changelog.NewChangelogData("", nil).Header) + rendered, nil
	}
	merged := spliceEntries(parsed, existingContent, rendered)
	if err := verifyMerged(parsed, merged, newEntries); err != nil {
		return "", err
	}
	return merged, nil
}

// verifyMerged re-parses the merged file and requires every entry it had before
// plus every new one to be found, so a splice can never hide older versions.
func verifyMerged(before *changelog.Changelog, merged string, added []changelog.ChangelogEntry) error {
	after, err := changelog.ParseQuiet(merged)
	if err != nil {
		return fmt.Errorf("refusing to write: the updated changelog cannot be read back: %w", err)
	}
	want := map[string]int{}
	for _, e := range before.Entries {
		want[e.DisplayVersion()]++
	}
	for _, e := range added {
		want[e.DisplayVersion()]++
	}
	for _, e := range after.Entries {
		want[e.DisplayVersion()]--
	}
	for v, n := range want {
		if n > 0 {
			return fmt.Errorf("refusing to write: entry %s would no longer be readable in the updated changelog", v)
		}
	}
	return nil
}

// spliceEntries inserts rendered at the insertion point of the existing content.
func spliceEntries(parsed *changelog.Changelog, existingContent, rendered string) string {

	at := insertionOffset(parsed, existingContent)
	before, after := existingContent[:at], existingContent[at:]
	if after == "" {
		rendered = strings.TrimRight(rendered, "\r\n") + parsed.EOL
	}
	if strings.Trim(before, "\uFEFF") != "" {
		// Keep exactly one blank line between the preceding text and the new entry.
		trimmed := strings.TrimRight(before, "\r\n")
		if missing := 2 - strings.Count(before[len(trimmed):], "\n"); missing > 0 {
			before += strings.Repeat(parsed.EOL, missing)
		}
	}
	return before + rendered + after
}

// insertionOffset is where new entries go: just above the newest released
// entry (so an Unreleased entry stays on top), else before the link footer, else the end.
// The offsets come from the parser's own tokens, so a "## [x]" line inside a
// fenced code block is never mistaken for an entry.
func insertionOffset(parsed *changelog.Changelog, content string) int {
	for _, e := range parsed.Entries {
		if e.Version != nil || e.Label != "" {
			return e.Offset
		}
	}
	if parsed.FooterOffset >= 0 {
		return parsed.FooterOffset
	}
	return len(content)
}
