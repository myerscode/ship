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

func TestDefaultFilePermissions(t *testing.T) {
	assert.Equal(t, os.FileMode(0640), DefaultFilePermissions)
}
