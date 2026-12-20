package changelog

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loadFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)
	return string(b)
}

func TestParse_HeadingStyles(t *testing.T) {
	cl, err := Parse(loadFixture(t, "mixed-styles.md"))
	require.NoError(t, err)
	require.Equal(t, []string{"1.0.0", "0.9.0", "v0.8"}, versionsOf(cl.Entries))

	assert.Equal(t, "1.0.0", cl.Entries[0].DisplayVersion())
	assert.Equal(t, "2024-01-01", cl.Entries[0].Date)
	assert.Equal(t, "[YANKED]", cl.Entries[0].Suffix)
	assert.Equal(t, "0.9.0", cl.Entries[1].DisplayVersion())
	assert.Equal(t, "2023-01-01", cl.Entries[1].Date)
	assert.Equal(t, "v0.8", cl.Entries[2].DisplayVersion())
	assert.Nil(t, cl.Entries[2].Version)
}

func TestParse_ReleasePleaseHeading(t *testing.T) {
	cl, err := Parse(loadFixture(t, "release-please.md"))
	require.NoError(t, err)
	require.Equal(t, []string{"1.1.0", "1.0.0"}, versionsOf(cl.Entries))

	assert.Equal(t, "https://github.com/example/gerald/compare/v1.0.0...v1.1.0", cl.Entries[0].Link)
	assert.Equal(t, "2024-03-01", cl.Entries[0].Date)
	assert.Equal(t, "add arthur", cl.Entries[0].Sections["Features"][0].Description)
	// The full hash comes from the link target.
	assert.Equal(t, "abcdef1234567890abcdef1234567890abcdef12", cl.Entries[0].Sections["Features"][0].Hash)
}

func TestParse_KeepAChangelogKeepsHeaderAndFooter(t *testing.T) {
	cl, err := Parse(loadFixture(t, "keepachangelog.md"))
	require.NoError(t, err)

	assert.Contains(t, cl.Header, "### Reading guide")
	assert.Contains(t, cl.Footer, "[1.1.0]: https://github.com/example/rupert/compare/v1.0.0...v1.1.0")
	require.Equal(t, []string{"Unreleased", "1.1.0", "1.0.0"}, versionsOf(cl.Entries))
	assert.Nil(t, cl.Entries[0].Version)
	assert.Equal(t, "Unreleased", cl.Entries[0].DisplayVersion())

	added := cl.Entries[1].Sections["Added"]
	require.Equal(t, []string{"add Gerald endpoint", "star bullet for Arthur"}, sectionDescs(cl.Entries[1], "Added"))
	assert.Equal(t, "api", added[0].Scope)
	assert.Contains(t, added[1].Body, "- nested bullet")
	assert.Contains(t, added[1].Body, "Some prose paragraph")
	assert.Contains(t, added[1].Body, "#### Subheading kept as text")
}

func TestParse_BareHashNeedsExactGeneratedForm(t *testing.T) {
	cl, err := Parse("## [1.0.0] - 2024-01-01\n\n### Fixed\n\n- fix thing (1234567)\n- fix other (abcdef12)\n")
	require.NoError(t, err)
	items := cl.Entries[0].Sections["Fixed"]
	assert.Equal(t, "fix thing (1234567)", items[0].Description)
	assert.Empty(t, items[0].Hash)
	assert.Equal(t, "fix other", items[1].Description)
	assert.Equal(t, "abcdef12", items[1].Hash)
}

func TestParse_BodyKeepsBlankLinesAndRendersTight(t *testing.T) {
	in := "## [1.0.0] - 2024-01-01\n\n### Added\n\n- thing\n  first paragraph\n\n  second paragraph\n- next\n"
	cl, err := Parse(in)
	require.NoError(t, err)
	assert.Equal(t, "first paragraph\n\nsecond paragraph", cl.Entries[0].Sections["Added"][0].Body)

	out, err := Render(DefaultTemplate(), NewChangelogData(cl.Header, cl.Entries))
	require.NoError(t, err)
	assert.Contains(t, out, "- thing\n  first paragraph\n\n  second paragraph\n- next\n")
}

func TestRender_TightWhitespace(t *testing.T) {
	cl, err := Parse(loadFixture(t, "mixed-styles.md"))
	require.NoError(t, err)
	out, err := Render(DefaultTemplate(), NewChangelogData(cl.Header, cl.Entries))
	require.NoError(t, err)

	assert.NotContains(t, out, "\n\n\n")
	assert.True(t, len(out) > 1 && out[len(out)-1] == '\n' && out[len(out)-2] != '\n')
}

func TestParse_FencedHeadingIsNotAnEntry(t *testing.T) {
	cl, err := Parse(loadFixture(t, "fenced.md"))
	require.NoError(t, err)
	require.Equal(t, []string{"1.0.0"}, versionsOf(cl.Entries))

	body := cl.Entries[0].Sections["Added"][0].Body
	assert.Contains(t, body, "## [9.9.9] - 2099-01-01")
	assert.Contains(t, body, "- not a real entry")
	assert.Contains(t, body, "A paragraph after the fence.")
}

