package changelog

import (
	"encoding/json"
	"strings"
	"testing"
	"text/template"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/version"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEntryToJSON(t *testing.T) {
	v, _ := version.Parse("1.2.3")
	entry := &ChangelogEntry{
		Version: v,
		Date:    "January 15, 2025",
		Sections: map[string][]git.ConventionalCommit{
			"New Features": {
				{Description: "add login", Scope: "auth", Hash: "abc12345def"},
			},
			"Bug Fixes": {
				{Description: "fix crash", Hash: "def67890abc"},
				{Description: "fix typo", Body: "details here"},
			},
		},
	}

	result := EntryToJSON(entry)

	assert.Equal(t, "1.2.3", result.Version)
	assert.Equal(t, "January 15, 2025", result.Date)
	assert.Len(t, result.Sections, 2)

	// Check that sections are in sectionOrder (New Features before Bug Fixes)
	assert.Equal(t, "New Features", result.Sections[0].Name)
	assert.Equal(t, "Bug Fixes", result.Sections[1].Name)

	// Check commits
	assert.Len(t, result.Sections[0].Commits, 1)
	assert.Equal(t, "add login", result.Sections[0].Commits[0].Description)
	assert.Equal(t, "auth", result.Sections[0].Commits[0].Scope)
	assert.Equal(t, "abc12345def", result.Sections[0].Commits[0].Hash)

	assert.Len(t, result.Sections[1].Commits, 2)
	assert.Equal(t, "fix crash", result.Sections[1].Commits[0].Description)
	assert.Equal(t, "details here", result.Sections[1].Commits[1].Body)
}

func TestEntryToJSON_NilVersion(t *testing.T) {
	entry := &ChangelogEntry{
		Date:     "January 1, 2025",
		Sections: map[string][]git.ConventionalCommit{},
	}

	result := EntryToJSON(entry)

	assert.Equal(t, "Unreleased", result.Version)
	assert.Equal(t, "January 1, 2025", result.Date)
	assert.NotNil(t, result.Sections)
	assert.Empty(t, result.Sections)
}

func TestEntriesToJSON(t *testing.T) {
	v1, _ := version.Parse("1.0.0")
	v2, _ := version.Parse("2.0.0")

	entries := []ChangelogEntry{
		{
			Version: v2,
			Date:    "February 1, 2025",
			Sections: map[string][]git.ConventionalCommit{
				"New Features": {{Description: "big feature"}},
			},
		},
		{
			Version: v1,
			Date:    "January 1, 2025",
			Sections: map[string][]git.ConventionalCommit{
				"Bug Fixes": {{Description: "initial fix"}},
			},
		},
	}

	result := EntriesToJSON(entries)

	assert.Len(t, result, 2)
	assert.Equal(t, "2.0.0", result[0].Version)
	assert.Equal(t, "1.0.0", result[1].Version)
}

func TestFormatJSON(t *testing.T) {
	v, _ := version.Parse("1.0.0")
	entry := &ChangelogEntry{
		Version: v,
		Date:    "January 1, 2025",
		Sections: map[string][]git.ConventionalCommit{
			"New Features": {
				{Description: "add feature", Scope: "core"},
			},
		},
	}

	result, err := FormatJSON(entry)
	require.NoError(t, err)

	// Verify it's valid JSON
	var parsed JSONEntry
	err = json.Unmarshal([]byte(result), &parsed)
	require.NoError(t, err)

	assert.Equal(t, "1.0.0", parsed.Version)
	assert.Equal(t, "January 1, 2025", parsed.Date)
	assert.Len(t, parsed.Sections, 1)
	assert.Equal(t, "New Features", parsed.Sections[0].Name)
	assert.Equal(t, "add feature", parsed.Sections[0].Commits[0].Description)
	assert.Equal(t, "core", parsed.Sections[0].Commits[0].Scope)
}

