package services

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/template"

	"github.com/myerscode/ship/internal/changelog"
	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/version"

	"github.com/purpleclay/gitz/gittest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInsertEntryIntoChangelog_IntoExistingChangelog(t *testing.T) {
	existing := `# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - January 1, 2025

### New Features

- initial release ([abc12345](#/abc1234500000000))

`

	newEntry := changelog.ChangelogEntry{
		Version: version.New(2, 0, 0),
		Date:    "January 15, 2025",
		Sections: map[string][]git.ConventionalCommit{
			"New Features": {{Type: "feat", Description: "new feature", Hash: "abc12345deadbeef"}},
		},
	}

	result, err := insertEntriesIntoChangelog(existing, []changelog.ChangelogEntry{newEntry}, nil)
	require.NoError(t, err)

	// Header is preserved
	assert.Contains(t, result, "# Changelog")
	assert.Contains(t, result, "Keep a Changelog")

	// New entry appears first (before existing 1.0.0)
	newIdx := strings.Index(result, "## [2.0.0]")
	oldIdx := strings.Index(result, "## [1.0.0]")
	assert.Greater(t, oldIdx, newIdx, "new entry should appear before existing entry")

	// Existing entry is preserved
	assert.Contains(t, result, "## [1.0.0] - January 1, 2025")
	assert.Contains(t, result, "initial release")

	// New entry content is present
	assert.Contains(t, result, "## [2.0.0] - January 15, 2025")
	assert.Contains(t, result, "new feature")
}

func TestInsertEntryIntoChangelog_DuplicateVersionDetection(t *testing.T) {
	existing := `# Changelog

All notable changes to this project will be documented in this file.

## [1.0.0] - January 1, 2025

### Bug Fixes

- fix something ([aabb1122](#/aabb112233445566))

`

	duplicateEntry := changelog.ChangelogEntry{
		Version: version.New(1, 0, 0),
		Date:    "January 10, 2025",
		Sections: map[string][]git.ConventionalCommit{
			"New Features": {{Type: "feat", Description: "duplicate", Hash: "dead1234beefcafe"}},
		},
	}

	_, err := insertEntriesIntoChangelog(existing, []changelog.ChangelogEntry{duplicateEntry}, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "1.0.0")
	assert.Contains(t, err.Error(), "already exists")
}

func TestInsertEntryIntoChangelog_WithCustomTemplate(t *testing.T) {
	existing := `# Changelog

All notable changes to this project will be documented in this file.

## [1.0.0] - January 1, 2025

### New Features

- initial release ([abc12345](#/abc1234500000000))

`

	newEntry := changelog.ChangelogEntry{
		Version: version.New(2, 0, 0),
		Date:    "January 15, 2025",
		Sections: map[string][]git.ConventionalCommit{
			"New Features": {{Type: "feat", Description: "awesome feature", Hash: "dead1234beefcafe"}},
		},
	}

	customTmpl := template.Must(
		template.New("changelog").Funcs(template.FuncMap{
			"splitLines": func(s string) []string { return strings.Split(s, "\n") },
		}).Parse(`{{.Header}}{{range .Entries}}## {{.Version}} ({{.Date}})

{{range .Sections}}**{{.Name}}**

{{range .Commits}}- {{.Description}}
{{end}}
{{end}}
{{end}}`),
	)

	result, err := insertEntriesIntoChangelog(existing, []changelog.ChangelogEntry{newEntry}, customTmpl)
	require.NoError(t, err)

	// Custom template format: "## 2.0.0 (January 15, 2025)" instead of "## [2.0.0] - January 15, 2025"
	assert.Contains(t, result, "## 2.0.0 (January 15, 2025)")
	assert.Contains(t, result, "**New Features**")
	assert.Contains(t, result, "- awesome feature")

	// Existing entries are left untouched, not re-rendered through the custom template
	assert.Contains(t, result, "## [1.0.0] - January 1, 2025")
}

