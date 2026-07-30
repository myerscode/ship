package changelog

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"ship/internal/git"
	"ship/internal/support/fsutil"
	"ship/internal/version"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteChangelog(t *testing.T) {
	// Create a temporary file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test_changelog.md")

	// Create test entries
	entries := []ChangelogEntry{
		{
			Version: version.New(1, 0, 0),
			Date:    "2023-12-01",
			Sections: map[string][]git.ConventionalCommit{
				"New Features": {{Type: "feat", Description: "initial release", Hash: "abc12345"}},
			},
		},
	}

	// Write changelog
	err := WriteChangelog(testFile, entries)
	require.NoError(t, err)

	// Verify file was created
	assert.True(t, fsutil.Exists(testFile))

	// Verify secure file permissions on Unix only — Windows doesn't support Unix file modes
	if runtime.GOOS != "windows" {
		info, err := os.Stat(testFile)
		require.NoError(t, err)
		assert.Equal(t, fsutil.DefaultFilePermissions, info.Mode().Perm())
	}

	// Verify content
	content, err := os.ReadFile(testFile)
	require.NoError(t, err)

	contentStr := string(content)
	assert.Contains(t, contentStr, "# Changelog")
	assert.Contains(t, contentStr, "## [1.0.0] - 2023-12-01")
	assert.Contains(t, contentStr, "### New Features")
	assert.Contains(t, contentStr, "- initial release ([abc12345](#/abc12345))")
}