func TestFormatEntriesJSON(t *testing.T) {
	v1, _ := version.Parse("1.0.0")
	v2, _ := version.Parse("2.0.0")

	entries := []ChangelogEntry{
		{
			Version: v2,
			Date:    "February 1, 2025",
			Sections: map[string][]git.ConventionalCommit{
				"New Features": {{Description: "v2 feature"}},
			},
		},
		{
			Version: v1,
			Date:    "January 1, 2025",
			Sections: map[string][]git.ConventionalCommit{
				"Bug Fixes": {{Description: "v1 fix"}},
			},
		},
	}

	result, err := FormatEntriesJSON(entries)
	require.NoError(t, err)

	// Verify it's valid JSON array
	var parsed []JSONEntry
	err = json.Unmarshal([]byte(result), &parsed)
	require.NoError(t, err)

	assert.Len(t, parsed, 2)
	assert.Equal(t, "2.0.0", parsed[0].Version)
	assert.Equal(t, "1.0.0", parsed[1].Version)
}

func TestFormatJSON_OmitsEmptyFields(t *testing.T) {
	v, _ := version.Parse("1.0.0")
	entry := &ChangelogEntry{
		Version: v,
		Date:    "January 1, 2025",
		Sections: map[string][]git.ConventionalCommit{
			"Bug Fixes": {
				{Description: "fix bug"},
			},
		},
	}

	result, err := FormatJSON(entry)
	require.NoError(t, err)

	// scope, hash, body should be omitted (omitempty)
	assert.NotContains(t, result, `"scope"`)
	assert.NotContains(t, result, `"hash"`)
	assert.NotContains(t, result, `"body"`)
}

func TestEntryToJSON_ExtraSectionsAlphabetical(t *testing.T) {
	v, _ := version.Parse("1.0.0")
	entry := &ChangelogEntry{
		Version: v,
		Date:    "January 1, 2025",
		Sections: map[string][]git.ConventionalCommit{
			"Zebra Section": {{Description: "z commit"}},
			"Alpha Section": {{Description: "a commit"}},
		},
	}

	result := EntryToJSON(entry)

	// These are not in sectionOrder, so they should be alphabetical
	require.Len(t, result.Sections, 2)
	assert.Equal(t, "Alpha Section", result.Sections[0].Name)
	assert.Equal(t, "Zebra Section", result.Sections[1].Name)
}

func TestFormatQueryOutput_Markdown(t *testing.T) {
	v, _ := version.Parse("1.0.0")
	entry := &ChangelogEntry{
		Version: v,
		Date:    "January 1, 2025",
		Sections: map[string][]git.ConventionalCommit{
			"New Features": {{Description: "add feature", Scope: "core"}},
		},
	}
	output, err := FormatQueryOutput(entry, nil, "markdown", nil)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(output, "## [1.0.0]"), "no changelog preamble before the entry")
	assert.NotContains(t, output, "Keep a Changelog")
	assert.Contains(t, output, "add feature")
}

func TestFormatQueryOutput_JSON(t *testing.T) {
	v, _ := version.Parse("1.0.0")
	entry := &ChangelogEntry{
		Version: v,
		Date:    "January 1, 2025",
		Sections: map[string][]git.ConventionalCommit{
			"Bug Fixes": {{Description: "fix bug"}},
		},
	}
	output, err := FormatQueryOutput(entry, nil, "json", nil)
	require.NoError(t, err)
	var parsed JSONEntry
	err = json.Unmarshal([]byte(output), &parsed)
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", parsed.Version)
}

