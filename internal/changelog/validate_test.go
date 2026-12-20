package changelog

import (
	"testing"
	"time"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/version"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidate_NoIssues(t *testing.T) {
	cl := &Changelog{
		Entries: []ChangelogEntry{
			{
				Version:  version.New(2, 0, 0),
				Date:     "January 15, 2025",
				Sections: map[string][]git.ConventionalCommit{"New Features": {{Description: "something"}}},
			},
			{
				Version:  version.New(1, 0, 0),
				Date:     "2024-06-01",
				Sections: map[string][]git.ConventionalCommit{"Bug Fixes": {{Description: "fix"}}},
			},
		},
	}

	result := Validate(cl)

	assert.False(t, result.HasIssues())
	assert.Empty(t, result.Issues)
}

func TestValidate_SortOrder(t *testing.T) {
	cl := &Changelog{
		Entries: []ChangelogEntry{
			{
				Version:  version.New(1, 0, 0),
				Date:     "January 1, 2024",
				Sections: map[string][]git.ConventionalCommit{"Bug Fixes": {{Description: "fix"}}},
			},
			{
				Version:  version.New(2, 0, 0),
				Date:     "January 15, 2025",
				Sections: map[string][]git.ConventionalCommit{"New Features": {{Description: "feat"}}},
			},
		},
	}

	result := Validate(cl)

	assert.True(t, result.HasIssues())
	var sortIssues []ValidationIssue
	for _, issue := range result.Issues {
		if issue.Type == "sort_order" {
			sortIssues = append(sortIssues, issue)
		}
	}
	assert.Len(t, sortIssues, 1)
	assert.Contains(t, sortIssues[0].Message, "1.0.0")
	assert.Contains(t, sortIssues[0].Message, "2.0.0")
}

func TestValidate_SortOrder_SkipsUnreleased(t *testing.T) {
	cl := &Changelog{
		Entries: []ChangelogEntry{
			{
				Version:  nil, // Unreleased
				Date:     "",
				Sections: map[string][]git.ConventionalCommit{"New Features": {{Description: "wip"}}},
			},
			{
				Version:  version.New(2, 0, 0),
				Date:     "January 15, 2025",
				Sections: map[string][]git.ConventionalCommit{"New Features": {{Description: "feat"}}},
			},
			{
				Version:  version.New(1, 0, 0),
				Date:     "January 1, 2024",
				Sections: map[string][]git.ConventionalCommit{"Bug Fixes": {{Description: "fix"}}},
			},
		},
	}

	result := Validate(cl)

	// Should have no sort_order issues — Unreleased is skipped and 2.0.0 > 1.0.0
	var sortIssues []ValidationIssue
	for _, issue := range result.Issues {
		if issue.Type == "sort_order" {
			sortIssues = append(sortIssues, issue)
		}
	}
	assert.Empty(t, sortIssues)
}

func TestValidate_DuplicateVersions(t *testing.T) {
	cl := &Changelog{
		Entries: []ChangelogEntry{
			{
				Version:  version.New(1, 0, 0),
				Date:     "January 15, 2025",
				Sections: map[string][]git.ConventionalCommit{"Bug Fixes": {{Description: "fix"}}},
			},
			{
				Version:  version.New(1, 0, 0),
				Date:     "January 1, 2025",
				Sections: map[string][]git.ConventionalCommit{"Bug Fixes": {{Description: "another fix"}}},
			},
		},
	}

	result := Validate(cl)

	assert.True(t, result.HasIssues())
	var dupIssues []ValidationIssue
	for _, issue := range result.Issues {
		if issue.Type == "duplicate" {
			dupIssues = append(dupIssues, issue)
		}
	}
	assert.Len(t, dupIssues, 1)
	assert.Contains(t, dupIssues[0].Message, "1.0.0")
}

func TestValidate_EmptySections(t *testing.T) {
	cl := &Changelog{
		Entries: []ChangelogEntry{
			{
				Version: version.New(2, 0, 0),
				Date:    "January 15, 2025",
				Sections: map[string][]git.ConventionalCommit{
					"New Features": {{Description: "something"}},
					"Bug Fixes":    {},
				},
			},
		},
	}

	result := Validate(cl)

	assert.True(t, result.HasIssues())
	var emptyIssues []ValidationIssue
	for _, issue := range result.Issues {
		if issue.Type == "empty_section" {
			emptyIssues = append(emptyIssues, issue)
		}
	}
	assert.Len(t, emptyIssues, 1)
	assert.Contains(t, emptyIssues[0].Message, "Bug Fixes")
	assert.Contains(t, emptyIssues[0].Message, "2.0.0")
}

