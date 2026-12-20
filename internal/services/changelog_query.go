package services

import (
	"fmt"
	"os"
	"sort"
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

// FindRange reads and parses the changelog at path, then returns the entries from `to` down to
// `from` (inclusive), newest first by semantic version even when the file keeps them oldest
// first. A bound may be a label or Unreleased and is kept; unversioned entries between the
// bounds are not. Both bounds must exist and be in order (a version range is judged by
// version, any other by position in the file).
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

	lo, hi := min(toIdx, fromIdx), max(toIdx, fromIdx)
	var result []changelog.ChangelogEntry
	for i := lo; i <= hi; i++ {
		// Versioned entries in between are listed; labels and Unreleased only when named as a bound.
		if e := parsed.Entries[i]; e.Version != nil || i == fromIdx || i == toIdx {
			result = append(result, e)
		}
	}
	// Newest first whatever order the file keeps: Unreleased, then versions by
	// precedence, then labels (they have no version to compare, so file order).
	rank := func(e changelog.ChangelogEntry) int {
		switch {
		case e.Version != nil:
			return 1
		case e.Label == "":
			return 0
		}
		return 2
	}
	sort.SliceStable(result, func(i, j int) bool {
		if ri, rj := rank(result[i]), rank(result[j]); ri != rj || ri != 1 {
			return ri < rj
		}
		return result[i].Version.IsGreaterThan(result[j].Version)
	})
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
