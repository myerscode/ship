package fsutil

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteFile_CreatesFileWithSecurePermissions(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.txt")

	err := WriteFile(path, []byte("hello"))
	require.NoError(t, err)

	info, err := os.Stat(path)
	require.NoError(t, err)

	// Verify content
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "hello", string(content))

	// Verify permissions on Unix only — Windows doesn't support Unix file modes
	if runtime.GOOS != "windows" {
		assert.Equal(t, DefaultFilePermissions, info.Mode().Perm())
	}
}

func TestWriteFile_OverwritesExistingFile(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.txt")

	err := WriteFile(path, []byte("first"))
	require.NoError(t, err)

	err = WriteFile(path, []byte("second"))
	require.NoError(t, err)

	content, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "second", string(content))
}

func TestWriteFile_FailsOnInvalidPath(t *testing.T) {
	err := WriteFile("/nonexistent/dir/file.txt", []byte("data"))
	assert.Error(t, err)
}

func TestExists(t *testing.T) {
	t.Run("returns false for non-existent path", func(t *testing.T) {
		assert.False(t, Exists("/non/existent/path/file.txt"))
	})

	t.Run("returns true for existing file", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, "exists.txt")
		require.NoError(t, os.WriteFile(path, []byte("hi"), 0644))

		assert.True(t, Exists(path))
	})

	t.Run("returns true for existing directory", func(t *testing.T) {
		tmpDir := t.TempDir()
		assert.True(t, Exists(tmpDir))
	})
}

func TestWriteFile_KeepsExistingModeAndLeavesNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Gerald.md")
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o664))
	require.NoError(t, os.Chmod(path, 0o664))

	require.NoError(t, WriteFile(path, []byte("y")))

	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o664), info.Mode().Perm())
	}
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, e := range entries {
		assert.Equal(t, "Gerald.md", e.Name(), "no temp file is left behind")
	}
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "y", string(content))
}