func TestFormatQueryOutput_InvalidFormat(t *testing.T) {
	v, _ := version.Parse("1.0.0")
	entry := &ChangelogEntry{Version: v, Date: "January 1, 2025", Sections: map[string][]git.ConventionalCommit{}}
	_, err := FormatQueryOutput(entry, nil, "xml", nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown format")
	assert.Contains(t, err.Error(), "supported formats")
}

func TestEntryToJSON_LabelEntryUsesLabel(t *testing.T) {
	entry := &ChangelogEntry{Label: "v0.9", Date: "2024-01-01", Sections: map[string][]git.ConventionalCommit{}}
	assert.Equal(t, "v0.9", EntryToJSON(entry).Version)
}

func TestFormatJSON_EmptySectionsIsArrayAndHTMLIsNotEscaped(t *testing.T) {
	empty, err := FormatJSON(&ChangelogEntry{Version: version.New(1, 0, 0)})
	require.NoError(t, err)
	assert.Contains(t, empty, `"sections": []`)

	out, err := FormatJSON(&ChangelogEntry{
		Version:  version.New(1, 0, 0),
		Sections: map[string][]git.ConventionalCommit{"Bug Fixes": {{Description: "handle <T> & Arthur's case"}}},
	})
	require.NoError(t, err)
	assert.Contains(t, out, "handle <T> & Arthur's case")
	assert.Contains(t, out, "\n  \"version\"")
}

func TestFormatQueryOutput_CustomTemplate(t *testing.T) {
	v, _ := version.Parse("1.0.0")
	entry := &ChangelogEntry{
		Version: v,
		Date:    "January 1, 2025",
		Sections: map[string][]git.ConventionalCommit{
			"New Features": {{Description: "add Rupert"}},
		},
	}
	tmpl, err := template.New("t").Funcs(template.FuncMap{"upper": strings.ToUpper}).Parse("{{.Header}}{{range .Entries}}{{range .Sections}}{{upper .Name}}\n{{end}}{{end}}")
	require.NoError(t, err)

	out, err := FormatQueryOutput(entry, nil, "markdown", tmpl)
	require.NoError(t, err)
	assert.Equal(t, "NEW FEATURES\n", out)

	js, err := FormatQueryOutput(entry, nil, "json", tmpl)
	require.NoError(t, err)
	assert.Contains(t, js, "New Features")
}

func TestEntryToJSON_ExposesNotesLinkSuffixAndSectionlessItems(t *testing.T) {
	cl, err := Parse("## [1.0.0](https://example.test/c) - 2024-01-01 [YANKED]\n\nRupert intro.\n\n- **api**: Gerald fix\n  more detail\n- Arthur fix\n")
	require.NoError(t, err)
	out, err := FormatJSON(&cl.Entries[0])
	require.NoError(t, err)

	var got JSONEntry
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	assert.Equal(t, "https://example.test/c", got.Link)
	assert.Equal(t, "[YANKED]", got.Suffix)
	assert.Contains(t, got.Notes, "Rupert intro.")
	require.Len(t, got.Items, 2)
	assert.Equal(t, "api", got.Items[0].Scope)
	assert.Equal(t, "Gerald fix", got.Items[0].Description)
	assert.Equal(t, "more detail", got.Items[0].Body)
	assert.Equal(t, "Arthur fix", got.Items[1].Description)
	assert.Empty(t, got.Sections)
}

func TestEntryToJSON_OmitsEmptyOptionalFields(t *testing.T) {
	out, err := FormatJSON(&ChangelogEntry{Version: version.New(1, 0, 0)})
	require.NoError(t, err)
	assert.NotContains(t, out, "notes")
	assert.NotContains(t, out, "items")
	assert.NotContains(t, out, "link")
	assert.NotContains(t, out, "suffix")
}

func TestFormatJSON_EndsWithOneNewlineAndKeepsEmptySections(t *testing.T) {
	entry := &ChangelogEntry{
		Version:  version.New(1, 0, 0),
		Sections: map[string][]git.ConventionalCommit{"Added": nil, "Fixed": {{Description: "Rupert"}}},
	}
	out, err := FormatJSON(entry)
	require.NoError(t, err)
	assert.True(t, strings.HasSuffix(out, "}\n") && !strings.HasSuffix(out, "\n\n"), out)

	var got JSONEntry
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	var names []string
	for _, s := range got.Sections {
		names = append(names, s.Name)
	}
	assert.ElementsMatch(t, []string{"Added", "Fixed"}, names, "markdown keeps the empty section, so JSON does too")

	list, err := FormatEntriesJSON([]ChangelogEntry{*entry})
	require.NoError(t, err)
	assert.True(t, strings.HasSuffix(list, "]\n") && !strings.HasSuffix(list, "\n\n"), list)
}
