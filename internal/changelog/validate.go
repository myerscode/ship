package changelog

import (
	"fmt"
	"sort"
	"strings"

	"github.com/myerscode/ship/internal/version"
)

// ValidationIssue represents a single validation problem found.
type ValidationIssue struct {
	Type    string // "sort_order", "duplicate", "empty_section", "missing_date", "unparseable_date", "missing_entry"
	Message string
}

// ValidationResult holds the results of changelog validation.
type ValidationResult struct {
	EntryCount int
	Issues     []ValidationIssue
}

// HasIssues returns true if validation found problems.
func (vr *ValidationResult) HasIssues() bool {
	return len(vr.Issues) > 0
}

// Validate checks a parsed changelog for structural issues.
func Validate(cl *Changelog) *ValidationResult {
	result := &ValidationResult{
		EntryCount: len(cl.Entries),
	}

	checkSortOrder(cl, result)
	checkDuplicateVersions(cl, result)
	checkEmptySections(cl, result)
	checkDates(cl, result)

	return result
}

// checkSortOrder verifies that versioned entries are ordered newest-first.
// Entries without a Version (e.g. Unreleased) are skipped.
func checkSortOrder(cl *Changelog, result *ValidationResult) {
	var prev *ChangelogEntry
	for i := range cl.Entries {
		entry := &cl.Entries[i]
		if entry.Version == nil {
			continue
		}
		if prev != nil && prev.Version.IsLessThan(entry.Version) {
			result.Issues = append(result.Issues, ValidationIssue{
				Type:    "sort_order",
				Message: fmt.Sprintf("Versions not sorted: %s appears before %s", prev.Version.String(), entry.Version.String()),
			})
		}
		prev = entry
	}
}

// checkDuplicateVersions reports any heading that appears more than once,
// whether a version, a label or Unreleased (compared case-insensitively).
func checkDuplicateVersions(cl *Changelog, result *ValidationResult) {
	seen := make(map[string]bool)
	for _, entry := range cl.Entries {
		label := entry.DisplayVersion()
		key := strings.ToLower(label)
		if v := entry.ComparableVersion(); v != nil {
			key = v.String()
		}
		if seen[key] {
			result.Issues = append(result.Issues, ValidationIssue{
				Type:    "duplicate",
				Message: fmt.Sprintf("Duplicate version entry: %s", label),
			})
		}
		seen[key] = true
	}
}

// checkEmptySections reports any section that has a heading but no items.
func checkEmptySections(cl *Changelog, result *ValidationResult) {
	for _, entry := range cl.Entries {
		versionLabel := entry.DisplayVersion()
		names := make([]string, 0, len(entry.Sections))
		for name := range entry.Sections {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, section := range names {
			if len(entry.Sections[section]) == 0 {
				result.Issues = append(result.Issues, ValidationIssue{
					Type:    "empty_section",
					Message: fmt.Sprintf("Empty section %q in version %s", section, versionLabel),
				})
			}
		}
	}
}

// checkDates verifies that versioned entries have a present and parseable date.
// Entries without a Version (Unreleased) are skipped.
func checkDates(cl *Changelog, result *ValidationResult) {
	for _, entry := range cl.Entries {
		if entry.Version == nil {
			continue
		}
		vStr := entry.Version.String()

		if entry.Date == "" {
			result.Issues = append(result.Issues, ValidationIssue{
				Type:    "missing_date",
				Message: fmt.Sprintf("Version %s is missing a date", vStr),
			})
			continue
		}

		if !isParseableDate(entry.Date) {
			result.Issues = append(result.Issues, ValidationIssue{
				Type:    "unparseable_date",
				Message: fmt.Sprintf("Version %s has an unparseable date: %q", vStr, entry.Date),
			})
		}
	}
}

// isParseableDate reports whether date reads with any layout the parser accepts.
func isParseableDate(date string) bool {
	_, ok := parseDate(date)
	return ok
}

// ValidateWithTags performs tag cross-reference validation in addition to structural checks.
// tags is a list of git tags (versions) to compare against the changelog entries.
func ValidateWithTags(cl *Changelog, tags []*version.Version) *ValidationResult {
	result := Validate(cl)
	checkTagCoverage(cl, tags, result)
	return result
}

// checkTagCoverage reports tagged versions that have no corresponding changelog entry.
func checkTagCoverage(cl *Changelog, tags []*version.Version, result *ValidationResult) {
	// Build a set of version strings from changelog entries
	changelogVersions := make(map[string]bool)
	for _, entry := range cl.Entries {
		if v := entry.ComparableVersion(); v != nil {
			changelogVersions[v.String()] = true
		}
	}

	// Check each tag for a matching changelog entry
	for _, tag := range tags {
		if !changelogVersions[tag.String()] {
			result.Issues = append(result.Issues, ValidationIssue{
				Type:    "missing_entry",
				Message: fmt.Sprintf("Version %s is missing from changelog (tag exists)", tag.String()),
			})
		}
	}
}
