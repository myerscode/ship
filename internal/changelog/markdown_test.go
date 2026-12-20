package changelog

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/version"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// renderDefault renders entries newest-first (Unreleased on top) through the
// default template, the way a regenerated changelog is written.
func renderDefault(entries []ChangelogEntry) string {
	entries = append([]ChangelogEntry(nil), entries...)
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Version == nil {
			return entries[j].Version != nil
		}
		return entries[j].Version != nil && entries[i].Version.IsGreaterThan(entries[j].Version)
	})
	out, err := Render(DefaultTemplate(), NewChangelogData("", entries))
	if err != nil {
		panic(err)
	}
	return out
}

func TestRenderDefault(t *testing.T) {
	entries := []ChangelogEntry{
		{
			Version: version.New(1, 0, 0),
			Date:    "2023-11-01",
			Sections: map[string][]git.ConventionalCommit{
				"New Features": {{Type: "feat", Description: "initial release", Hash: "abc12345"}},
			},
		},
		{
			Version: version.New(1, 1, 0),
			Date:    "2023-12-01",
			Sections: map[string][]git.ConventionalCommit{
				"New Features": {{Type: "feat", Description: "add new feature", Hash: "def67890"}},
			},
		},
	}

	result := renderDefault(entries)

	assert.Contains(t, result, "# Changelog")
	assert.Contains(t, result, "Keep a Changelog")
	assert.Contains(t, result, "Semantic Versioning")

	// Newer version comes first
	v110Index := strings.Index(result, "## [1.1.0]")
	v100Index := strings.Index(result, "## [1.0.0]")
	assert.True(t, v110Index < v100Index, "Newer version should come first")
}

// **Validates: Requirements FR-1.9**
//
// Round-trip property: Parse(renderDefault(entries)) produces equivalent entries to the input.
// Fields that are lost in the round-trip (not rendered in markdown):
//   - Type (not rendered)
//   - Author, AuthorEmail, Date on commits (not rendered)
//
// Fields that survive the round-trip:
//   - Version, Date, Section names, Description, Scope, Hash, Body

// makeEntry is a helper to create a ChangelogEntry with given version, date, and sections.
func makeEntry(ver string, date string, sections map[string][]git.ConventionalCommit) ChangelogEntry {
	v, _ := version.Parse(ver)
	return ChangelogEntry{
		Version:  v,
		Date:     date,
		Sections: sections,
	}
}

// assertRoundTrip formats entries to markdown, parses it back, and asserts equivalence.
func assertRoundTrip(t *testing.T, name string, entries []ChangelogEntry) {
	t.Helper()

	// Format to markdown
	markdown := renderDefault(entries)

	// Parse back
	parsed, err := Parse(markdown)
	require.NoError(t, err, "Parse failed for case: %s", name)

	// Compare entry count
	require.Equal(t, versionsOf(entries), versionsOf(parsed.Entries),
		"entries mismatch for case: %s", name)

	// renderDefault sorts entries newest-first, so we need to compare in that order.
	// Sort our input the same way for comparison.
	sorted := make([]ChangelogEntry, len(entries))
	copy(sorted, entries)
	// renderDefault already sorted the entries slice in-place (it uses sort.Slice),
	// so `entries` is now sorted newest-first. Compare directly.

	for i, expected := range entries {
		actual := parsed.Entries[i]

		// Version
		if expected.Version != nil {
			require.NotNil(t, actual.Version, "case %s entry %d: expected version %s, got nil", name, i, expected.Version.String())
			assert.Equal(t, expected.Version.String(), actual.Version.String(),
				"case %s entry %d: version mismatch", name, i)
		}

		// Date
		assert.Equal(t, expected.Date, actual.Date,
			"case %s entry %d: date mismatch", name, i)

		// Section names
		assert.ElementsMatch(t, sectionNames(expected.Sections), sectionNames(actual.Sections),
			"case %s entry %d: sections mismatch", name, i)

		for sectionName, expectedCommits := range expected.Sections {
			actualCommits, ok := actual.Sections[sectionName]
			require.True(t, ok, "case %s entry %d: missing section %q", name, i, sectionName)

			// Same number of commits per section
			require.Equal(t, commitDescriptions(expectedCommits), commitDescriptions(actualCommits),
				"case %s entry %d section %q: commits mismatch", name, i, sectionName)

			for j, ec := range expectedCommits {
				ac := actualCommits[j]

				// Description
				assert.Equal(t, ec.Description, ac.Description,
					"case %s entry %d section %q commit %d: description mismatch", name, i, sectionName, j)

				// Scope
				assert.Equal(t, ec.Scope, ac.Scope,
					"case %s entry %d section %q commit %d: scope mismatch", name, i, sectionName, j)

				// Hash — The default template renders first 8 chars, parser reads them back
				if len(ec.Hash) >= 8 {
					assert.Equal(t, ec.Hash[:8], ac.Hash,
						"case %s entry %d section %q commit %d: hash mismatch", name, i, sectionName, j)
				} else {
					assert.Equal(t, ec.Hash, ac.Hash,
						"case %s entry %d section %q commit %d: hash mismatch", name, i, sectionName, j)
				}

				// Body
				assert.Equal(t, ec.Body, ac.Body,
					"case %s entry %d section %q commit %d: body mismatch", name, i, sectionName, j)
			}
		}
	}
}

