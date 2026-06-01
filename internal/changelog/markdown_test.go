package changelog

import (
	"strings"
	"testing"

	"ship/internal/git"
	"ship/internal/version"

	"github.com/stretchr/testify/assert"
)

func TestFormatCommit(t *testing.T) {
	tests := []struct {
		name     string
		commit   git.ConventionalCommit
		expected string
	}{
		{
			name: "basic feature commit",
			commit: git.ConventionalCommit{
				Type:        "feat",
				Description: "add user authentication",
				Hash:        "abc12345",
			},
			expected: "- add user authentication ([abc12345](#/abc12345))\n",
		},
		{
			name: "commit with scope",
			commit: git.ConventionalCommit{
				Type:        "fix",
				Scope:       "auth",
				Description: "resolve login issue",
				Hash:        "def67890",
			},
			expected: "- **auth**: resolve login issue ([def67890](#/def67890))\n",
		},
		{
			name: "commit with body",
			commit: git.ConventionalCommit{
				Type:        "feat",
				Scope:       "api",
				Description: "add new endpoint",
				Body:        "This endpoint handles user registration\nwith email validation",
				Hash:        "ghi11111",
			},
			expected: "- **api**: add new endpoint ([ghi11111](#/ghi11111))\n  This endpoint handles user registration\n  with email validation\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatCommit(tt.commit)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFormatEntry(t *testing.T) {
	entry := ChangelogEntry{
		Version: version.New(1, 2, 0),
		Date:    "2023-12-01",
		Sections: map[string][]git.ConventionalCommit{
			"New Features": {
				{Type: "feat", Scope: "auth", Description: "add OAuth support", Hash: "abc12345"},
			},
			"Bug Fixes": {
				{Type: "fix", Description: "resolve memory leak", Hash: "def67890"},
			},
			"Breaking Changes": {
				{Type: "feat", Description: "remove deprecated API", Breaking: true, Hash: "ghi11111"},
			},
		},
	}

	result := formatEntry(entry)

	assert.Contains(t, result, "## [1.2.0] - 2023-12-01")
	assert.Contains(t, result, "### New Features")
	assert.Contains(t, result, "### Breaking Changes")
	assert.Contains(t, result, "### Bug Fixes")
	assert.Contains(t, result, "- **auth**: add OAuth support ([abc12345](#/abc12345))")
	assert.Contains(t, result, "- resolve memory leak ([def67890](#/def67890))")
	assert.Contains(t, result, "- remove deprecated API ([ghi11111](#/ghi11111))")
}

func TestFormatEntryWithCustomCategories(t *testing.T) {
	entry := ChangelogEntry{
		Version: version.New(2, 0, 0),
		Date:    "2024-01-15",
		Sections: map[string][]git.ConventionalCommit{
			"New Features": {
				{Type: "feat", Description: "add new feature", Hash: "aaa11111"},
			},
			"Dependencies": {
				{Type: "deps", Description: "update lodash", Hash: "bbb22222"},
			},
			"Infrastructure": {
				{Type: "infra", Description: "add terraform module", Hash: "ccc33333"},
			},
		},
	}

	result := formatEntry(entry)

	// Standard section present
	assert.Contains(t, result, "### New Features")
	assert.Contains(t, result, "- add new feature")

	// Custom categories present
	assert.Contains(t, result, "### Dependencies")
	assert.Contains(t, result, "- update lodash")
	assert.Contains(t, result, "### Infrastructure")
	assert.Contains(t, result, "- add terraform module")

	// Custom categories sorted alphabetically (Dependencies before Infrastructure)
	depIndex := strings.Index(result, "### Dependencies")
	infraIndex := strings.Index(result, "### Infrastructure")
	assert.True(t, depIndex < infraIndex, "Custom categories should be sorted alphabetically")
}

func TestFormatMarkdown(t *testing.T) {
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

	result := FormatMarkdown(entries)

	assert.Contains(t, result, "# Changelog")
	assert.Contains(t, result, "Keep a Changelog")
	assert.Contains(t, result, "Semantic Versioning")

	// Newer version comes first
	v110Index := strings.Index(result, "## [1.1.0]")
	v100Index := strings.Index(result, "## [1.0.0]")
	assert.True(t, v110Index < v100Index, "Newer version should come first")
}

func TestSectionOrdering(t *testing.T) {
	entry := ChangelogEntry{
		Version: version.New(1, 0, 0),
		Date:    "2024-01-01",
		Sections: map[string][]git.ConventionalCommit{
			"Bug Fixes":    {{Type: "fix", Description: "fix bug"}},
			"New Features": {{Type: "feat", Description: "add feature"}},
		},
	}

	result := formatEntry(entry)

	// Breaking Changes and New Features should come before Bug Fixes (based on default order)
	featIndex := strings.Index(result, "### New Features")
	fixIndex := strings.Index(result, "### Bug Fixes")
	assert.True(t, featIndex < fixIndex, "New Features should come before Bug Fixes in output")
}
