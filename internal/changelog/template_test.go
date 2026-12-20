package changelog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/template"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/version"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultTemplateRendersEntries(t *testing.T) {
	entries := []ChangelogEntry{
		{
			Version: version.New(2, 0, 0),
			Date:    "2024-03-15",
			Sections: map[string][]git.ConventionalCommit{
				"Breaking Changes": {
					{Type: "feat", Description: "remove deprecated API", Breaking: true, Hash: "aaa11111"},
				},
				"New Features": {
					{Type: "feat", Scope: "auth", Description: "add OAuth support", Hash: "bbb22222"},
					{Type: "feat", Description: "add dark mode", Hash: "ccc33333"},
				},
				"Bug Fixes": {
					{Type: "fix", Scope: "ui", Description: "fix button alignment", Hash: "ddd44444"},
				},
			},
		},
		{
			Version: version.New(1, 0, 0),
			Date:    "2024-01-01",
			Sections: map[string][]git.ConventionalCommit{
				"New Features": {
					{Type: "feat", Description: "initial release", Hash: "eee55555"},
				},
			},
		},
	}

	// Verify the default template produces valid output
	markdownOutput := renderDefault(entries)

	// Render via template directly with same data
	data := NewChangelogData("", entries)
	tmpl := DefaultTemplate()
	templateOutput, err := Render(tmpl, data)
	require.NoError(t, err)

	assert.Equal(t, markdownOutput, templateOutput)
}

func TestDefaultTemplateWithBody(t *testing.T) {
	entries := []ChangelogEntry{
		{
			Version: version.New(1, 0, 0),
			Date:    "2024-01-01",
			Sections: map[string][]git.ConventionalCommit{
				"New Features": {
					{
						Type:        "feat",
						Description: "add new endpoint",
						Body:        "This handles user registration\nwith email validation",
						Hash:        "abc12345",
					},
				},
			},
		},
	}

	result := renderDefault(entries)

	assert.Contains(t, result, "- add new endpoint (abc12345)")
	assert.Contains(t, result, "  This handles user registration")
	assert.Contains(t, result, "  with email validation")
}

func TestCustomTemplateWithAllFunctions(t *testing.T) {
	viper.Set("repository-url", "https://github.com/user/repo")
	defer viper.Set("repository-url", "")

	customTemplate := `{{range .Entries}}Version: {{upper .Version}}
Date: {{dateFormat "2006-01-02" .Date}}
{{range sorted .Sections}}Section: {{lower .Name}}
{{range .Commits}}* {{truncate 20 .Description}} | hash={{.ShortHash}} | url={{commitURL .Hash}}{{if .Body}}
  body: {{join (splitLines .Body) "; "}}{{end}}
{{end}}{{end}}{{end}}`

	tmpl, err := loadTemplateFromString(customTemplate)
	require.NoError(t, err)

	data := ChangelogData{
		Header: "",
		Entries: []TemplateEntry{
			{
				Version: "1.2.3",
				Date:    "January 15, 2024",
				Sections: []TemplateSection{
					{
						Name: "Bug Fixes",
						Commits: []TemplateCommit{
							{
								Description: "fix a very long description that should be truncated",
								ShortHash:   "abc12345",
								Hash:        "abc12345deadbeef",
								Body:        "line one\nline two",
							},
						},
					},
					{
						Name: "New Features",
						Commits: []TemplateCommit{
							{
								Description: "short desc",
								ShortHash:   "def67890",
								Hash:        "def67890cafebabe",
							},
						},
					},
				},
			},
		},
	}

	result, err := Render(tmpl, data)
	require.NoError(t, err)

	// upper
	assert.Contains(t, result, "Version: 1.2.3")
	// dateFormat
	assert.Contains(t, result, "Date: 2024-01-15")
	// sorted (Bug Fixes before New Features alphabetically)
	bugIdx := indexOf(result, "Section: bug fixes")
	featIdx := indexOf(result, "Section: new features")
	assert.True(t, bugIdx < featIdx, "sorted should order alphabetically")
	// lower
	assert.Contains(t, result, "Section: bug fixes")
	// truncate
	assert.Contains(t, result, "fix a very long desc")
	assert.NotContains(t, result, "fix a very long description that should be truncated")
	// commitURL
	assert.Contains(t, result, "url=https://github.com/user/repo/commit/abc12345deadbeef")
	// splitLines + join
	assert.Contains(t, result, "body: line one; line two")
}