func TestParse_OtherToolsHeadingStyles(t *testing.T) {
	cl, err := Parse(loadFixture(t, "standard-version.md"))
	require.NoError(t, err)
	var got []string
	for _, e := range cl.Entries {
		got = append(got, fmt.Sprintf("%s@%d", e.DisplayVersion(), e.Level))
	}
	assert.Equal(t, []string{"2.0.0@2", "1.1.1@3", "1.1.0@2", "1.0.1@3"}, got)
	assert.Equal(t, "2024-02-01", cl.Entries[1].Date)
	assert.Contains(t, cl.Entries[1].Link, "compare/v1.1.0...v1.1.1")
	assert.Contains(t, cl.Entries[0].Sections, "Features")

	cl, err = Parse(loadFixture(t, "conventional-changelog.md"))
	require.NoError(t, err)
	require.Equal(t, []string{"3.0.0", "2.0.0"}, versionsOf(cl.Entries))
	assert.Equal(t, 1, cl.Entries[0].Level)
	assert.Equal(t, "3.0.0", cl.Entries[0].DisplayVersion())
	assert.Equal(t, "2024-05-01", cl.Entries[0].Date)

	cl, err = Parse(loadFixture(t, "reference-style.md"))
	require.NoError(t, err)
	require.Equal(t, []string{"Unreleased", "2.0.0", "1.0.0"}, versionsOf(cl.Entries))
	assert.Equal(t, "[]", cl.Entries[1].Ref)
	assert.Equal(t, "2024-03-01", cl.Entries[1].Date)
	assert.Equal(t, "[v1]", cl.Entries[2].Ref)

	cl, err = Parse(loadFixture(t, "setext.md"))
	require.NoError(t, err)
	require.Equal(t, []string{"1.0.0", "0.9.0"}, versionsOf(cl.Entries))
	assert.Equal(t, 2, cl.Entries[0].Level)
	assert.Equal(t, "2024-02-01", cl.Entries[0].Date)
	assert.Equal(t, 1, cl.Entries[1].Level)
	assert.Contains(t, cl.Entries[1].Sections, "Fixed")
}

func TestRender_KeepsHeadingLevelAndReference(t *testing.T) {
	for _, name := range []string{"standard-version.md", "conventional-changelog.md", "reference-style.md", "setext.md"} {
		t.Run(name, func(t *testing.T) {
			in := loadFixture(t, name)
			cl, err := Parse(in)
			require.NoError(t, err)
			out, err := Render(DefaultTemplate(), NewChangelogData(cl.Header, cl.Entries).WithFooter(cl.Footer))
			require.NoError(t, err)
			require.NoError(t, VerifyNoLoss(cl, in, out))
			again, err := Parse(out)
			require.NoError(t, err)
			require.Equal(t, versionsOf(cl.Entries), versionsOf(again.Entries))
			for i := range cl.Entries {
				assert.Equal(t, cl.Entries[i].Level, again.Entries[i].Level)
				assert.Equal(t, cl.Entries[i].Ref, again.Entries[i].Ref)
				assert.Equal(t, cl.Entries[i].Link, again.Entries[i].Link)
			}
		})
	}
}

func TestParse_SectionHeadingsAtDeeperLevelsStaySections(t *testing.T) {
	cl, err := Parse("## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n\n### Notes for Gerald\n\n- other\n")
	require.NoError(t, err)
	require.Equal(t, []string{"1.0.0"}, versionsOf(cl.Entries))
	assert.Contains(t, cl.Entries[0].Sections, "Notes for Gerald")
}

func TestParse_TrailingCommentBlock(t *testing.T) {
	entry := "## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n"
	for name, tc := range map[string]struct{ in, trailer string }{
		"single line":    {entry + "\n<!-- generated -->\n", "<!-- generated -->"},
		"multi line":     {entry + "\n<!-- Gerald\nwas here -->\n", "<!-- Gerald\nwas here -->"},
		"two blocks":     {entry + "\n<!-- a -->\n\n<!-- b -->\n", "<!-- a -->\n\n<!-- b -->"},
		"after footer":   {entry + "\n[1.0.0]: https://example.com/1\n\n<!-- end -->\n", "<!-- end -->"},
		"glued to item":  {entry + "<!-- generated -->\n", ""},
		"with text":      {entry + "\n<!-- a --> Arthur\n", ""},
		"not at the end": {entry + "\n<!-- a -->\n\n- more\n", ""},
		"unclosed":       {entry + "\n<!-- a\n", ""},
	} {
		t.Run(name, func(t *testing.T) {
			cl, err := Parse(tc.in)
			require.NoError(t, err)
			assert.Equal(t, tc.trailer, cl.Trailer)
			if tc.trailer != "" {
				assert.NotContains(t, cl.Entries[0].Sections["Added"][0].Body, "<!--")
			}
		})
	}
}