// sectionNames returns the keys of a sections map (for debug output).
func commitDescriptions(commits []git.ConventionalCommit) []string {
	out := make([]string, 0, len(commits))
	for _, c := range commits {
		out = append(out, c.Description)
	}
	return out
}

func sectionNames(sections map[string][]git.ConventionalCommit) []string {
	names := make([]string, 0, len(sections))
	for k := range sections {
		names = append(names, k)
	}
	return names
}

func TestRoundTrip_SingleEntryNoScope(t *testing.T) {
	entries := []ChangelogEntry{
		makeEntry("1.0.0", "January 1, 2025", map[string][]git.ConventionalCommit{
			"New Features": {
				{Description: "add initial support", Hash: "aabbccdd11223344"},
			},
		}),
	}
	assertRoundTrip(t, "single entry no scope", entries)
}

func TestRoundTrip_SingleEntryWithScope(t *testing.T) {
	entries := []ChangelogEntry{
		makeEntry("2.1.0", "February 10, 2025", map[string][]git.ConventionalCommit{
			"Bug Fixes": {
				{Description: "fix null pointer", Scope: "core", Hash: "1122334455667788"},
				{Description: "handle empty input", Scope: "parser", Hash: "aabbccddaabbccdd"},
			},
		}),
	}
	assertRoundTrip(t, "single entry with scope", entries)
}

func TestRoundTrip_MultipleEntries(t *testing.T) {
	entries := []ChangelogEntry{
		makeEntry("3.0.0", "March 1, 2025", map[string][]git.ConventionalCommit{
			"Breaking Changes": {
				{Description: "redesign API surface", Hash: "aaaa111122223333"},
			},
			"New Features": {
				{Description: "add streaming", Scope: "io", Hash: "bbbb444455556666"},
			},
		}),
		makeEntry("2.0.0", "February 1, 2025", map[string][]git.ConventionalCommit{
			"New Features": {
				{Description: "initial v2 release", Hash: "cccc777788889999"},
			},
		}),
		makeEntry("1.0.0", "January 1, 2025", map[string][]git.ConventionalCommit{
			"New Features": {
				{Description: "first release", Hash: "ddddaaaabbbbcccc"},
			},
		}),
	}
	assertRoundTrip(t, "multiple entries", entries)
}

func TestRoundTrip_WithBody(t *testing.T) {
	entries := []ChangelogEntry{
		makeEntry("1.1.0", "April 5, 2025", map[string][]git.ConventionalCommit{
			"New Features": {
				{
					Description: "add complex feature",
					Scope:       "engine",
					Hash:        "1234567890abcdef",
					Body:        "This feature supports multiple modes.\nIt handles edge cases gracefully.",
				},
				{Description: "simple addition", Hash: "abcdef1234567890"},
			},
		}),
	}
	assertRoundTrip(t, "with body", entries)
}

func TestRoundTrip_NoHash(t *testing.T) {
	entries := []ChangelogEntry{
		makeEntry("0.1.0", "May 20, 2025", map[string][]git.ConventionalCommit{
			"Bug Fixes": {
				{Description: "fix edge case", Scope: "parser"},
				{Description: "handle timeout"},
			},
		}),
	}
	assertRoundTrip(t, "no hash", entries)
}

func TestRoundTrip_MultipleSections(t *testing.T) {
	entries := []ChangelogEntry{
		makeEntry("4.2.0", "June 15, 2025", map[string][]git.ConventionalCommit{
			"Breaking Changes": {
				{Description: "remove deprecated method", Scope: "api", Hash: "1111222233334444"},
			},
			"New Features": {
				{Description: "add caching layer", Scope: "perf", Hash: "5555666677778888"},
				{Description: "support websockets", Hash: "9999aaaabbbbcccc"},
			},
			"Bug Fixes": {
				{Description: "fix race condition", Scope: "sync", Hash: "ddddeeee11112222"},
			},
			"Documentation": {
				{Description: "update migration guide", Hash: "3333444455556666"},
			},
		}),
	}
	assertRoundTrip(t, "multiple sections", entries)
}