func TestValidate_MissingDate(t *testing.T) {
	cl := &Changelog{
		Entries: []ChangelogEntry{
			{
				Version:  version.New(1, 0, 0),
				Date:     "",
				Sections: map[string][]git.ConventionalCommit{"Bug Fixes": {{Description: "fix"}}},
			},
		},
	}

	result := Validate(cl)

	assert.True(t, result.HasIssues())
	var dateIssues []ValidationIssue
	for _, issue := range result.Issues {
		if issue.Type == "missing_date" {
			dateIssues = append(dateIssues, issue)
		}
	}
	assert.Len(t, dateIssues, 1)
	assert.Contains(t, dateIssues[0].Message, "1.0.0")
}

func TestValidate_UnparseableDate(t *testing.T) {
	cl := &Changelog{
		Entries: []ChangelogEntry{
			{
				Version:  version.New(1, 0, 0),
				Date:     "not-a-real-date",
				Sections: map[string][]git.ConventionalCommit{"Bug Fixes": {{Description: "fix"}}},
			},
		},
	}

	result := Validate(cl)

	assert.True(t, result.HasIssues())
	var dateIssues []ValidationIssue
	for _, issue := range result.Issues {
		if issue.Type == "unparseable_date" {
			dateIssues = append(dateIssues, issue)
		}
	}
	assert.Len(t, dateIssues, 1)
	assert.Contains(t, dateIssues[0].Message, "not-a-real-date")
}

func TestValidate_DateFormats(t *testing.T) {
	tests := []struct {
		name  string
		date  string
		valid bool
	}{
		{"long format", "January 2, 2006", true},
		{"ISO format", "2024-01-15", true},
		{"short month format", "Jan 2, 2006", true},
		{"day month year format", "02 Jan 2006", true},
		{"day first slash format", "15/01/2024", true},
		{"month first slash format", "01/15/2024", false},
		{"garbage", "yesterday", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cl := &Changelog{
				Entries: []ChangelogEntry{
					{
						Version:  version.New(1, 0, 0),
						Date:     tt.date,
						Sections: map[string][]git.ConventionalCommit{"Bug Fixes": {{Description: "fix"}}},
					},
				},
			}

			result := Validate(cl)

			if tt.valid {
				// Should have no date-related issues
				for _, issue := range result.Issues {
					assert.NotEqual(t, "unparseable_date", issue.Type)
				}
			} else {
				var found bool
				for _, issue := range result.Issues {
					if issue.Type == "unparseable_date" {
						found = true
					}
				}
				assert.True(t, found, "expected unparseable_date issue for %q", tt.date)
			}
		})
	}
}

func TestValidate_UnreleasedSkippedForDateCheck(t *testing.T) {
	cl := &Changelog{
		Entries: []ChangelogEntry{
			{
				Version:  nil, // Unreleased — no date expected
				Date:     "",
				Sections: map[string][]git.ConventionalCommit{"New Features": {{Description: "wip"}}},
			},
		},
	}

	result := Validate(cl)

	// No date issues for Unreleased entries
	for _, issue := range result.Issues {
		assert.NotEqual(t, "missing_date", issue.Type)
		assert.NotEqual(t, "unparseable_date", issue.Type)
	}
}

func TestValidate_EmptyChangelog(t *testing.T) {
	cl := &Changelog{
		Header:  "# Changelog\n",
		Entries: []ChangelogEntry{},
	}

	result := Validate(cl)

	assert.False(t, result.HasIssues())
}

func TestValidate_MultipleIssues(t *testing.T) {
	cl := &Changelog{
		Entries: []ChangelogEntry{
			{
				Version: version.New(1, 0, 0),
				Date:    "January 1, 2024",
				Sections: map[string][]git.ConventionalCommit{
					"Bug Fixes": {},
				},
			},
			{
				Version:  version.New(2, 0, 0),
				Date:     "",
				Sections: map[string][]git.ConventionalCommit{"New Features": {{Description: "feat"}}},
			},
		},
	}

	result := Validate(cl)

	// Should have: sort_order (1.0.0 before 2.0.0), empty_section, missing_date
	assert.True(t, result.HasIssues())
	types := map[string]bool{}
	for _, i := range result.Issues {
		types[i.Type] = true
	}
	for _, want := range []string{"sort_order", "empty_section", "missing_date"} {
		assert.True(t, types[want], "missing issue type %s in %v", want, result.Issues)
	}
}

