package services

import (
	"fmt"
	"text/template"

	"github.com/myerscode/ship/internal/git"
	"github.com/purpleclay/gitz/gittest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/myerscode/ship/internal/changelog"
	"github.com/myerscode/ship/internal/version"
)

const fixtureDir = "../changelog/testdata"

func copyFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixtureDir, name))
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "CHANGELOG.md")
	require.NoError(t, os.WriteFile(path, b, 0o644))
	return path
}

func reformatFixture(t *testing.T, path string) string {
	t.Helper()
	out, err := NewChangelogService(nil, nil).Reformat(path, nil)
	require.NoError(t, err)
	return out
}

func TestReformat_RealWorldFixturesKeepContent(t *testing.T) {
	cases := map[string][]string{
		"keepachangelog.md": {
			"### Reading guide",
			"This `###` appears before the first entry and belongs to the header.",
			"## [Unreleased]",
			"### Added",
			"- **api**: add Gerald endpoint",
			"- star bullet for Arthur",
			"- nested bullet",
			"- tab nested bullet",
			"Some prose paragraph that the author wrote by hand.",
			"#### Subheading kept as text",
			"- fix crash (see issue (1234567))",
			"[Unreleased]: https://github.com/example/rupert/compare/v1.1.0...HEAD",
			"[1.0.0]: https://github.com/example/rupert/releases/tag/v1.0.0",
		},
		"release-please.md": {
			"## [1.1.0](https://github.com/example/gerald/compare/v1.0.0...v1.1.0) - 2024-03-01",
			"- add arthur",
			"- fix rupert",
			"- first",
		},
		"mixed-styles.md": {
			"## [1.0.0] - 2024-01-01 [YANKED]",
			"## [0.9.0] - 2023-01-01",
			"## [v0.8] - 2022-01-01",
			"- unbracketed entry for Gerald",
		},
	}
	for name, wants := range cases {
		t.Run(name, func(t *testing.T) {
			path := copyFixture(t, name)
			out := reformatFixture(t, path)
			for _, want := range wants {
				assert.Contains(t, out, want)
			}

			// A second pass over the output changes nothing.
			require.NoError(t, os.WriteFile(path, []byte(out), 0o644))
			assert.Equal(t, out, reformatFixture(t, path))
		})
	}
}

func TestReformat_FailsRatherThanLosingContent(t *testing.T) {
	path := copyFixture(t, "keepachangelog.md")
	tmplPath := filepath.Join(t.TempDir(), "min.tmpl")
	require.NoError(t, os.WriteFile(tmplPath, []byte("{{.Header}}{{range .Entries}}## [{{.Version}}]\n{{end}}"), 0o644))
	tmpl, err := changelog.LoadTemplate(tmplPath)
	require.NoError(t, err)

	_, err = NewChangelogService(nil, nil).Reformat(path, tmpl)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reformat would lose data")
}

func TestReformat_KeepsHeaderWhenSectionHeadingPrecedesFirstEntry(t *testing.T) {
	out := reformatFixture(t, copyFixture(t, "keepachangelog.md"))
	assert.True(t, strings.HasPrefix(out, "# Changelog\n\nAll notable changes to Rupert's project"))
}

func TestInsertEntry_IgnoresHeadingsInsideCodeFences(t *testing.T) {
	existing := "# Changelog\n\nExample of the format:\n\n```markdown\n## [9.9.9] - 2099-01-01\n```\n\n## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n"
	entry := changelog.ChangelogEntry{Version: version.New(1, 1, 0), Date: "2024-02-01"}

	got, err := insertEntriesIntoChangelog(existing, []changelog.ChangelogEntry{entry}, nil)
	require.NoError(t, err)

	fenceAt := strings.Index(got, "## [9.9.9]")
	newAt := strings.Index(got, "## [1.1.0]")
	oldAt := strings.Index(got, "## [1.0.0]")
	assert.Greater(t, newAt, fenceAt, "new entry goes after the fenced example")
	assert.Less(t, newAt, oldAt)
}

func TestReformat_KeepsFencedHeadingsAsContent(t *testing.T) {
	out := reformatFixture(t, copyFixture(t, "fenced.md"))
	assert.Contains(t, out, "  ## [9.9.9] - 2099-01-01")
	assert.Contains(t, out, "  - not a real entry")
	assert.Equal(t, 1, strings.Count(out, "\n## ["), "the fenced heading is not an entry")
}

