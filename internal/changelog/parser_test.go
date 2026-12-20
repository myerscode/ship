package changelog

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse_FullChangelog(t *testing.T) {
	content := `# Changelog

All notable changes to this project will be documented in this file.

## [1.2.0] - January 15, 2025

### New Features

- **auth**: add OAuth2 support ([abc12345](#/abc12345))
- basic login flow ([def67890](#/def67890))

### Bug Fixes

- **ui**: fix button alignment ([11111111](#/11111111))

## [1.1.0] - January 1, 2025

### New Features

- initial release ([22222222](#/22222222))
`

	changelog, err := Parse(content)
	require.NoError(t, err)

	// Header preserved
	assert.Contains(t, changelog.Header, "# Changelog")
	assert.Contains(t, changelog.Header, "All notable changes")

	// Two entries parsed
	versions := []string{}
	for _, e := range changelog.Entries {
		versions = append(versions, e.DisplayVersion())
	}
	require.Equal(t, []string{"1.2.0", "1.1.0"}, versions)

	// First entry (newest)
	entry := changelog.Entries[0]
	require.NotNil(t, entry.Version)
	assert.Equal(t, "1.2.0", entry.Version.String())
	assert.Equal(t, "January 15, 2025", entry.Date)

	// Sections
	require.Contains(t, entry.Sections, "New Features")
	require.Contains(t, entry.Sections, "Bug Fixes")

	// New Features items
	features := entry.Sections["New Features"]
	require.Len(t, features, 2)
	assert.Equal(t, "auth", features[0].Scope)
	assert.Equal(t, "add OAuth2 support", features[0].Description)
	assert.Equal(t, "abc12345", features[0].Hash)
	assert.Equal(t, "", features[1].Scope)
	assert.Equal(t, "basic login flow", features[1].Description)
	assert.Equal(t, "def67890", features[1].Hash)

	// Bug Fixes items
	fixes := entry.Sections["Bug Fixes"]
	require.Len(t, fixes, 1)
	assert.Equal(t, "ui", fixes[0].Scope)
	assert.Equal(t, "fix button alignment", fixes[0].Description)

	// Second entry
	entry2 := changelog.Entries[1]
	require.NotNil(t, entry2.Version)
	assert.Equal(t, "1.1.0", entry2.Version.String())
	assert.Equal(t, "January 1, 2025", entry2.Date)
}

func TestParse_UnreleasedSection(t *testing.T) {
	content := `# Changelog

## [Unreleased]

### New Features

- work in progress feature

## [1.0.0] - December 25, 2024

### New Features

- first release
`

	changelog, err := Parse(content)
	require.NoError(t, err)
	require.Len(t, changelog.Entries, 2)

	// Unreleased entry has nil Version
	assert.Nil(t, changelog.Entries[0].Version)
	assert.Equal(t, "", changelog.Entries[0].Date)
	require.Contains(t, changelog.Entries[0].Sections, "New Features")
	assert.Equal(t, "work in progress feature", changelog.Entries[0].Sections["New Features"][0].Description)

	// Normal entry
	assert.NotNil(t, changelog.Entries[1].Version)
	assert.Equal(t, "1.0.0", changelog.Entries[1].Version.String())
}

func TestParse_HeaderOnly(t *testing.T) {
	content := `# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
`

	changelog, err := Parse(content)
	require.NoError(t, err)
	assert.Len(t, changelog.Entries, 0)
	assert.Contains(t, changelog.Header, "# Changelog")
	assert.Contains(t, changelog.Header, "Keep a Changelog")
}

func TestParse_EmptyContent(t *testing.T) {
	changelog, err := Parse("")
	require.NoError(t, err)
	assert.Len(t, changelog.Entries, 0)
	assert.Equal(t, "", changelog.Header)
}

func TestParse_DatelessEntry(t *testing.T) {
	content := `# Changelog

## [2.0.0]

### Breaking Changes

- removed deprecated API
`

	changelog, err := Parse(content)
	require.NoError(t, err)
	require.Len(t, changelog.Entries, 1)
	assert.Equal(t, "2.0.0", changelog.Entries[0].Version.String())
	assert.Equal(t, "", changelog.Entries[0].Date)
}