func TestInsertEntryIntoChangelog_HeaderOnlyChangelog(t *testing.T) {
	existing := `# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

`

	firstEntry := changelog.ChangelogEntry{
		Version: version.New(1, 0, 0),
		Date:    "January 1, 2025",
		Sections: map[string][]git.ConventionalCommit{
			"New Features": {{Type: "feat", Description: "first release", Hash: "1111222233334444"}},
		},
	}

	result, err := insertEntriesIntoChangelog(existing, []changelog.ChangelogEntry{firstEntry}, nil)
	require.NoError(t, err)

	// Header is preserved
	assert.Contains(t, result, "# Changelog")
	assert.Contains(t, result, "Keep a Changelog")

	// First entry is present
	assert.Contains(t, result, "## [1.0.0] - January 1, 2025")
	assert.Contains(t, result, "first release")
}

func TestReformat_PreservesAllEntries(t *testing.T) {
	// Create a temp changelog file
	content := `# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [2.0.0] - February 1, 2025

### New Features

- second feature ([bbbb2222](#/bbbb222233334444))

## [1.0.0] - January 1, 2025

### Bug Fixes

- initial fix ([cccc3333](#/cccc333344445555))

`
	tmpFile := t.TempDir() + "/CHANGELOG.md"
	require.NoError(t, writeTestFile(tmpFile, content))

	cs := &ChangelogService{}
	result, err := cs.Reformat(tmpFile, nil)
	require.NoError(t, err)

	// Both entries are preserved
	assert.Contains(t, result, "## [2.0.0] - February 1, 2025")
	assert.Contains(t, result, "second feature")
	assert.Contains(t, result, "## [1.0.0] - January 1, 2025")
	assert.Contains(t, result, "initial fix")

	// Header is preserved
	assert.Contains(t, result, "# Changelog")
	assert.Contains(t, result, "Keep a Changelog")
}

func TestReformat_WithCustomTemplate(t *testing.T) {
	content := `# Changelog

All notable changes to this project will be documented in this file.

## [1.0.0] - January 1, 2025

### New Features

- awesome feature ([abc12345](#/abc1234500000000))

`
	tmpFile := t.TempDir() + "/CHANGELOG.md"
	require.NoError(t, writeTestFile(tmpFile, content))

	// Custom template that still produces parseable output (uses ## [version] - date format)
	customTmpl := template.Must(
		template.New("changelog").Funcs(template.FuncMap{
			"splitLines": func(s string) []string { return strings.Split(s, "\n") },
		}).Parse(`{{.Header}}{{range .Entries}}## [{{.Version}}] - {{.Date}}

{{range .Sections}}### {{.Name}}

{{range .Commits}}- {{.Description}} ([{{.ShortHash}}]({{.Link}}))
{{end}}
{{end}}{{end}}`),
	)

	cs := &ChangelogService{}
	result, err := cs.Reformat(tmpFile, customTmpl)
	require.NoError(t, err)

	// Entry content preserved
	assert.Contains(t, result, "## [1.0.0] - January 1, 2025")
	assert.Contains(t, result, "### New Features")
	assert.Contains(t, result, "- awesome feature")
}

func TestReformat_NonParseableTemplateReturnsError(t *testing.T) {
	content := `# Changelog

All notable changes to this project will be documented in this file.

## [1.0.0] - January 1, 2025

### New Features

- awesome feature ([abc12345](#/abc1234500000000))

`
	tmpFile := t.TempDir() + "/CHANGELOG.md"
	require.NoError(t, writeTestFile(tmpFile, content))

	// Custom template that produces non-parseable output (no ## [version] format)
	customTmpl := template.Must(
		template.New("changelog").Funcs(template.FuncMap{
			"splitLines": func(s string) []string { return strings.Split(s, "\n") },
		}).Parse(`{{.Header}}{{range .Entries}}## {{.Version}} ({{.Date}})

{{range .Sections}}**{{.Name}}**

{{range .Commits}}- {{.Description}}
{{end}}
{{end}}
{{end}}`),
	)

	cs := &ChangelogService{}
	_, err := cs.Reformat(tmpFile, customTmpl)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reformat would lose data")
}

