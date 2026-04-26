package validate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/purpleclay/gitz/gittest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGitDirectory_ValidRepo(t *testing.T) {
	gittest.InitRepository(t)

	result, err := GitDirectory(".")
	require.NoError(t, err)
	assert.NotEmpty(t, result)
}

func TestGitDirectory_NonExistentPath(t *testing.T) {
	_, err := GitDirectory("/nonexistent/path/to/repo")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "directory does not exist")
}

func TestGitDirectory_FileNotDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "notadir.txt")
	err := os.WriteFile(filePath, []byte("hello"), 0644)
	require.NoError(t, err)

	_, err = GitDirectory(filePath)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not a directory")
}

func TestGitDirectory_NotAGitRepo(t *testing.T) {
	tmpDir := t.TempDir()

	_, err := GitDirectory(tmpDir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not a git repository")
}

func TestGitDirectory_CleansPath(t *testing.T) {
	gittest.InitRepository(t)

	// Use a path with redundant components
	result, err := GitDirectory("./.")
	require.NoError(t, err)
	assert.NotContains(t, result, "/./")
}
