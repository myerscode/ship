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

func TestDiffRange(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		from    string
		to      string
		wantErr bool
	}{
		{"valid range", "1.0.0..2.0.0", "1.0.0", "2.0.0", false},
		{"valid with zeros", "0.1.0..1.0.0", "0.1.0", "1.0.0", false},
		{"no separator", "norange", "", "", true},
		{"empty from", "..2.0.0", "", "", true},
		{"empty to", "1.0.0..", "", "", true},
		{"empty string", "", "", "", true},
		{"triple dots is invalid", "1.0.0...2.0.0", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, to, err := DiffRange(tt.input)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.from, from)
				assert.Equal(t, tt.to, to)
			}
		})
	}
}