func TestReformatAndInsert_PreserveBOMAndCRLF(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(fixtureDir, "keepachangelog.md"))
	require.NoError(t, err)
	crlf := "\uFEFF" + strings.ReplaceAll(string(b), "\n", "\r\n")
	path := filepath.Join(t.TempDir(), "CHANGELOG.md")
	require.NoError(t, os.WriteFile(path, []byte(crlf), 0o644))

	assertWindowsEndings := func(t *testing.T, text string) {
		t.Helper()
		assert.True(t, strings.HasPrefix(text, "\uFEFF# Changelog"))
		assert.Equal(t, strings.Count(text, "\n"), strings.Count(text, "\r\n"), "no bare LF")
	}

	out := reformatFixture(t, path)
	assertWindowsEndings(t, out)

	entry := changelog.ChangelogEntry{Version: version.New(1, 2, 0), Date: "2024-04-01"}
	got, err := insertEntriesIntoChangelog(crlf, []changelog.ChangelogEntry{entry}, nil)
	require.NoError(t, err)
	assertWindowsEndings(t, got)
	assert.Contains(t, got, "## [1.2.0] - 2024-04-01\r\n")
}

func TestInsertEntry_LFFileStaysLF(t *testing.T) {
	entry := changelog.ChangelogEntry{Version: version.New(1, 2, 0), Date: "2024-04-01"}
	got, err := insertEntriesIntoChangelog("# Changelog\n\n## [1.0.0] - 2024-01-01\n", []changelog.ChangelogEntry{entry}, nil)
	require.NoError(t, err)
	assert.NotContains(t, got, "\r")
}

func writeTemplate(t *testing.T, text string) *template.Template {
	t.Helper()
	path := filepath.Join(t.TempDir(), "entry.tmpl")
	require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
	tmpl, err := changelog.LoadTemplate(path)
	require.NoError(t, err)
	return tmpl
}

func TestInsertEntry_CustomTemplateStaysIdempotent(t *testing.T) {
	tmpl := writeTemplate(t, "{{range .Entries}}## {{.Version}} ({{.Date}})\n\n{{end}}")
	entry := changelog.ChangelogEntry{Version: version.New(1, 1, 0), Date: "2024-02-01"}

	once, err := insertEntriesIntoChangelog("# Changelog\n\n## 1.0.0 (2024-01-01)\n", []changelog.ChangelogEntry{entry}, tmpl)
	require.NoError(t, err)

	_, err = insertEntriesIntoChangelog(once, []changelog.ChangelogEntry{entry}, tmpl)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestInsertEntry_RefusesTemplateWithUnrecognisedHeading(t *testing.T) {
	tmpl := writeTemplate(t, "{{range .Entries}}Release {{.Version}}\n\n{{end}}")
	entry := changelog.ChangelogEntry{Version: version.New(1, 1, 0), Date: "2024-02-01"}

	_, err := insertEntriesIntoChangelog("# Changelog\n", []changelog.ChangelogEntry{entry}, tmpl)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "recognise")
}

func TestInsertEntry_OnlyUnreleasedGoesBeforeLinkFooter(t *testing.T) {
	existing := "# Changelog\n\nIntro by Rupert.\n\n## [Unreleased]\n\n### Added\n\n- Gerald\n\n[Unreleased]: https://example.com/compare/v1.0.0...HEAD\n"
	entry := changelog.ChangelogEntry{Version: version.New(1, 0, 0), Date: "2024-02-01"}

	got, err := insertEntriesIntoChangelog(existing, []changelog.ChangelogEntry{entry}, nil)
	require.NoError(t, err)
	assert.Less(t, strings.Index(got, "## [Unreleased]"), strings.Index(got, "## [1.0.0]"))
	assert.Less(t, strings.Index(got, "## [1.0.0]"), strings.Index(got, "[Unreleased]:"))
	assert.True(t, strings.HasSuffix(got, "[Unreleased]: https://example.com/compare/v1.0.0...HEAD\n"))
}