func TestReformat_DryRunDoesNotWriteFile(t *testing.T) {
	content := `# Changelog

All notable changes to this project will be documented in this file.

## [1.0.0] - January 1, 2025

### New Features

- awesome feature ([abc12345](#/abc1234500000000))

`
	tmpFile := t.TempDir() + "/CHANGELOG.md"
	require.NoError(t, writeTestFile(tmpFile, content))

	cs := &ChangelogService{}
	result, err := cs.Reformat(tmpFile, nil)
	require.NoError(t, err)
	assert.NotEmpty(t, result)

	// Verify the original file is unchanged (Reformat is read-only / dry-run safe)
	fileContent, err := os.ReadFile(tmpFile)
	require.NoError(t, err)
	assert.Equal(t, content, string(fileContent), "Reformat should not modify the file on disk")
}

func TestReformat_FileNotFound(t *testing.T) {
	cs := &ChangelogService{}
	_, err := cs.Reformat("/nonexistent/path/CHANGELOG.md", nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read changelog")
}

func writeTestFile(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}

func TestInsertEntryIntoChangelog_PreservesMultipleExistingEntries(t *testing.T) {
	existing := `# Changelog

All notable changes to this project will be documented in this file.

## [3.0.0] - March 1, 2025

### Breaking Changes

- breaking thing ([aaaa1111](#/aaaa111122223333))

## [2.0.0] - February 1, 2025

### New Features

- second feature ([bbbb2222](#/bbbb222233334444))

## [1.0.0] - January 1, 2025

### Bug Fixes

- initial fix ([cccc3333](#/cccc333344445555))

`

	newEntry := changelog.ChangelogEntry{
		Version: version.New(4, 0, 0),
		Date:    "April 1, 2025",
		Sections: map[string][]git.ConventionalCommit{
			"New Features": {{Type: "feat", Description: "latest feature", Hash: "dddd444455556666"}},
		},
	}

	result, err := insertEntriesIntoChangelog(existing, []changelog.ChangelogEntry{newEntry}, nil)
	require.NoError(t, err)

	// New entry comes first
	assert.Contains(t, result, "## [4.0.0] - April 1, 2025")
	assert.Contains(t, result, "latest feature")

	// All existing entries are preserved
	assert.Contains(t, result, "## [3.0.0] - March 1, 2025")
	assert.Contains(t, result, "breaking thing")
	assert.Contains(t, result, "## [2.0.0] - February 1, 2025")
	assert.Contains(t, result, "second feature")
	assert.Contains(t, result, "## [1.0.0] - January 1, 2025")
	assert.Contains(t, result, "initial fix")

	// Verify ordering: 4.0.0 > 3.0.0 > 2.0.0 > 1.0.0
	idx4 := strings.Index(result, "## [4.0.0]")
	idx3 := strings.Index(result, "## [3.0.0]")
	idx2 := strings.Index(result, "## [2.0.0]")
	idx1 := strings.Index(result, "## [1.0.0]")
	assert.Greater(t, idx3, idx4)
	assert.Greater(t, idx2, idx3)
	assert.Greater(t, idx1, idx2)
}

func TestInsertEntryIntoChangelog_LeavesExistingContentByteIdentical(t *testing.T) {
	head := "# Changelog\n\nHand written intro.\n\n"
	tail := `## [Unreleased]

* Rupert's loose bullet

## [v0.9] - 2024-12-01

Prose from Gerald that must survive.

### Fixed

* Arthur fix ([abc1234](https://example.com/commit/abc1234def))

[1.0.0]: https://example.com/compare/v0.9...v1.0.0
`
	newEntry := changelog.ChangelogEntry{
		Version: version.New(1, 0, 0),
		Date:    "January 1, 2025",
		Sections: map[string][]git.ConventionalCommit{
			"New Features": {{Type: "feat", Description: "shiny", Hash: "abc12345deadbeef"}},
		},
	}

	result, err := insertEntriesIntoChangelog(head+tail, []changelog.ChangelogEntry{newEntry}, nil)
	require.NoError(t, err)

	// Unreleased stays on top; the new entry goes directly below it.
	unreleased := "## [Unreleased]\n\n* Rupert's loose bullet\n\n"
	rest := strings.TrimPrefix(tail, unreleased)
	assert.True(t, strings.HasPrefix(result, head+unreleased+"## [1.0.0] - January 1, 2025"))
	assert.True(t, strings.HasSuffix(result, rest), "everything after the insertion point is untouched")
}

func TestExecuteOperation_CreateIncludesUpcomingVersion(t *testing.T) {
	gittest.InitRepository(t)
	svc := NewChangelogService(git.NewService(git.Config{Path: "."}), nil)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: Rupert feature")
	gittest.Tag(t, "v1.0.0")
	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "fix: Gerald fix")

	for _, regenerate := range []bool{false, true} {
		out := filepath.Join(t.TempDir(), "CHANGELOG.md")
		if regenerate {
			require.NoError(t, os.WriteFile(out, []byte("# Changelog\n"), 0o644))
		}
		op, err := svc.DetermineOperation(out, regenerate)
		require.NoError(t, err)

		preview, err := svc.GeneratePreview(op, version.New(1, 1, 0), nil)
		require.NoError(t, err)
		require.NoError(t, svc.ExecuteOperation(op, version.New(1, 1, 0), nil))

		written, err := os.ReadFile(out)
		require.NoError(t, err)
		assert.Equal(t, preview, string(written))
		assert.Contains(t, string(written), "Gerald fix")
		assert.Less(t, strings.Index(string(written), "## [1.1.0]"), strings.Index(string(written), "## [1.0.0]"))
	}
}

