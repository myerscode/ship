package git

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRestoreFile(t *testing.T) {
	dir := newRepo(t)
	tracked := filepath.Join(dir, "Rupert.md")
	require.NoError(t, os.WriteFile(tracked, []byte("old\n"), 0o600))
	run(t, dir, "add", "Rupert.md")
	run(t, dir, "commit", "-q", "-m", "docs: Rupert")
	svc := NewService(Config{Path: dir})

	// A tracked file returns to its committed content and is unstaged.
	require.NoError(t, os.WriteFile(tracked, []byte("new\n"), 0o600))
	run(t, dir, "add", "Rupert.md")
	require.NoError(t, svc.RestoreFile("Rupert.md"))
	got, err := os.ReadFile(tracked)
	require.NoError(t, err)
	assert.Equal(t, "old\n", string(got))
	assert.Empty(t, run(t, dir, "status", "--porcelain"))

	// A file HEAD lacks is unstaged and deleted.
	fresh := filepath.Join(dir, "Gerald.md")
	require.NoError(t, os.WriteFile(fresh, []byte("x\n"), 0o600))
	run(t, dir, "add", "Gerald.md")
	require.NoError(t, svc.RestoreFile("Gerald.md"))
	assert.NoFileExists(t, fresh)
	assert.Empty(t, run(t, dir, "status", "--porcelain"))
}