func TestExecuteOperation_UpdateAddsEveryMissingTag(t *testing.T) {
	gittest.InitRepository(t)
	svc := NewChangelogService(git.NewService(git.Config{Path: "."}), nil)
	for i, tag := range []string{"v1.0.0", "v1.1.0", "v1.2.0"} {
		name := fmt.Sprintf("f%d.txt", i)
		gittest.WriteFile(t, name, "x", 0644)
		gittest.StageFile(t, name)
		gittest.Commit(t, fmt.Sprintf("feat: Arthur change %d", i))
		gittest.Tag(t, tag)
	}

	out := filepath.Join(t.TempDir(), "CHANGELOG.md")
	require.NoError(t, os.WriteFile(out, []byte("# Changelog\n\n## [Unreleased]\n\n## [1.0.0] - 2024-01-01\n\n### Added\n\n- first\n"), 0o644))

	op, err := svc.DetermineOperation(out, false)
	require.NoError(t, err)
	require.NoError(t, svc.ExecuteOperation(op, nil, nil))

	written, err := os.ReadFile(out)
	require.NoError(t, err)
	text := string(written)
	unreleased, v120, v110, v100 := strings.Index(text, "## [Unreleased]"), strings.Index(text, "## [1.2.0]"), strings.Index(text, "## [1.1.0]"), strings.Index(text, "## [1.0.0]")
	assert.True(t, unreleased < v120 && v120 < v110 && v110 < v100, "order is Unreleased, 1.2.0, 1.1.0, 1.0.0")

	err = svc.ExecuteOperation(op, nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestInsertEntry_UnclosedFenceInBodyKeepsOlderEntries(t *testing.T) {
	existing := "# Changelog\n\n## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n"
	entry := changelog.ChangelogEntry{
		Version: version.New(1, 1, 0), Date: "2024-02-01",
		Sections: map[string][]git.ConventionalCommit{
			"Added": {{Description: "Gerald", Body: "Example:\n```sh\nship x"}},
		},
	}
	got, err := insertEntriesIntoChangelog(existing, []changelog.ChangelogEntry{entry}, nil)
	require.NoError(t, err)
	parsed, err := changelog.ParseQuiet(got)
	require.NoError(t, err)
	require.Len(t, parsed.Entries, 2)
	assert.Equal(t, "1.0.0", parsed.Entries[1].DisplayVersion())
}

func TestVerifyMerged_RefusesWhenAnEntryDisappears(t *testing.T) {
	before, err := changelog.ParseQuiet("## [1.0.0]\n\n## [0.9.0]\n")
	require.NoError(t, err)
	added := []changelog.ChangelogEntry{{Version: version.New(1, 1, 0)}}
	err = verifyMerged(before, "## [1.1.0]\n\n```\n## [1.0.0]\n\n## [0.9.0]\n", added)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no longer be readable")
}

func TestInsertEntry_MixedMajorAndPatchHeadings(t *testing.T) {
	existing := loadStandardVersion(t)
	got, err := insertEntriesIntoChangelog(existing, []changelog.ChangelogEntry{changelog.ChangelogEntry{Version: version.New(2, 1, 0), Date: "2024-04-01"}}, nil)
	require.NoError(t, err)
	assert.Less(t, strings.Index(got, "## [2.1.0]"), strings.Index(got, "## [2.0.0]"))
	parsed, err := changelog.ParseQuiet(got)
	require.NoError(t, err)
	require.Len(t, parsed.Entries, 5)

	_, err = insertEntriesIntoChangelog(existing, []changelog.ChangelogEntry{changelog.ChangelogEntry{Version: version.New(1, 1, 1)}}, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func loadStandardVersion(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixtureDir, "standard-version.md"))
	require.NoError(t, err)
	return string(b)
}

func TestInsertEntry_AnchorsOnlyOnVersionLikeHeadings(t *testing.T) {
	existing := "# Changelog\n\n## [Guidelines](CONTRIBUTING.md)\n\nRead first.\n\n## 2.0 Something\n\n## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n"
	got, err := insertEntriesIntoChangelog(existing, []changelog.ChangelogEntry{changelog.ChangelogEntry{Version: version.New(1, 1, 0), Date: "2024-02-01"}}, nil)
	require.NoError(t, err)
	assert.Less(t, strings.Index(got, "## 2.0 Something"), strings.Index(got, "## [1.1.0]"))
	assert.Less(t, strings.Index(got, "## [1.1.0]"), strings.Index(got, "## [1.0.0]"))
}

// Every real-world fixture either reformats to a stable result that keeps all
// entries or is refused with a message; it is never silently altered.
func TestReformat_FixturesAreStableOrRefused(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(fixtureDir, "*.md"))
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			path := copyFixture(t, filepath.Base(f))
			first, err := NewChangelogService(nil, nil).Reformat(path, nil)
			if err != nil {
				assert.Contains(t, err.Error(), "reformat would")
				return
			}
			require.NoError(t, os.WriteFile(path, []byte(first), 0o644))
			second, err := NewChangelogService(nil, nil).Reformat(path, nil)
			require.NoError(t, err)
			assert.Equal(t, first, second)

			before, _ := os.ReadFile(f)
			orig, err := changelog.ParseQuiet(string(before))
			require.NoError(t, err)
			again, err := changelog.ParseQuiet(first)
			require.NoError(t, err)
			assert.Len(t, again.Entries, len(orig.Entries))
		})
	}
}