func TestLoadTemplateEmptyPathReturnsDefault(t *testing.T) {
	tmpl, err := LoadTemplate("")
	require.NoError(t, err)
	require.NotNil(t, tmpl)

	// Verify it can render without error
	data := NewChangelogData("", []ChangelogEntry{
		{
			Version: version.New(1, 0, 0),
			Date:    "2024-01-01",
			Sections: map[string][]git.ConventionalCommit{
				"New Features": {{Type: "feat", Description: "test", Hash: "abcd1234"}},
			},
		},
	})
	result, err := Render(tmpl, data)
	require.NoError(t, err)
	assert.Contains(t, result, "## [1.0.0] - 2024-01-01")
}

func TestLoadTemplateInvalidPathReturnsError(t *testing.T) {
	_, err := LoadTemplate("/nonexistent/path/template.tmpl")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read template file")
}

func TestLoadTemplateBadSyntaxReturnsError(t *testing.T) {
	tmpDir := t.TempDir()
	badFile := filepath.Join(tmpDir, "bad.tmpl")
	err := os.WriteFile(badFile, []byte(`{{.Entries | unknownFunc}}`), 0644)
	require.NoError(t, err)

	_, err = LoadTemplate(badFile)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "template syntax error")
}

func TestTemplateRenderErrorOnMissingFields(t *testing.T) {
	// A template that references a non-existent field
	customTemplate := `{{range .Entries}}{{.NonExistentField}}{{end}}`
	tmpl, err := loadTemplateFromString(customTemplate)
	require.NoError(t, err)

	data := ChangelogData{
		Entries: []TemplateEntry{
			{Version: "1.0.0", Date: "2024-01-01"},
		},
	}

	_, err = Render(tmpl, data)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "template rendering failed")
}

func TestNewChangelogDataConversion(t *testing.T) {
	entries := []ChangelogEntry{
		{
			Version: version.New(1, 0, 0),
			Date:    "2024-01-01",
			Sections: map[string][]git.ConventionalCommit{
				"Bug Fixes": {
					{Type: "fix", Description: "fix bug", Hash: "abcdefghijklmnop", Scope: "core"},
				},
				"New Features": {
					{Type: "feat", Description: "add feature", Hash: "1234567890abcdef"},
				},
			},
		},
	}

	data := NewChangelogData("", entries)

	// Default header should be used when empty
	assert.Equal(t, defaultHeader, data.Header)

	// Entry conversion
	require.Len(t, data.Entries, 1)
	te := data.Entries[0]
	assert.Equal(t, "1.0.0", te.Version)
	assert.Equal(t, "2024-01-01", te.Date)

	// Sections should be ordered: known sections first (New Features before Bug Fixes per sectionOrder)
	require.Len(t, te.Sections, 2)
	// Based on sectionOrder, New Features comes before Bug Fixes
	featIdx := -1
	fixIdx := -1
	for i, s := range te.Sections {
		if s.Name == "New Features" {
			featIdx = i
		}
		if s.Name == "Bug Fixes" {
			fixIdx = i
		}
	}
	assert.True(t, featIdx < fixIdx, "New Features should come before Bug Fixes in sectionOrder")

	// Hash truncation
	var fixSection TemplateSection
	for _, s := range te.Sections {
		if s.Name == "Bug Fixes" {
			fixSection = s
			break
		}
	}
	require.Len(t, fixSection.Commits, 1)
	assert.Equal(t, "abcdefgh", fixSection.Commits[0].ShortHash)
	assert.Equal(t, "abcdefghijklmnop", fixSection.Commits[0].Hash)
	assert.Equal(t, "core", fixSection.Commits[0].Scope)
}