func TestExecuteOperation_CreateReturnsTemplateError(t *testing.T) {
	svc := NewChangelogService(nil, nil)
	out := filepath.Join(t.TempDir(), "CHANGELOG.md")
	op := &ChangelogOperation{Type: "create", OutputPath: out, Entries: []changelog.ChangelogEntry{{Version: version.New(1, 0, 0)}}}
	broken := template.Must(template.New("x").Parse("{{.Missing}}"))

	_, err := svc.GeneratePreview(op, nil, broken)
	require.Error(t, err)
	require.Error(t, svc.ExecuteOperation(op, nil, broken))
	assert.NoFileExists(t, out)
}

func TestReformat_RejectsTemplateThatDropsCommits(t *testing.T) {
	content := "# Changelog\n\n## [1.0.0] - January 1, 2025\n\n### New Features\n\n- Rupert feature (abc12345)\n- Gerald feature (def67890)\n"
	path := filepath.Join(t.TempDir(), "CHANGELOG.md")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))

	lossy := template.Must(template.New("changelog").Parse(`{{.Header}}{{range .Entries}}## [{{.Version}}] - {{.Date}}

{{range .Sections}}### {{.Name}}

{{range $i, $c := .Commits}}{{if eq $i 0}}- {{$c.Description}}
{{end}}{{end}}{{end}}{{end}}`))

	_, err := (&ChangelogService{}).Reformat(path, lossy)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reformat would lose data")
}

func TestExecuteOperation_UpdateWithoutVersionedEntryAddsEveryTag(t *testing.T) {
	gittest.InitRepository(t)
	svc := NewChangelogService(git.NewService(git.Config{Path: "."}), nil)

	for i, tag := range []string{"v1.0.0", "v1.1.0"} {
		name := fmt.Sprintf("f%d.txt", i)
		gittest.WriteFile(t, name, "a", 0644)
		gittest.StageFile(t, name)
		gittest.Commit(t, fmt.Sprintf("feat: Rupert feature %d", i))
		gittest.Tag(t, tag)
	}

	out := filepath.Join(t.TempDir(), "CHANGELOG.md")
	require.NoError(t, os.WriteFile(out, []byte("# Changelog\n\n## [Unreleased]\n\n- Gerald's notes\n"), 0o644))
	has, err := svc.HasVersionedEntry(out)
	require.NoError(t, err)
	assert.False(t, has)
	_, err = svc.HasVersionedEntry(filepath.Join(t.TempDir(), "missing.md"))
	require.Error(t, err)

	op, err := svc.DetermineOperation(out, false)
	require.NoError(t, err)
	require.NoError(t, svc.ExecuteOperation(op, nil, nil))

	written, err := os.ReadFile(out)
	require.NoError(t, err)
	got := string(written)
	assert.Contains(t, got, "- Gerald's notes")
	assert.Less(t, strings.Index(got, "## [Unreleased]"), strings.Index(got, "## [1.1.0]"))
	assert.Less(t, strings.Index(got, "## [1.1.0]"), strings.Index(got, "## [1.0.0]"))
}