func TestInsert_NeverLandsInsideHTMLComment(t *testing.T) {
	existing := "# Changelog\n\n<!--\nTemplate:\n## [x.y.z] - date\n## [1.0.0] - example\n-->\n\n## [1.5.0] - 2024-01-01\n\n- Gerald\n"
	got, err := insertEntriesIntoChangelog(existing, []changelog.ChangelogEntry{{Version: version.New(2, 0, 0), Date: "2024-02-01"}}, nil)
	require.NoError(t, err)
	assert.Contains(t, got, "-->\n\n## [2.0.0]")
	assert.Less(t, strings.Index(got, "-->"), strings.Index(got, "## [2.0.0]"))
	assert.Less(t, strings.Index(got, "## [2.0.0]"), strings.Index(got, "## [1.5.0]"))
}

func TestReformat_HeaderlessFileStaysHeaderless(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CHANGELOG.md")
	require.NoError(t, os.WriteFile(path, []byte("## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n"), 0o644))
	got, err := NewChangelogService(nil, nil).Reformat(path, nil)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(got, "## [1.0.0] - 2024-01-01"), got)
	assert.NotContains(t, got, "Keep a Changelog")
}

func TestInsert_BOMOnlyFileIsTreatedAsEmpty(t *testing.T) {
	got, err := insertEntriesIntoChangelog("\uFEFF", []changelog.ChangelogEntry{{Version: version.New(1, 0, 0), Date: "2024-01-01"}}, nil)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(got, "\uFEFF# Changelog"), got)
	assert.Contains(t, got, "## [1.0.0] - 2024-01-01")
}

func TestReformat_EveryFixtureSucceedsTwiceByteIdentically(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(fixtureDir, "*.md"))
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, f := range files {
		name := filepath.Base(f)
		t.Run(name, func(t *testing.T) {
			path := copyFixture(t, name)
			first := reformatFixture(t, path)
			require.NoError(t, os.WriteFile(path, []byte(first), 0o644))
			assert.Equal(t, first, reformatFixture(t, path))
		})
	}
}

func TestReformat_KeepsATrailingCommentBlockVerbatim(t *testing.T) {
	out := reformatFixture(t, copyFixture(t, "git-cliff.md"))
	assert.True(t, strings.HasSuffix(out, "- Initial release\n\n<!-- generated by git-cliff -->\n"), out)
}

func TestReformat_StillRefusesNestedBlocksAfterTheLastItem(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CHANGELOG.md")
	in := "## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n\n1. Gerald\n\n<!-- generated -->\n"
	require.NoError(t, os.WriteFile(path, []byte(in), 0o644))

	_, err := NewChangelogService(nil, nil).Reformat(path, nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "follows a list item")
}

func TestInsertEntry_KeepsTheTrailingCommentLast(t *testing.T) {
	existing := "# Changelog\n\n## [1.1.0] - 2024-01-01\n\n### Added\n\n- Rupert\n\n<!-- generated by git-cliff -->\n"
	entry := changelog.ChangelogEntry{Version: version.New(1, 0, 0), Date: "2023-01-01"}

	got, err := insertEntriesIntoChangelog(existing, []changelog.ChangelogEntry{entry}, nil)

	require.NoError(t, err)
	assert.Less(t, strings.Index(got, "## [1.0.0]"), strings.Index(got, "<!-- generated by git-cliff -->"))
	assert.True(t, strings.HasSuffix(got, "<!-- generated by git-cliff -->\n"), got)
}
