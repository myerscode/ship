package release

import (
	"os"
	"testing"

	"github.com/purpleclay/gitz/gittest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An ignored output file cannot be committed, so the release must refuse before touching it.
func TestExecuteRelease_IgnoredOutputIsRefusedAndKept(t *testing.T) {
	for _, dryRun := range []bool{false, true} {
		gittest.InitRepository(t)
		gittest.WriteFile(t, ".gitignore", "CHANGELOG.md\n", 0644)
		gittest.StageFile(t, ".gitignore")
		gittest.Commit(t, "feat: Arthur initial")
		gittest.Tag(t, "v1.0.0")
		gittest.WriteFile(t, "CHANGELOG.md", "# Rupert's notes\n", 0644)

		opts := defaultOpts(".")
		opts.DryRun = dryRun
		_, err := executeWithDefaults(opts)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "ignored by git")
		content, readErr := os.ReadFile("CHANGELOG.md")
		require.NoError(t, readErr)
		assert.Equal(t, "# Rupert's notes\n", string(content))
		assert.NotContains(t, gittest.Tags(t), "v1.0.1")
	}
}