func TestNewChangelogDataWithCustomHeader(t *testing.T) {
	customHeader := "# My Custom Changelog\n\n"
	data := NewChangelogData(customHeader, []ChangelogEntry{})

	assert.Equal(t, customHeader, data.Header)
}

func TestNewChangelogDataEmptyEntries(t *testing.T) {
	data := NewChangelogData("", []ChangelogEntry{})

	assert.Equal(t, defaultHeader, data.Header)
	assert.Empty(t, data.Entries)
}

func TestCommitURLWithRepository(t *testing.T) {
	viper.Set("repository-url", "https://github.com/user/repo")
	defer viper.Set("repository-url", "")

	funcMap := templateFuncMap()
	commitURLFn := funcMap["commitURL"].(func(string) string)

	result := commitURLFn("abc12345deadbeef")
	assert.Equal(t, "https://github.com/user/repo/commit/abc12345deadbeef", result)
}

func TestCommitURLWithTrailingSlash(t *testing.T) {
	viper.Set("repository-url", "https://github.com/user/repo/")
	defer viper.Set("repository-url", "")

	funcMap := templateFuncMap()
	commitURLFn := funcMap["commitURL"].(func(string) string)

	result := commitURLFn("abc12345")
	assert.Equal(t, "https://github.com/user/repo/commit/abc12345", result)
}

func TestCommitURLWithEmptyConfig(t *testing.T) {
	viper.Set("repository-url", "")

	funcMap := templateFuncMap()
	commitURLFn := funcMap["commitURL"].(func(string) string)

	result := commitURLFn("abc12345")
	assert.Equal(t, "", result)
}