func TestGeneratePreview_UpToDateReturnsSentinelWithoutDuplicatePrefix(t *testing.T) {
	gittest.InitRepository(t)
	svc := NewChangelogService(git.NewService(git.Config{Path: "."}), nil)
	for i, tag := range []string{"v1.0.0", "v1.1.0"} {
		name := fmt.Sprintf("f%d.txt", i)
		gittest.WriteFile(t, name, "a", 0644)
		gittest.StageFile(t, name)
		gittest.Commit(t, fmt.Sprintf("feat: Rupert feature %d", i))
		gittest.Tag(t, tag)
	}
	out := filepath.Join(t.TempDir(), "CHANGELOG.md")
	op, err := svc.DetermineOperation(out, false)
	require.NoError(t, err)
	require.NoError(t, svc.ExecuteOperation(op, nil, nil))

	op, err = svc.DetermineOperation(out, false)
	require.NoError(t, err)
	_, err = svc.GeneratePreview(op, nil, nil)
	require.ErrorIs(t, err, ErrAlreadyExists)
	assert.NotContains(t, err.Error(), "failed to generate preview")
}

// updateTaggedRepo makes a repo with one feature commit per tag (in order),
// writes content to a changelog file and runs an update over it.
func updateTaggedRepo(t *testing.T, tags []string, content string) (string, error) {
	t.Helper()
	gittest.InitRepository(t)
	svc := NewChangelogService(git.NewService(git.Config{Path: "."}), nil)
	for i, tag := range tags {
		name := fmt.Sprintf("f%d.txt", i)
		gittest.WriteFile(t, name, "a", 0644)
		gittest.StageFile(t, name)
		gittest.Commit(t, "feat: Rupert "+tag)
		gittest.Tag(t, tag)
	}
	out := filepath.Join(t.TempDir(), "CHANGELOG.md")
	require.NoError(t, os.WriteFile(out, []byte(content), 0o644))
	op, err := svc.DetermineOperation(out, false)
	require.NoError(t, err)
	if err := svc.ExecuteOperation(op, nil, nil); err != nil {
		return content, err
	}
	written, err := os.ReadFile(out)
	require.NoError(t, err)
	return string(written), nil
}

// order asserts the headings appear in the given order.
func assertOrder(t *testing.T, got string, markers ...string) {
	t.Helper()
	prev := -1
	for _, m := range markers {
		i := strings.Index(got, m)
		require.GreaterOrEqual(t, i, 0, "%q missing from:\n%s", m, got)
		assert.Greater(t, i, prev, "%q out of order in:\n%s", m, got)
		prev = i
	}
}

func TestUpdate_OneTagWithHandWrittenEntry(t *testing.T) {
	got, err := updateTaggedRepo(t, []string{"v1.0.0", "v1.1.0"}, "# Changelog\n\n## [1.0.0] - January 1, 2025\n\n- Gerald's hand-written notes\n")
	require.NoError(t, err)
	assert.Contains(t, got, "- Gerald's hand-written notes")
	assertOrder(t, got, "## [1.1.0]", "## [1.0.0]")

	// A repo with a single tag and a hand-written changelog for another version still gets the entry.
	got, err = updateTaggedRepo(t, []string{"v2.0.0"}, "# Changelog\n\n## [1.0.0] - January 1, 2025\n\n- Gerald's hand-written notes\n")
	require.NoError(t, err)
	assert.Contains(t, got, "- Gerald's hand-written notes")
	assertOrder(t, got, "## [2.0.0]", "## [1.0.0]")
}