func TestParse_ContinuationLines(t *testing.T) {
	content := `# Changelog

## [1.0.0] - January 1, 2025

### New Features

- add new feature ([aabbccdd](#/aabbccdd))
  This is the body text of the item.
  It spans multiple lines.
- another feature
`

	changelog, err := Parse(content)
	require.NoError(t, err)
	require.Len(t, changelog.Entries, 1)

	features := changelog.Entries[0].Sections["New Features"]
	require.Len(t, features, 2)

	assert.Equal(t, "add new feature", features[0].Description)
	assert.Equal(t, "aabbccdd", features[0].Hash)
	assert.Equal(t, "This is the body text of the item.\nIt spans multiple lines.", features[0].Body)

	assert.Equal(t, "another feature", features[1].Description)
	assert.Equal(t, "", features[1].Body)
}

func TestParse_ScopeExtraction(t *testing.T) {
	content := `# Changelog

## [1.0.0] - January 1, 2025

### New Features

- **api**: add new endpoint
- no scope here
- **db**: migration support ([12345678](#/12345678))
`

	changelog, err := Parse(content)
	require.NoError(t, err)

	features := changelog.Entries[0].Sections["New Features"]
	require.Len(t, features, 3)

	assert.Equal(t, "api", features[0].Scope)
	assert.Equal(t, "add new endpoint", features[0].Description)

	assert.Equal(t, "", features[1].Scope)
	assert.Equal(t, "no scope here", features[1].Description)

	assert.Equal(t, "db", features[2].Scope)
	assert.Equal(t, "migration support", features[2].Description)
	assert.Equal(t, "12345678", features[2].Hash)
}

func TestParse_HashExtraction(t *testing.T) {
	content := `# Changelog

## [1.0.0] - January 1, 2025

### Bug Fixes

- fix crash ([abcdef12](#/abcdef12))
- fix without hash
- **scope**: fix with scope and hash ([99887766](#/99887766))
`

	changelog, err := Parse(content)
	require.NoError(t, err)

	fixes := changelog.Entries[0].Sections["Bug Fixes"]
	require.Len(t, fixes, 3)

	assert.Equal(t, "abcdef12", fixes[0].Hash)
	assert.Equal(t, "fix crash", fixes[0].Description)

	assert.Equal(t, "", fixes[1].Hash)
	assert.Equal(t, "fix without hash", fixes[1].Description)

	assert.Equal(t, "99887766", fixes[2].Hash)
	assert.Equal(t, "scope", fixes[2].Scope)
	assert.Equal(t, "fix with scope and hash", fixes[2].Description)
}

func TestParse_PreservesHeaderPreamble(t *testing.T) {
	content := `# My Custom Changelog

This is a custom header with multiple lines.
It should be preserved exactly.

## [1.0.0] - January 1, 2025

### New Features

- something
`

	changelog, err := Parse(content)
	require.NoError(t, err)

	assert.Contains(t, changelog.Header, "# My Custom Changelog")
	assert.Contains(t, changelog.Header, "This is a custom header with multiple lines.")
	assert.Contains(t, changelog.Header, "It should be preserved exactly.")
}

func TestParse_MultipleSections(t *testing.T) {
	content := `# Changelog

## [1.0.0] - January 1, 2025

### New Features

- feature one

### Bug Fixes

- fix one
- fix two

### Documentation

- updated docs
`

	changelog, err := Parse(content)
	require.NoError(t, err)
	require.Len(t, changelog.Entries, 1)

	entry := changelog.Entries[0]
	names := map[string]bool{}
	for name := range entry.Sections {
		names[name] = true
	}
	assert.Equal(t, map[string]bool{"New Features": true, "Bug Fixes": true, "Documentation": true}, names)
	assert.Equal(t, "updated docs", entry.Sections["Documentation"][0].Description)
}

func TestParse_BinaryContent(t *testing.T) {
	// Content with null bytes should return an error
	binaryContent := "# Changelog\n\x00\x01\x02 binary data here"
	changelog, err := Parse(binaryContent)
	assert.Nil(t, changelog)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "binary data")
}