func TestValidateWithTags_MissingEntries(t *testing.T) {
	cl := &Changelog{
		Entries: []ChangelogEntry{
			{Version: version.New(2, 0, 0), Date: "January 15, 2025", Sections: map[string][]git.ConventionalCommit{"New Features": {{Description: "feat"}}}},
			{Version: version.New(1, 0, 0), Date: "January 1, 2025", Sections: map[string][]git.ConventionalCommit{"Bug Fixes": {{Description: "fix"}}}},
		},
	}

	tags := []*version.Version{
		version.New(3, 0, 0), // missing from changelog
		version.New(2, 0, 0), // present
		version.New(1, 0, 0), // present
	}

	result := ValidateWithTags(cl, tags)
	// Should report 3.0.0 as missing
	var missingIssues []ValidationIssue
	for _, issue := range result.Issues {
		if issue.Type == "missing_entry" {
			missingIssues = append(missingIssues, issue)
		}
	}
	assert.Len(t, missingIssues, 1)
	assert.Contains(t, missingIssues[0].Message, "3.0.0")
}

func TestValidateWithTags_AllPresent(t *testing.T) {
	cl := &Changelog{
		Entries: []ChangelogEntry{
			{Version: version.New(1, 0, 0), Date: "January 1, 2025", Sections: map[string][]git.ConventionalCommit{"Bug Fixes": {{Description: "fix"}}}},
		},
	}

	tags := []*version.Version{version.New(1, 0, 0)}

	result := ValidateWithTags(cl, tags)
	for _, issue := range result.Issues {
		assert.NotEqual(t, "missing_entry", issue.Type)
	}
}

func TestCheckEmptySections_ReportsInSortedOrder(t *testing.T) {
	cl := &Changelog{Entries: []ChangelogEntry{{
		Version: version.New(1, 0, 0),
		Date:    "January 1, 2025",
		Sections: map[string][]git.ConventionalCommit{
			"Zebra": {}, "Gerald": {}, "Arthur": {}, "Rupert": {},
		},
	}}}

	for i := 0; i < 10; i++ {
		var got []string
		for _, issue := range Validate(cl).Issues {
			got = append(got, issue.Message)
		}
		require.Equal(t, []string{
			`Empty section "Arthur" in version 1.0.0`,
			`Empty section "Gerald" in version 1.0.0`,
			`Empty section "Rupert" in version 1.0.0`,
			`Empty section "Zebra" in version 1.0.0`,
		}, got)
	}
}

func TestValidate_EmptySectionMessageUsesLabel(t *testing.T) {
	cl := &Changelog{Entries: []ChangelogEntry{{Label: "v0.9", Sections: map[string][]git.ConventionalCommit{"Added": {}}}}}
	result := Validate(cl)
	require.Len(t, result.Issues, 1)
	assert.Contains(t, result.Issues[0].Message, "v0.9")
}

func TestValidate_AcceptsEveryDateFormatTheParserReads(t *testing.T) {
	when := time.Date(2025, time.January, 2, 15, 4, 5, 0, time.UTC)
	for _, layout := range dateLayouts() {
		date := when.Format(layout)
		t.Run(date, func(t *testing.T) {
			cl, err := ParseQuiet("## [1.0.0] - " + date + "\n\n### Added\n\n- Rupert\n")
			require.NoError(t, err)
			require.Equal(t, date, cl.Entries[0].Date)
			for _, issue := range Validate(cl).Issues {
				assert.NotEqual(t, "unparseable_date", issue.Type, issue.Message)
			}
		})
	}
	for _, date := range []string{"2 January 2025", "02/01/2025"} {
		cl, err := ParseQuiet("## [1.0.0] - " + date + "\n\n- Rupert\n")
		require.NoError(t, err)
		assert.False(t, Validate(cl).HasIssues(), date)
	}
}

func TestDateFormatTemplateFunc_ReadsEverySharedLayout(t *testing.T) {
	fn := templateFuncMap()["dateFormat"].(func(string, string) string)
	assert.Equal(t, "2025-01-02", fn("2006-01-02", "2 January 2025"))
	assert.Equal(t, "2025-01-02", fn("2006-01-02", "02/01/2025"))
}

func TestValidate_ReportsDuplicateUnreleasedAndLabels(t *testing.T) {
	cl, err := ParseQuiet("## Unreleased\n\n## [Unreleased]\n\n## [v0.9]\n\n## [v0.9]\n")
	require.NoError(t, err)
	var msgs []string
	for _, i := range Validate(cl).Issues {
		if i.Type == "duplicate" {
			msgs = append(msgs, i.Message)
		}
	}
	assert.Equal(t, []string{"Duplicate version entry: Unreleased", "Duplicate version entry: v0.9"}, msgs)
}

func TestValidateWithTags_LabelCountsAsItsVersion(t *testing.T) {
	cl, err := ParseQuiet("## [v0.9] - 2024-01-01\n\n- Rupert\n")
	require.NoError(t, err)
	for _, i := range ValidateWithTags(cl, []*version.Version{version.New(0, 9, 0)}).Issues {
		assert.NotEqual(t, "missing_entry", i.Type, i.Message)
	}
}
