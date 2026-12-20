package services

import (
	"fmt"
	"os"
	"strings"

	"github.com/myerscode/ship/internal/changelog"
	"github.com/myerscode/ship/internal/version"
)

// FindVersion reads and parses the changelog at path, then returns the entry matching the given version string.
func (cs *ChangelogService) FindVersion(path string, versionStr string) (*changelog.ChangelogEntry, error) {
	parsed, err := cs.parseFile(path)
	if err != nil {
		return nil, err
	}
	// Normalize input to handle "v" prefix
	normalized := version.Normalize(versionStr)
	for i := range parsed.Entries {
		entry := &parsed.Entries[i]
		if entry.Version != nil && entry.Version.String() == normalized {
			return entry, nil
		}
	}
	// Non-semver headings (labels) and Unreleased are matched by their heading text.
	for i := range parsed.Entries {
		entry := &parsed.Entries[i]
		if entry.Version == nil && (strings.EqualFold(entry.DisplayVersion(), strings.TrimSpace(versionStr))) {
			return entry, nil
		}
	}
	return nil, fmt.Errorf("version %s not found in changelog", versionStr)
}

// FindLatest reads and parses the changelog at path, then returns the highest versioned entry.
// Unreleased and label entries are skipped.
func (cs *ChangelogService) FindLatest(path string) (*changelog.ChangelogEntry, error) {
	parsed, err := cs.parseFile(path)
	if err != nil {
		return nil, err
	}
	var latest *changelog.ChangelogEntry
	for i := range parsed.Entries {
		e := &parsed.Entries[i]
		if e.Version != nil && (latest == nil || e.Version.IsGreaterThan(latest.Version)) {
			latest = e
		}
	}
	if latest == nil {
		return nil, fmt.Errorf("no versioned entries found in changelog")
	}
	return latest, nil
}

// FindRange reads and parses the changelog at path, then returns the versioned entries from `to`
// down to `from` (inclusive). Entries are ordered newest-first in the changelog, so `to` is the
// newer version (appears first) and `from` the older one. Both bounds must exist and be in that order.
func (cs *ChangelogService) FindRange(path string, fromStr string, toStr string) ([]changelog.ChangelogEntry, error) {
	parsed, err := cs.parseFile(path)
	if err != nil {
		return nil, err
	}

	indexOf := func(s string) int {
		normalized := version.Normalize(s)
		for i, e := range parsed.Entries {
			if e.Version != nil && e.Version.String() == normalized {
				return i
			}
		}
		for i, e := range parsed.Entries {
			if e.Version == nil && strings.EqualFold(e.DisplayVersion(), strings.TrimSpace(s)) {
				return i
			}
		}
		return -1
	}

	fromIdx, toIdx := indexOf(fromStr), indexOf(toStr)
	if fromIdx < 0 {
		return nil, fmt.Errorf("version %s not found in changelog", fromStr)
	}
	if toIdx < 0 {
		return nil, fmt.Errorf("version %s not found in changelog", toStr)
	}
	from, to := parsed.Entries[fromIdx], parsed.Entries[toIdx]
	reversed := toIdx > fromIdx
	if from.Version != nil && to.Version != nil {
		reversed = to.Version.IsLessThan(from.Version)
	}
	if reversed {
		return nil, fmt.Errorf("range %s..%s is reversed: %s is older than %s", fromStr, toStr, toStr, fromStr)
	}

	var result []changelog.ChangelogEntry
	for _, e := range parsed.Entries[min(toIdx, fromIdx) : max(toIdx, fromIdx)+1] {
		if e.Version != nil {
			result = append(result, e)
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("no entries found between %s and %s", fromStr, toStr)
	}
	return result, nil
}

// parseFile reads and parses a changelog file at the given path.
func (cs *ChangelogService) parseFile(path string) (*changelog.Changelog, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read changelog: %w", err)
	}
	parsed, err := changelog.Parse(string(content))
	if err != nil {
		return nil, fmt.Errorf("failed to parse changelog: %w", err)
	}
	for i := range parsed.Entries {
		parsed.Entries[i].ResolveRef(parsed.Footer)
	}
	return parsed, nil
}