func TestParse_BinaryContentNullOnly(t *testing.T) {
	// Even a single null byte indicates binary content
	changelog, err := Parse("\x00")
	assert.Nil(t, changelog)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "binary data")
}

func TestParse_MalformedVersionString(t *testing.T) {
	// Malformed version strings should still parse (leniently) with nil Version
	// but the entry itself is preserved
	content := `# Changelog

## [v1.x-not-semver] - January 1, 2025

### New Features

- something new
`

	changelog, err := Parse(content)
	require.NoError(t, err)
	require.Len(t, changelog.Entries, 1)
	assert.Nil(t, changelog.Entries[0].Version)
	assert.Equal(t, "January 1, 2025", changelog.Entries[0].Date)
	assert.Len(t, changelog.Entries[0].Sections["New Features"], 1)
}

func TestParse_TableDriven(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantErr     bool
		wantEntries int
		wantHeader  string
		checkFn     func(t *testing.T, cl *Changelog)
	}{
		{
			name:        "empty file",
			input:       "",
			wantEntries: 0,
			wantHeader:  "",
		},
		{
			name: "header only, no entries",
			input: `# Changelog

All notable changes will be documented here.
`,
			wantEntries: 0,
			wantHeader:  "# Changelog\n\nAll notable changes will be documented here.\n",
		},
		{
			name: "single entry with date",
			input: `# Changelog

## [1.0.0] - March 10, 2025

### New Features

- initial release
`,
			wantEntries: 1,
			checkFn: func(t *testing.T, cl *Changelog) {
				assert.Equal(t, "1.0.0", cl.Entries[0].Version.String())
				assert.Equal(t, "March 10, 2025", cl.Entries[0].Date)
				assert.Len(t, cl.Entries[0].Sections["New Features"], 1)
			},
		},
		{
			name: "dateless entry",
			input: `# Changelog

## [0.1.0]

### Bug Fixes

- patched a thing
`,
			wantEntries: 1,
			checkFn: func(t *testing.T, cl *Changelog) {
				assert.Equal(t, "0.1.0", cl.Entries[0].Version.String())
				assert.Equal(t, "", cl.Entries[0].Date)
			},
		},
		{
			name: "unreleased section followed by versioned entry",
			input: `# Changelog

## [Unreleased]

### New Features

- upcoming feature

## [2.0.0] - February 1, 2025

### Breaking Changes

- removed old API
`,
			wantEntries: 2,
			checkFn: func(t *testing.T, cl *Changelog) {
				// Unreleased entry
				assert.Nil(t, cl.Entries[0].Version)
				assert.Equal(t, "", cl.Entries[0].Date)
				assert.Equal(t, "upcoming feature", cl.Entries[0].Sections["New Features"][0].Description)

				// Versioned entry
				assert.Equal(t, "2.0.0", cl.Entries[1].Version.String())
				assert.Equal(t, "February 1, 2025", cl.Entries[1].Date)
			},
		},
		{
			name: "scope extraction",
			input: `## [1.0.0] - January 1, 2025

### New Features

- **parser**: implement line scanner
- **cli**: add verbose flag
- plain item without scope
`,
			wantEntries: 1,
			checkFn: func(t *testing.T, cl *Changelog) {
				features := cl.Entries[0].Sections["New Features"]
				require.Len(t, features, 3)
				assert.Equal(t, "parser", features[0].Scope)
				assert.Equal(t, "implement line scanner", features[0].Description)
				assert.Equal(t, "cli", features[1].Scope)
				assert.Equal(t, "add verbose flag", features[1].Description)
				assert.Equal(t, "", features[2].Scope)
				assert.Equal(t, "plain item without scope", features[2].Description)
			},
		},
		{
			name: "hash extraction from commit links",
			input: `## [1.0.0] - January 1, 2025

### Bug Fixes

- fix memory leak ([aabb1122](#/aabb1122))
- **net**: fix timeout ([ccdd3344](https://github.com/user/repo/commit/ccdd3344))
`,
			wantEntries: 1,
			checkFn: func(t *testing.T, cl *Changelog) {
				fixes := cl.Entries[0].Sections["Bug Fixes"]
				require.Len(t, fixes, 2)
				assert.Equal(t, "aabb1122", fixes[0].Hash)
				assert.Equal(t, "fix memory leak", fixes[0].Description)
				assert.Equal(t, "ccdd3344", fixes[1].Hash)
				assert.Equal(t, "net", fixes[1].Scope)
				assert.Equal(t, "fix timeout", fixes[1].Description)
			},
		},
		{
			name: "body continuation lines",
			input: `## [1.0.0] - January 1, 2025

### New Features

- add complex feature ([11223344](#/11223344))
  This feature does multiple things.
  It supports various modes of operation.
- simple feature
`,
			wantEntries: 1,
			checkFn: func(t *testing.T, cl *Changelog) {
				features := cl.Entries[0].Sections["New Features"]
				require.Len(t, features, 2)
				assert.Equal(t, "add complex feature", features[0].Description)
				assert.Equal(t, "11223344", features[0].Hash)
				assert.Equal(t, "This feature does multiple things.\nIt supports various modes of operation.", features[0].Body)
				assert.Equal(t, "", features[1].Body)
			},
		},
		{
			name: "multiple versions with multiple sections",
			input: `# Changelog

## [3.0.0] - March 1, 2025

### Breaking Changes

- redesigned the API

### New Features

- added streaming support

## [2.1.0] - February 15, 2025

### Bug Fixes

- fixed edge case in parser

## [2.0.0] - February 1, 2025

### New Features

- major rewrite
`,
			wantEntries: 3,
			checkFn: func(t *testing.T, cl *Changelog) {
				assert.Equal(t, "3.0.0", cl.Entries[0].Version.String())
				assert.Len(t, cl.Entries[0].Sections, 2)
				assert.Equal(t, "2.1.0", cl.Entries[1].Version.String())
				assert.Equal(t, "2.0.0", cl.Entries[2].Version.String())
			},
		},
		{
			name:    "binary content returns error",
			input:   "# Changelog\n\x00binary\x01data",
			wantErr: true,
		},
		{
			name: "malformed version parsed leniently with nil Version",
			input: `## [1.x-not-semver] - January 1, 2025

### New Features

- something
`,
			wantEntries: 1,
			checkFn: func(t *testing.T, cl *Changelog) {
				assert.Nil(t, cl.Entries[0].Version)
				assert.Equal(t, "January 1, 2025", cl.Entries[0].Date)
				assert.Len(t, cl.Entries[0].Sections["New Features"], 1)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cl, err := Parse(tt.input)

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, cl)
			assert.Len(t, cl.Entries, tt.wantEntries)

			if tt.wantHeader != "" {
				assert.Equal(t, tt.wantHeader, cl.Header)
			}

			if tt.checkFn != nil {
				tt.checkFn(t, cl)
			}
		})
	}
}

