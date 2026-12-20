package services

import (
	"errors"
	"fmt"
	"os"
	"sort"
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

// OperationType is the kind of changelog operation.
type OperationType string

// The operation types DetermineOperation returns.
const (
	OpCreate     OperationType = "create"
	OpUpdate     OperationType = "update"
	OpRegenerate OperationType = "regenerate"
)

// ChangelogOperation represents the type of changelog operation
type ChangelogOperation struct {
	Type         OperationType
	OutputPath   string
	Entries      []changelog.ChangelogEntry
	VersionCount int

	// prepared is the update computed by GeneratePreview, reused by
	// ExecuteOperation while the file is unchanged so git runs once.
	prepared *preparedUpdate
}

// preparedUpdate is a computed update and what it was computed from.
type preparedUpdate struct {
	upcoming string
	existing string
	merged   string
}

// DetermineOperation determines what type of changelog operation to perform
func (cs *ChangelogService) DetermineOperation(outputPath string, regenerate bool) (*ChangelogOperation, error) {
	changelogExists := fsutil.Exists(outputPath)

	var entries []changelog.ChangelogEntry
	var operation OperationType

	if !changelogExists || regenerate {
		// Generate full changelog
		if regenerate {
			operation = OpRegenerate
		} else {
			operation = OpCreate
		}

		logger.Info("Generating full changelog", "operation", string(operation))
		var err error
		entries, err = cs.generator.GenerateForAllTags()
		if err != nil {
			return nil, fmt.Errorf("failed to generate changelog for all tags: %w", err)
		}
	} else {
		// Update existing changelog with latest tag
		operation = OpUpdate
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
// If upcomingVersion is nil, it previews every tag the file lacks; otherwise the upcoming version.
// If tmpl is nil, the default template is used.
func (cs *ChangelogService) GeneratePreview(op *ChangelogOperation, upcomingVersion *version.Version, tmpl *template.Template) (string, error) {
	if op.Type != OpUpdate {
		entries, err := cs.entriesWithUpcoming(op.Entries, upcomingVersion)
		if err != nil {
			return "", err
		}
		return cs.renderEntries(entries, tmpl)
	}
	return cs.mergedUpdate(op, upcomingVersion, tmpl)
}

// ExecuteOperation executes the changelog operation.
// If upcomingVersion is nil, it uses every tag the file lacks; otherwise the upcoming version.
// If tmpl is nil, the default template is used.
func (cs *ChangelogService) ExecuteOperation(op *ChangelogOperation, upcomingVersion *version.Version, tmpl *template.Template) error {
	if op.Type == OpUpdate {
		merged, err := cs.mergedUpdate(op, upcomingVersion, tmpl)
		if err != nil {
			return fmt.Errorf("failed to update existing changelog: %w", err)
		}
		if err := fsutil.WriteFile(op.OutputPath, []byte(merged)); err != nil {
			return fmt.Errorf("failed to update existing changelog: failed to write updated changelog: %w", err)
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

// mergedUpdate returns the existing file with the update's entries spliced in.
// The result is kept on op and reused while the file is unchanged, so a
// preview followed by an execute reads git and parses the file once.
func (cs *ChangelogService) mergedUpdate(op *ChangelogOperation, upcomingVersion *version.Version, tmpl *template.Template) (string, error) {
	raw, err := os.ReadFile(op.OutputPath)
	if err != nil {
		return "", fmt.Errorf("failed to read existing changelog: %w", err)
	}
	existing, key := string(raw), ""
	if upcomingVersion != nil {
		key = upcomingVersion.String()
	}
	if p := op.prepared; p != nil && p.upcoming == key && p.existing == existing {
		return p.merged, nil
	}
	parsed, err := changelog.Parse(existing)
	if err != nil {
		return "", fmt.Errorf("failed to parse existing changelog: %w", err)
	}
	entries, err := cs.updateEntries(parsed, upcomingVersion)
	if err != nil {
		return "", err
	}
	merged, err := insertParsedEntries(parsed, existing, entries, tmpl)
	if err != nil {
		return "", err
	}
	op.prepared = &preparedUpdate{upcoming: key, existing: existing, merged: merged}
	return merged, nil
}

// updateEntries returns the entries (newest first) an update should add: the
// one new entry for an upcoming version, otherwise every reachable tag the file
// has no entry for, wherever it sorts. It returns ErrAlreadyExists when the
// file has them all.
func (cs *ChangelogService) updateEntries(existing *changelog.Changelog, upcomingVersion *version.Version) ([]changelog.ChangelogEntry, error) {
	if upcomingVersion != nil {
		entry, err := cs.generator.GenerateForUpcomingVersion(upcomingVersion)
		if err != nil {
			return nil, err
		}
		return []changelog.ChangelogEntry{*entry}, nil
	}

	present := map[string]bool{}
	for _, e := range existing.Entries {
		if v := e.ComparableVersion(); v != nil {
			present[v.String()] = true
		}
	}
	missing, err := cs.generator.GenerateForMissingTags(present)
	if err != nil {
		return nil, err
	}
	if len(missing) == 0 {
		return nil, fmt.Errorf("every tag %w", ErrAlreadyExists)
	}
	return missing, nil
}

// HasVersionedEntry reports whether the changelog at path has an entry with a
// semantic version (an Unreleased-only or empty file has none). A file that
// cannot be read or parsed is an error, not "no entry".
func (cs *ChangelogService) HasVersionedEntry(path string) (bool, error) {
	parsed, err := cs.parseFile(path)
	if err != nil {
		return false, err
	}
	for _, e := range parsed.Entries {
		if e.Version != nil {
			return true, nil
		}
	}
	return false, nil
}

// entriesWithUpcoming adds an entry for upcomingVersion (commits since the
// latest tag) at the front of entries when it is non-nil and not already present.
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
	if parsed.Header == "" {
		data.Header = "" // a file without a preamble stays without one
	}
	result, err := changelog.Render(tmpl, data)
	if err != nil {
		return "", fmt.Errorf("failed to render changelog: %w", err)
	}

	if parsed.Trailer != "" {
		result = strings.TrimRight(result, "\n") + "\n\n" + parsed.Trailer + "\n"
	}

	if err := changelog.VerifyNoLoss(parsed, string(content), result); err != nil {
		return "", err
	}

	return parsed.Restore(result), nil
}

// insertEntriesIntoChangelog renders the new entries and splices each in at its
// sorted position (descending version) below any Unreleased entry, or before
// the link footer / at the end when it is older than every entry. Every other
// byte of the existing content is untouched. It returns an error, before
// anything can be written, if a version already exists or if the template does
// not produce a heading the parser recognises (which would make the next
// update insert a duplicate).
func insertEntriesIntoChangelog(existingContent string, newEntries []changelog.ChangelogEntry, tmpl *template.Template) (string, error) {
	parsed, err := changelog.Parse(existingContent)
	if err != nil {
		return "", fmt.Errorf("failed to parse existing changelog: %w", err)
	}
	return insertParsedEntries(parsed, existingContent, newEntries, tmpl)
}

// insertParsedEntries is insertEntriesIntoChangelog for content already parsed.
func insertParsedEntries(parsed *changelog.Changelog, existingContent string, newEntries []changelog.ChangelogEntry, tmpl *template.Template) (string, error) {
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
	if strings.TrimSpace(strings.TrimPrefix(existingContent, "\uFEFF")) == "" {
		rendered, err := renderChecked(tmpl, newEntries, parsed.EOL)
		if err != nil {
			return "", err
		}
		return parsed.Restore(changelog.NewChangelogData("", nil).Header) + rendered, nil
	}

	// Group the entries by insertion point, keeping their newest-first order.
	var offsets []int
	groups := map[int][]changelog.ChangelogEntry{}
	for _, e := range newEntries {
		at := insertionOffset(parsed, existingContent, e.ComparableVersion())
		if _, ok := groups[at]; !ok {
			offsets = append(offsets, at)
		}
		groups[at] = append(groups[at], e)
	}
	// Splice from the end of the file backwards so earlier offsets stay valid.
	sort.Sort(sort.Reverse(sort.IntSlice(offsets)))
	merged := existingContent
	for _, at := range offsets {
		rendered, err := renderChecked(tmpl, groups[at], parsed.EOL)
		if err != nil {
			return "", err
		}
		merged = spliceEntries(parsed, merged, at, rendered)
	}
	if err := verifyMerged(parsed, merged, newEntries); err != nil {
		return "", err
	}
	return merged, nil
}

// renderChecked renders entries (no header) and checks the parser reads the
// same headings back, so a template that hides them cannot cause duplicates.
func renderChecked(tmpl *template.Template, entries []changelog.ChangelogEntry, eol string) (string, error) {
	data := changelog.NewChangelogData("", entries)
	data.Header = ""
	rendered, err := changelog.Render(tmpl, data)
	if err != nil {
		return "", fmt.Errorf("failed to render changelog: %w", err)
	}
	check, err := changelog.ParseQuiet(rendered)
	if err != nil {
		return "", fmt.Errorf("failed to read back rendered entry: %w", err)
	}
	if len(check.Entries) != len(entries) {
		return "", fmt.Errorf("the template does not render a version heading ship can recognise (use e.g. \"## [{{.Version}}]\"); refusing to write because the next update would add a duplicate")
	}
	for i, e := range check.Entries {
		if e.DisplayVersion() != entries[i].DisplayVersion() {
			return "", fmt.Errorf("the template renders heading %q where %q was expected; refusing to write", e.DisplayVersion(), entries[i].DisplayVersion())
		}
	}
	return changelog.ToEOL(strings.TrimRight(rendered, "\n")+"\n\n", eol), nil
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

// spliceEntries inserts rendered at byte offset at of the content.
func spliceEntries(parsed *changelog.Changelog, content string, at int, rendered string) string {
	before, after := content[:at], content[at:]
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

// insertionOffset is where an entry for v goes: just above the first released
// entry older than it (so an Unreleased entry stays on top and the order stays
// newest-first), else before the link footer, else the end. A nil v goes above
// the newest released entry. The offsets come from the parser's own tokens, so
// a "## [x]" line inside a fenced code block is never mistaken for an entry.
// An entry with a label that is not version-like is treated as older than v.
func insertionOffset(parsed *changelog.Changelog, content string, v *version.Version) int {
	for _, e := range parsed.Entries {
		if e.Version == nil && e.Label == "" {
			continue // Unreleased
		}
		cv := e.ComparableVersion()
		if v == nil || cv == nil || v.IsGreaterThan(cv) {
			return e.Offset
		}
	}
	if parsed.FooterOffset >= 0 {
		return parsed.FooterOffset
	}
	if parsed.TrailerOffset >= 0 {
		return parsed.TrailerOffset
	}
	return len(content)
}
