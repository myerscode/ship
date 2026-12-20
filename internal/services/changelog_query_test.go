package services

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/myerscode/ship/internal/changelog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testChangelog = `# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

### New Features

- upcoming feature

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

func setupTestChangelog(t *testing.T) (string, *ChangelogService) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "CHANGELOG.md")
	require.NoError(t, os.WriteFile(path, []byte(testChangelog), 0644))
	cs := &ChangelogService{}
	return path, cs
}

func TestFindVersion_Found(t *testing.T) {
	path, cs := setupTestChangelog(t)

	entry, err := cs.FindVersion(path, "2.0.0")
	require.NoError(t, err)
	assert.Equal(t, "2.0.0", entry.Version.String())
	assert.Equal(t, "February 1, 2025", entry.Date)
	assert.Contains(t, entry.Sections, "New Features")
}

func TestFindVersion_NotFound(t *testing.T) {
	path, cs := setupTestChangelog(t)

	_, err := cs.FindVersion(path, "9.9.9")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "9.9.9")
	assert.Contains(t, err.Error(), "not found")
}

func TestFindVersion_FileNotFound(t *testing.T) {
	cs := &ChangelogService{}
	_, err := cs.FindVersion("/nonexistent/CHANGELOG.md", "1.0.0")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read changelog")
}

func TestFindLatest_ReturnsNewestVersionedEntry(t *testing.T) {
	path, cs := setupTestChangelog(t)

	entry, err := cs.FindLatest(path)
	require.NoError(t, err)
	assert.Equal(t, "3.0.0", entry.Version.String())
	assert.Equal(t, "March 1, 2025", entry.Date)
}

func TestFindLatest_SkipsUnreleased(t *testing.T) {
	path, cs := setupTestChangelog(t)

	entry, err := cs.FindLatest(path)
	require.NoError(t, err)
	// Should skip Unreleased (nil version) and return 3.0.0
	assert.NotNil(t, entry.Version)
	assert.Equal(t, "3.0.0", entry.Version.String())
}

func TestFindLatest_NoVersionedEntries(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "CHANGELOG.md")
	content := `# Changelog

## [Unreleased]

### New Features

- something in progress

`
	require.NoError(t, os.WriteFile(path, []byte(content), 0644))

	cs := &ChangelogService{}
	_, err := cs.FindLatest(path)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no versioned entries found")
}

// headings lists the heading text of each entry, in order.
func headings(entries []changelog.ChangelogEntry) []string {
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.DisplayVersion())
	}
	return out
}

func TestFindRange_InclusiveBounds(t *testing.T) {
	path, cs := setupTestChangelog(t)

	entries, err := cs.FindRange(path, "1.0.0", "3.0.0")
	require.NoError(t, err)
	assert.Equal(t, []string{"3.0.0", "2.0.0", "1.0.0"}, headings(entries))
}

func TestFindRange_SubsetRange(t *testing.T) {
	path, cs := setupTestChangelog(t)

	entries, err := cs.FindRange(path, "2.0.0", "3.0.0")
	require.NoError(t, err)
	assert.Equal(t, []string{"3.0.0", "2.0.0"}, headings(entries))
}

func TestFindRange_SingleVersion(t *testing.T) {
	path, cs := setupTestChangelog(t)

	entries, err := cs.FindRange(path, "2.0.0", "2.0.0")
	require.NoError(t, err)
	assert.Equal(t, []string{"2.0.0"}, headings(entries))
}

func TestFindRange_KeepsLabelAndUnreleasedBounds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CHANGELOG.md")
	content := "# Changelog\n\n## [Unreleased]\n\n- Rupert\n\n## [1.1.0] - 2024-02-01\n\n- Gerald\n\n## [1.0.0] - 2024-01-01\n\n- Arthur\n\n## [v0.9-legacy]\n\n- Rupert\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	cs := &ChangelogService{}

	entries, err := cs.FindRange(path, "1.0.0", "Unreleased")
	require.NoError(t, err)
	assert.Equal(t, []string{"Unreleased", "1.1.0", "1.0.0"}, headings(entries))

	entries, err = cs.FindRange(path, "v0.9-legacy", "1.1.0")
	require.NoError(t, err)
	assert.Equal(t, []string{"1.1.0", "1.0.0", "v0.9-legacy"}, headings(entries))
}

func TestFindRange_NewestFirstWhenFileIsOldestFirst(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CHANGELOG.md")
	content := "# Changelog\n\n## [1.0.0] - 2024-01-01\n\n- Rupert\n\n## [1.5.0] - 2024-02-01\n\n- Gerald\n\n## [2.0.0] - 2024-03-01\n\n- Arthur\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))

	entries, err := (&ChangelogService{}).FindRange(path, "1.0.0", "2.0.0")
	require.NoError(t, err)
	assert.Equal(t, []string{"2.0.0", "1.5.0", "1.0.0"}, headings(entries))
}

func TestFindRange_NotFound(t *testing.T) {
	path, cs := setupTestChangelog(t)

	_, err := cs.FindRange(path, "0.1.0", "0.5.0")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestFindRange_RejectsReversedAndHalfMissingRanges(t *testing.T) {
	path, cs := setupTestChangelog(t)

	_, err := cs.FindRange(path, "3.0.0", "1.0.0")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reversed")

	_, err = cs.FindRange(path, "1.0.0", "9.0.0")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "9.0.0 not found")

	_, err = cs.FindRange(path, "0.1.0", "3.0.0")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "0.1.0 not found")
}

func TestFindLatest_ReturnsHighestVersionEvenWhenListedLater(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CHANGELOG.md")
	content := "# Changelog\n\n## [1.0.0] - 2024-01-01\n\n## [2.0.0] - 2024-02-01\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))

	entry, err := (&ChangelogService{}).FindLatest(path)
	require.NoError(t, err)
	assert.Equal(t, "2.0.0", entry.Version.String())
}

func TestFindRange_FileNotFound(t *testing.T) {
	cs := &ChangelogService{}
	_, err := cs.FindRange("/nonexistent/CHANGELOG.md", "1.0.0", "2.0.0")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read changelog")
}

func TestFindVersion_VPrefixNormalized(t *testing.T) {
	path, cs := setupTestChangelog(t)

	// "v2.0.0" should find "2.0.0"
	entry, err := cs.FindVersion(path, "v2.0.0")
	require.NoError(t, err)
	assert.Equal(t, "2.0.0", entry.Version.String())
}

func TestFindVersion_FindsLabelAndUnreleasedHeadings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CHANGELOG.md")
	content := "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- Rupert\n\n## [v0.9] - 2024-01-01\n\n### Added\n\n- Gerald\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	cs := &ChangelogService{}

	entry, err := cs.FindVersion(path, "v0.9")
	require.NoError(t, err)
	assert.Equal(t, "v0.9", entry.Label)

	entry, err = cs.FindVersion(path, "unreleased")
	require.NoError(t, err)
	assert.Equal(t, "Unreleased", entry.DisplayVersion())
}

func TestFindVersion_ResolvesReferenceStyleHeading(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "CHANGELOG.md")
	content := "# Changelog\n\n## [2.0.0][] - 2024-03-01\n\n### Added\n\n- Rupert thing\n\n[2.0.0]: https://example.test/2.0.0\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0644))

	entry, err := (&ChangelogService{}).FindVersion(path, "2.0.0")
	require.NoError(t, err)
	assert.Equal(t, "[2.0.0]: https://example.test/2.0.0", entry.RefDef)
}