func TestParse_NonSemverHeadingKeepsLabelThroughRender(t *testing.T) {
	content := "# Changelog\n\n## [Unreleased]\n\n### Fixed\n\n- Rupert fix\n\n## [v0.9] - 2024-12-01\n\n### Fixed\n\n- Gerald fix\n"

	parsed, err := Parse(content)
	require.NoError(t, err)
	require.Len(t, parsed.Entries, 2)
	assert.Equal(t, "v0.9", parsed.Entries[1].Label)
	assert.Empty(t, parsed.Entries[0].Label)

	out, err := Render(DefaultTemplate(), NewChangelogData(parsed.Header, parsed.Entries))
	require.NoError(t, err)
	assert.Contains(t, out, "## [Unreleased]\n")
	assert.Contains(t, out, "## [v0.9] - 2024-12-01\n")
}

func TestParse_VeryLongLineIsNotTruncated(t *testing.T) {
	long := strings.Repeat("a", 200*1024)
	content := "# Changelog\n\n## [1.0.0] - 2025-01-01\n\n### Fixed\n\n- Arthur " + long + "\n\n## [0.9.0] - 2024-12-01\n\n### Fixed\n\n- Gerald fix\n"

	parsed, err := Parse(content)
	require.NoError(t, err)
	require.Len(t, parsed.Entries, 2)
	assert.Equal(t, "Arthur "+long, parsed.Entries[0].Sections["Fixed"][0].Description)
}

