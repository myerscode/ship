package changelog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveRef_ShowOutputKeepsReferenceLinks(t *testing.T) {
	cl, err := ParseQuiet(loadFixture(t, "reference-style.md"))
	require.NoError(t, err)
	for i := range cl.Entries {
		cl.Entries[i].ResolveRef(cl.Footer)
	}
	byName := map[string]ChangelogEntry{}
	for _, e := range cl.Entries {
		byName[e.DisplayVersion()] = e
	}

	collapsed, labelled, shortcut := byName["2.0.0"], byName["1.0.0"], byName["Unreleased"]
	assert.Equal(t, "[2.0.0]: https://example.test/compare/v1.0.0...v2.0.0", collapsed.RefDef)
	assert.Equal(t, "[v1]: https://example.test/releases/tag/v1.0.0", labelled.RefDef)
	assert.Equal(t, "[Unreleased]: https://example.test/compare/v2.0.0...HEAD", shortcut.RefDef)

	md, err := FormatQueryOutput(nil, []ChangelogEntry{collapsed, labelled}, "markdown", nil)
	require.NoError(t, err)
	assert.Contains(t, md, "## [2.0.0][] - 2024-03-01")
	assert.Contains(t, md, "\n[2.0.0]: https://example.test/compare/v1.0.0...v2.0.0\n")
	assert.Contains(t, md, "\n[v1]: https://example.test/releases/tag/v1.0.0\n")
	assert.NotContains(t, md, "[Unreleased]:")

	js, err := FormatQueryOutput(&collapsed, nil, "json", nil)
	require.NoError(t, err)
	assert.Contains(t, js, `"link": "https://example.test/compare/v1.0.0...v2.0.0"`)
}