func TestDateFormatFunction(t *testing.T) {
	funcMap := templateFuncMap()
	dateFormatFn := funcMap["dateFormat"].(func(string, string) string)

	tests := []struct {
		name     string
		format   string
		input    string
		expected string
	}{
		{
			name:     "long date to ISO",
			format:   "2006-01-02",
			input:    "January 15, 2024",
			expected: "2024-01-15",
		},
		{
			name:     "ISO to long date",
			format:   "January 2, 2006",
			input:    "2024-03-20",
			expected: "March 20, 2024",
		},
		{
			name:     "short month format",
			format:   "2006-01-02",
			input:    "Jan 5, 2024",
			expected: "2024-01-05",
		},
		{
			name:     "unrecognised format returns as-is",
			format:   "2006-01-02",
			input:    "not a date",
			expected: "not a date",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := dateFormatFn(tt.format, tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTruncateFunction(t *testing.T) {
	funcMap := templateFuncMap()
	truncateFn := funcMap["truncate"].(func(int, string) string)

	tests := []struct {
		name     string
		n        int
		input    string
		expected string
	}{
		{
			name:     "truncate longer string",
			n:        5,
			input:    "hello world",
			expected: "hello",
		},
		{
			name:     "multi-byte characters are not split",
			n:        3,
			input:    "héllo wörld",
			expected: "hél",
		},
		{
			name:     "no truncation needed",
			n:        20,
			input:    "short",
			expected: "short",
		},
		{
			name:     "exact length",
			n:        5,
			input:    "hello",
			expected: "hello",
		},
		{
			name:     "zero length",
			n:        0,
			input:    "hello",
			expected: "",
		},
		{
			name:     "empty string",
			n:        5,
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := truncateFn(tt.n, tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSortedFunction(t *testing.T) {
	funcMap := templateFuncMap()
	sortedFn := funcMap["sorted"].(func([]TemplateSection) []TemplateSection)

	sections := []TemplateSection{
		{Name: "Zebra"},
		{Name: "Alpha"},
		{Name: "Middle"},
	}

	result := sortedFn(sections)

	require.Len(t, result, 3)
	assert.Equal(t, "Alpha", result[0].Name)
	assert.Equal(t, "Middle", result[1].Name)
	assert.Equal(t, "Zebra", result[2].Name)

	// Original slice should be unchanged
	assert.Equal(t, "Zebra", sections[0].Name)
}

func TestConvertCommitShortHash(t *testing.T) {
	tests := []struct {
		name          string
		hash          string
		expectedShort string
	}{
		{
			name:          "long hash truncated to 8",
			hash:          "abcdefghijklmnop",
			expectedShort: "abcdefgh",
		},
		{
			name:          "exactly 8 chars",
			hash:          "abcdefgh",
			expectedShort: "abcdefgh",
		},
		{
			name:          "shorter than 8 chars",
			hash:          "abc",
			expectedShort: "abc",
		},
		{
			name:          "empty hash",
			hash:          "",
			expectedShort: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := git.ConventionalCommit{Hash: tt.hash, Description: "test"}
			tc := convertCommit(c)
			assert.Equal(t, tt.expectedShort, tc.ShortHash)
			assert.Equal(t, tt.hash, tc.Hash)
		})
	}
}

// loadTemplateFromString is a test helper to parse a template string with the function map.
func loadTemplateFromString(content string) (*template.Template, error) {
	return template.New("test").
		Option("missingkey=error").
		Funcs(templateFuncMap()).
		Parse(content)
}

// indexOf returns the position of substr in s, or -1 if not found.
func indexOf(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func TestConvertEntry_NilVersion(t *testing.T) {
	entry := ChangelogEntry{
		Version: nil,
		Date:    "",
		Sections: map[string][]git.ConventionalCommit{
			"New Features": {{Description: "work in progress"}},
		},
	}

	te := convertEntry(entry)

	assert.Equal(t, "Unreleased", te.Version)
	assert.Equal(t, "", te.Date)
	require.Len(t, te.Sections, 1)
	assert.Equal(t, "New Features", te.Sections[0].Name)
}

func TestDateFormatFunc_TriesConfiguredLayoutFirst(t *testing.T) {
	viper.Set("changelog-date-format", "02/01/2006")
	t.Cleanup(func() { viper.Set("changelog-date-format", "") })

	fn := templateFuncMap()["dateFormat"].(func(string, string) string)
	assert.Equal(t, "2024-03-15", fn("2006-01-02", "15/03/2024"))
}

func TestRender_ClosesUnclosedFenceInBody(t *testing.T) {
	e := ChangelogEntry{
		Version: version.New(1, 0, 0),
		Sections: map[string][]git.ConventionalCommit{
			"Added": {{Description: "Rupert thing", Body: "Example:\n```sh\nship x"}},
		},
	}
	out, err := Render(DefaultTemplate(), NewChangelogData("", []ChangelogEntry{e, {Version: version.New(0, 9, 0), Sections: map[string][]git.ConventionalCommit{}}}))
	require.NoError(t, err)
	cl, err := ParseQuiet(out)
	require.NoError(t, err)
	require.Len(t, cl.Entries, 2)
	assert.Equal(t, "0.9.0", cl.Entries[1].DisplayVersion())
}

func TestNewChangelogData_ConfiguredHeaderEndsWithBlankLine(t *testing.T) {
	for _, header := range []string{"# My log", "# My log\n", "# My log\n\n\n"} {
		viper.Set("changelog-header", header)
		t.Cleanup(func() { viper.Set("changelog-header", "") })
		out, err := Render(DefaultTemplate(), NewChangelogData("", []ChangelogEntry{{Version: version.New(1, 2, 0)}}))
		require.NoError(t, err)
		assert.Equal(t, "# My log\n\n## [1.2.0]\n", out)
		cl, err := ParseQuiet(out)
		require.NoError(t, err)
		require.Len(t, cl.Entries, 1)
	}
}

func TestRender_KeepsParsedCommitLinks(t *testing.T) {
	in := "## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert ([abcdef12](https://other.test/gerald/commit/abcdef1234567890abcdef1234567890abcdef12))\n"
	for _, repoURL := range []string{"", "https://example.test/arthur"} {
		viper.Set("repository-url", repoURL)
		t.Cleanup(func() { viper.Set("repository-url", "") })
		cl, err := Parse(in)
		require.NoError(t, err)
		out, err := Render(DefaultTemplate(), NewChangelogData(cl.Header, cl.Entries))
		require.NoError(t, err)
		assert.Contains(t, out, "([abcdef12](https://other.test/gerald/commit/abcdef1234567890abcdef1234567890abcdef12))")
	}
}

func TestRender_GeneratedCommitsStillUseRepositoryURL(t *testing.T) {
	viper.Set("repository-url", "https://example.test/arthur")
	t.Cleanup(func() { viper.Set("repository-url", "") })
	e := ChangelogEntry{Version: version.New(1, 0, 0), Sections: map[string][]git.ConventionalCommit{"Added": {{Description: "Rupert", Hash: "abcdef1234567890"}}}}
	out, err := Render(DefaultTemplate(), NewChangelogData("", []ChangelogEntry{e}))
	require.NoError(t, err)
	assert.Contains(t, out, "([abcdef12](https://example.test/arthur/commit/abcdef1234567890))")
}

func TestRender_DoesNotDuplicateFooterRenderedByTemplate(t *testing.T) {
	in := "## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n\n[1.0.0]: https://example.test/1\n"
	cl, err := Parse(in)
	require.NoError(t, err)
	tmpl, err := template.New("t").Funcs(templateFuncMap()).Parse("{{.Header}}{{range .Entries}}## [{{.Version}}] - {{.Date}}\n\n{{range .Sections}}### {{.Name}}\n\n{{range .Commits}}- {{.Description}}\n{{end}}{{end}}{{end}}\n{{.Footer}}\n")
	require.NoError(t, err)
	out, err := Render(tmpl, NewChangelogData(cl.Header, cl.Entries).WithFooter(cl.Footer))
	require.NoError(t, err)
	assert.Equal(t, 1, strings.Count(out, "[1.0.0]: https://example.test/1"))
	assert.NoError(t, VerifyNoLoss(cl, in, out))
}

func TestRender_FooterIsNotMistakenForTrailingTextOfTheSameEnding(t *testing.T) {
	tmpl, err := template.New("t").Parse("{{range .Entries}}## [{{.Version}}]\n\nSee Arthur[0]:0\n{{end}}")
	require.NoError(t, err)
	out, err := Render(tmpl, NewChangelogData("x\n", []ChangelogEntry{{Version: version.New(1, 0, 0)}}).WithFooter("[0]:0"))
	require.NoError(t, err)
	assert.True(t, strings.HasSuffix(out, "\n\n[0]:0\n"), out)
}

func TestRender_FooterMidTemplateIsNotAppendedAgain(t *testing.T) {
	tmpl, err := template.New("t").Parse("{{range .Entries}}## [{{.Version}}]\n{{end}}{{.Footer}}\n\nGerald closing words\n")
	require.NoError(t, err)
	out, err := Render(tmpl, NewChangelogData("", []ChangelogEntry{{Version: version.New(1, 0, 0)}}).WithFooter("[1.0.0]: https://example.test/1"))
	require.NoError(t, err)
	assert.Equal(t, "## [1.0.0]\n[1.0.0]: https://example.test/1\n\nGerald closing words\n", out)
}

func TestRender_BodyWithCRLFWritesNoCarriageReturns(t *testing.T) {
	e := ChangelogEntry{Version: version.New(1, 0, 0), Sections: map[string][]git.ConventionalCommit{
		"Added": {{Description: "Rupert", Body: "line one\r\nline two"}},
	}}
	out, err := Render(DefaultTemplate(), NewChangelogData("", []ChangelogEntry{e}))
	require.NoError(t, err)
	assert.NotContains(t, out, "\r")
	assert.Contains(t, out, "\n  line one\n  line two\n")
}