func TestUpdate_HotfixBelowNewestEntryIsAdded(t *testing.T) {
	existing := "# Changelog\n\n## [2.0.0] - January 2, 2025\n\n- Arthur major\n\n## [1.0.0] - January 1, 2025\n\n- Gerald first\n"
	got, err := updateTaggedRepo(t, []string{"v1.0.0", "v1.0.1", "v2.0.0"}, existing)
	require.NoError(t, err)
	assertOrder(t, got, "## [2.0.0]", "## [1.0.1]", "## [1.0.0]")
	assert.Contains(t, got, "- Arthur major")
	assert.Contains(t, got, "- Gerald first")
}

func TestUpdate_TagOlderThanNewestStaysSorted(t *testing.T) {
	existing := "# Changelog\n\n## [Unreleased]\n\n- Gerald next\n\n## [3.0.0] - January 3, 2025\n\n- Arthur three\n"
	got, err := updateTaggedRepo(t, []string{"v1.0.0", "v2.0.0", "v3.0.0"}, existing)
	require.NoError(t, err)
	assertOrder(t, got, "## [Unreleased]", "## [3.0.0]", "## [2.0.0]", "## [1.0.0]")
	assert.Contains(t, got, "- Arthur three")
}

func TestUpdate_SeveralMissingTagsInMixedOrder(t *testing.T) {
	existing := "# Changelog\n\n## [3.0.0] - January 3, 2025\n\n- Arthur three\n\n## [1.0.0] - January 1, 2025\n\n- Gerald one\n\n[3.0.0]: https://example.com/3\n[1.0.0]: https://example.com/1\n"
	got, err := updateTaggedRepo(t, []string{"v1.0.0", "v1.5.0", "v2.0.0", "v3.0.0", "v4.0.0"}, existing)
	require.NoError(t, err)
	assertOrder(t, got, "## [4.0.0]", "## [3.0.0]", "## [2.0.0]", "## [1.5.0]", "## [1.0.0]", "[3.0.0]: https://example.com/3")
	assert.Contains(t, got, "- Gerald one")
}

func TestUpdate_UpToDateReportsAlreadyExists(t *testing.T) {
	existing := "# Changelog\n\n## [1.1.0] - January 2, 2025\n\n- Arthur\n\n## [1.0.0] - January 1, 2025\n\n- Gerald\n"
	got, err := updateTaggedRepo(t, []string{"v1.0.0", "v1.1.0"}, existing)
	require.ErrorIs(t, err, ErrAlreadyExists)
	assert.Equal(t, existing, got)
}

func TestUpdate_PreviewIsReusedByExecute(t *testing.T) {
	gittest.InitRepository(t)
	svc := NewChangelogService(git.NewService(git.Config{Path: "."}), nil)
	for i, tag := range []string{"v1.0.0", "v1.1.0"} {
		name := fmt.Sprintf("f%d.txt", i)
		gittest.WriteFile(t, name, "a", 0644)
		gittest.StageFile(t, name)
		gittest.Commit(t, "feat: Rupert "+tag)
		gittest.Tag(t, tag)
	}
	out := filepath.Join(t.TempDir(), "CHANGELOG.md")
	require.NoError(t, os.WriteFile(out, []byte("# Changelog\n\n## [1.0.0] - January 1, 2025\n"), 0o644))
	op, err := svc.DetermineOperation(out, false)
	require.NoError(t, err)
	preview, err := svc.GeneratePreview(op, nil, nil)
	require.NoError(t, err)
	require.NoError(t, svc.ExecuteOperation(op, nil, nil))
	written, err := os.ReadFile(out)
	require.NoError(t, err)
	assert.Equal(t, preview, string(written))
}