func TestParse_NotesHaveNoBlankPadding(t *testing.T) {
	cl, err := Parse("## [1.0.0] - 2024-01-01\n\nSome notes.\n\n### Added\n\n- thing\n")
	require.NoError(t, err)
	assert.Equal(t, "Some notes.", cl.Entries[0].Notes)
}

func TestRender_ReformatIsByteStable(t *testing.T) {
	in := "# Log\n\n## [1.0.0] - 2024-01-01\n\nSome notes.\n\nMore.\n\n### Added\n\n- thing\n  \n  detail\n"
	render := func(text string) string {
		cl, err := Parse(text)
		require.NoError(t, err)
		out, err := Render(DefaultTemplate(), NewChangelogData(cl.Header, cl.Entries).WithFooter(cl.Footer))
		require.NoError(t, err)
		return out
	}
	first := render(in)
	assert.Equal(t, first, render(first))
	assert.Equal(t, first, render(render(first)))
	assert.Equal(t, 1, strings.Count(first, "\n\nSome notes.\n\nMore.\n\n"))
}

func TestParse_OnlyVersionLikeHeadingsAreEntries(t *testing.T) {
	in := "# Rupert\n\n## [Guidelines](CONTRIBUTING.md)\n\nRead these.\n\n## 2.0 Something\n\n## 1.5 (Arthur's notes)\n\n## [v0.9] (2020-01-01)\n\n- last\n\n## 1.0 - first release\n\n## 0.9.0 (January 1, 2024)\n"
	cl, err := Parse(in)
	require.NoError(t, err)
	var got []string
	for _, e := range cl.Entries {
		got = append(got, e.DisplayVersion())
	}
	assert.Equal(t, []string{"v0.9", "1.0", "0.9.0"}, got)
	assert.Contains(t, cl.Header, "## [Guidelines](CONTRIBUTING.md)")
	assert.Contains(t, cl.Header, "## 2.0 Something")
	assert.Equal(t, "2020-01-01", cl.Entries[0].Date)
	assert.Equal(t, "January 1, 2024", cl.Entries[2].Date)
}

func TestParse_ColonInsideBoldScope(t *testing.T) {
	in := "## [1.0.0] - 2024-01-01\n\n### Features\n\n* **core:** add Rupert ([abcdef12](https://example.test/commit/abcdef1234567890abcdef1234567890abcdef12))\n* **api**: add Gerald\n"
	cl, err := Parse(in)
	require.NoError(t, err)
	items := cl.Entries[0].Sections["Features"]
	require.Len(t, items, 2)
	assert.Equal(t, "core", items[0].Scope)
	assert.Equal(t, "add Rupert", items[0].Description)
	assert.Equal(t, "api", items[1].Scope)

	out, err := Render(DefaultTemplate(), NewChangelogData(cl.Header, cl.Entries))
	require.NoError(t, err)
	assert.Contains(t, out, "- **core**: add Rupert (")
	assert.NotContains(t, out, "**core:**")
}

func TestParse_FenceClosesOnlyWithBareMarker(t *testing.T) {
	in := "## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n  ```md\n  ```go\n  ## [9.9.9] - 2099-01-01\n  ````\n\n## [0.9.0] - 2023-01-01\n"
	cl, err := Parse(in)
	require.NoError(t, err)
	require.Len(t, cl.Entries, 2)
	assert.Equal(t, "0.9.0", cl.Entries[1].DisplayVersion())
	assert.Contains(t, cl.Entries[0].Sections["Added"][0].Body, "```go")
}

func TestParse_InlineCodeLineIsNotAFence(t *testing.T) {
	cl, err := Parse("## [1.0.0]\n\n- Rupert\n  ```inline``` text\n\n## [0.9.0]\n")
	require.NoError(t, err)
	assert.Len(t, cl.Entries, 2)
}

