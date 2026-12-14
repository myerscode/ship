package services

import (
	"fmt"
	"os"
	"strings"

	"ship/internal/changelog"
	"ship/internal/version"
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

// FindLatest reads and parses the changelog at path, then returns the first (newest) versioned entry.
// Unreleased entries are skipped.
func (cs *ChangelogService) FindLatest(path string) (*changelog.ChangelogEntry, error) {
	parsed, err := cs.parseFile(path)
	if err != nil {
		return nil, err
	}
	// Skip Unreleased entries, find first versioned entry
	for i := range parsed.Entries {
		if parsed.Entries[i].Version != nil {
			return &parsed.Entries[i], nil
		}
	}
	return nil, fmt.Errorf("no versioned entries found in changelog")
}

// FindRange reads and parses the changelog at path, then returns entries between from and to versions (inclusive).
// Entries are ordered newest-first in the changelog, so `to` is the newer version (appears first)
// and `from` is the older version (appears later).
func (cs *ChangelogService) FindRange(path string, fromStr string, toStr string) ([]changelog.ChangelogEntry, error) {
	parsed, err := cs.parseFile(path)
	if err != nil {
		return nil, err
	}

	// Normalize inputs to handle "v" prefix
	normalizedFrom := version.Normalize(fromStr)
	normalizedTo := version.Normalize(toStr)

	var result []changelog.ChangelogEntry
	inRange := false

	for _, entry := range parsed.Entries {
		if entry.Version == nil {
			continue
		}
		vStr := entry.Version.String()

		if vStr == normalizedTo {
			inRange = true
		}
		if inRange {
			result = append(result, entry)
		}
		if vStr == normalizedFrom {
			break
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
	return parsed, nil
}