func TestRoundTrip_ShortHash(t *testing.T) {
	// Only the generated 8-char bare form is read back as a hash; a shorter
	// bare "(abc1234)" stays part of the description.
	entries := []ChangelogEntry{
		makeEntry("1.0.1", "July 1, 2025", map[string][]git.ConventionalCommit{
			"Bug Fixes": {
				{Description: "quick fix", Hash: "abc12345"},
			},
		}),
	}
	assertRoundTrip(t, "short hash", entries)
}

func TestRoundTrip_ManyGeneratedEntries(t *testing.T) {
	// Property-style: generate many varied entries and verify the round-trip holds.
	sections := []string{"Breaking Changes", "New Features", "Bug Fixes", "Documentation", "Performance"}
	scopes := []string{"", "api", "cli", "core", "db", "net", "ui", "auth"}

	var entries []ChangelogEntry
	for i := 10; i >= 1; i-- {
		sectionMap := make(map[string][]git.ConventionalCommit)

		// Each entry uses a different combination of sections
		numSections := (i % len(sections)) + 1
		for s := 0; s < numSections; s++ {
			sectionName := sections[s%len(sections)]
			numCommits := (i+s)%3 + 1

			commits := make([]git.ConventionalCommit, numCommits)
			for c := 0; c < numCommits; c++ {
				commits[c] = git.ConventionalCommit{
					Description: fmt.Sprintf("change %d in %s commit %d", i, sectionName, c),
					Scope:       scopes[(i+s+c)%len(scopes)],
					Hash:        fmt.Sprintf("%08x%08x", i*1000+s*100+c, c*12345+i),
				}
			}
			sectionMap[sectionName] = commits
		}

		ver := fmt.Sprintf("%d.%d.%d", i/4, i%4, i%10)
		entries = append(entries, makeEntry(ver, fmt.Sprintf("January %d, 2025", i), sectionMap))
	}

	assertRoundTrip(t, "many generated entries", entries)
}

func TestRoundTrip_EmptyScopeAndHashVariations(t *testing.T) {
	// Test various combinations of empty/present scope and hash
	entries := []ChangelogEntry{
		makeEntry("5.0.0", "August 1, 2025", map[string][]git.ConventionalCommit{
			"New Features": {
				{Description: "no scope no hash"},
				{Description: "scope no hash", Scope: "api"},
				{Description: "no scope with hash", Hash: "aabbccdd11111111"},
				{Description: "both scope and hash", Scope: "cli", Hash: "eeff001122334455"},
			},
		}),
	}
	assertRoundTrip(t, "empty scope and hash variations", entries)
}

func TestRoundTrip_SpecialCharactersInDescription(t *testing.T) {
	entries := []ChangelogEntry{
		makeEntry("1.3.0", "September 10, 2025", map[string][]git.ConventionalCommit{
			"Bug Fixes": {
				{Description: "fix issue with `backticks` in message", Hash: "1234abcd5678ef01"},
				{Description: "handle paths like /usr/local/bin correctly", Hash: "abcd1234efgh5678"},
				{Description: "support special chars: @#$%", Scope: "parser", Hash: "11112222aaaabbbb"},
			},
		}),
	}
	assertRoundTrip(t, "special characters in description", entries)
}

func TestRenderDefault_WithUnreleasedEntry(t *testing.T) {
	entries := []ChangelogEntry{
		{
			Version: version.New(1, 0, 0),
			Date:    "2024-01-01",
			Sections: map[string][]git.ConventionalCommit{
				"New Features": {{Type: "feat", Description: "initial release", Hash: "abc12345"}},
			},
		},
		{
			Version: nil, // Unreleased
			Date:    "",
			Sections: map[string][]git.ConventionalCommit{
				"New Features": {{Type: "feat", Description: "upcoming feature"}},
			},
		},
	}

	// Should not panic
	result := renderDefault(entries)

	// Unreleased should appear first
	unreleasedIdx := strings.Index(result, "## [Unreleased]")
	v100Idx := strings.Index(result, "## [1.0.0]")
	assert.True(t, unreleasedIdx < v100Idx, "Unreleased should come before versioned entries")
	assert.Contains(t, result, "upcoming feature")
	assert.Contains(t, result, "initial release")
}