func TestParse_KeepsRawVersionText(t *testing.T) {
	in := "## [v1.2.0][] - 2024-01-01\n\n- Rupert\n\n[v1.2.0]: https://example.test/v1.2.0\n"
	cl, err := Parse(in)
	require.NoError(t, err)
	require.NotNil(t, cl.Entries[0].Version)
	assert.Equal(t, "1.2.0", cl.Entries[0].Version.String())
	out := render(t, cl)
	assert.Contains(t, out, "## [v1.2.0][] - 2024-01-01")
	assert.NoError(t, VerifyNoLoss(cl, in, out))
}

func TestParse_TabsInsideFenceSurviveReformat(t *testing.T) {
	in := "## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n```make\nbuild:\n\tgo build\n```\n"
	cl, err := Parse(in)
	require.NoError(t, err)
	assert.Contains(t, cl.Entries[0].Sections["Added"][0].Body, "\n\tgo build\n")
	out := render(t, cl)
	assert.Contains(t, out, "  \tgo build")
	again, err := Parse(out)
	require.NoError(t, err)
	assert.Equal(t, cl.Entries[0].Sections["Added"][0].Body, again.Entries[0].Sections["Added"][0].Body)
}

func TestParse_HeadingInsideHTMLCommentIsNotAnEntry(t *testing.T) {
	in := "# Changelog\n\n<!--\nTemplate:\n## [x.y.z] - date\n## [1.0.0] - example\n-->\n\n## [1.5.0] - 2024-01-01\n\n- Gerald\n"
	cl, err := Parse(in)
	require.NoError(t, err)
	require.Len(t, cl.Entries, 1)
	assert.Equal(t, "1.5.0", cl.Entries[0].DisplayVersion())
	assert.Contains(t, cl.Header, "## [1.0.0] - example")
}

func TestParse_DeeplyIndentedFenceOutsideListIsNotAFence(t *testing.T) {
	in := "## [1.0.0] - 2024-01-01\n\nRupert's notes:\n\n    ```\n\n## [0.9.0] - 2023-01-01\n"
	cl, err := Parse(in)
	require.NoError(t, err)
	var got []string
	for _, e := range cl.Entries {
		got = append(got, e.DisplayVersion())
	}
	assert.Equal(t, []string{"1.0.0", "0.9.0"}, got)
}

func TestParse_HeadingWithTwoParenGroupsRoundTrips(t *testing.T) {
	in := "## 1.0.0 (2025-01-02) (LTS)\n\n- Rupert\n"
	cl, err := Parse(in)
	require.NoError(t, err)
	out := render(t, cl)
	assert.Contains(t, out, "## [1.0.0]")
	assert.Contains(t, out, "## [1.0.0] - (2025-01-02) (LTS)")
	assert.NoError(t, VerifyNoLoss(cl, in, out))
	again, err := Parse(out)
	require.NoError(t, err)
	assert.Equal(t, cl.Entries[0].Date, again.Entries[0].Date)
	assert.Equal(t, cl.Entries[0].Suffix, again.Entries[0].Suffix)
}

func TestParse_BoldLeadInIsOnlyAScopeWhenItLooksLikeOne(t *testing.T) {
	cases := map[string]struct{ in, scope, desc string }{
		"identifier": {"**core:** Rupert added", "core", "Rupert added"},
		"path scope": {"**api/v2:** Gerald added", "api/v2", "Gerald added"},
		"note":       {"**Note:** Rupert was here", "", "**Note:** Rupert was here"},
		"spaces":     {"**Read this first:** Arthur", "", "**Read this first:** Arthur"},
		"warning":    {"**Warning:** Gerald", "", "**Warning:** Gerald"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			cl, err := Parse("## [1.0.0] - 2024-01-01\n\n### Added\n\n- " + c.in + "\n")
			require.NoError(t, err)
			got := cl.Entries[0].Sections["Added"][0]
			assert.Equal(t, c.scope, got.Scope)
			assert.Equal(t, c.desc, got.Description)
		})
	}
}
