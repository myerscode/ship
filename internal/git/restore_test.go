package git

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileSnapshotRestore_TrackedFile(t *testing.T) {
	dir := newRepo(t)
	tracked := filepath.Join(dir, "Rupert.md")
	require.NoError(t, os.WriteFile(tracked, []byte("old\n"), 0o600))
	run(t, dir, "add", "Rupert.md")
	run(t, dir, "commit", "-q", "-m", "docs: Rupert")
	svc := NewService(Config{Path: dir})
	snap, err := svc.SnapshotFile("Rupert.md")
	require.NoError(t, err)

	require.NoError(t, os.WriteFile(tracked, []byte("new\n"), 0o600))
	run(t, dir, "add", "Rupert.md")
	require.NoError(t, snap.Restore())

	got, err := os.ReadFile(tracked)
	require.NoError(t, err)
	assert.Equal(t, "old\n", string(got))
	assert.Empty(t, run(t, dir, "status", "--porcelain"))
}

func TestFileSnapshotRestore_NewFileIsRemoved(t *testing.T) {
	dir := newRepo(t)
	svc := NewService(Config{Path: dir})
	snap, err := svc.SnapshotFile("Gerald.md")
	require.NoError(t, err)

	fresh := filepath.Join(dir, "Gerald.md")
	require.NoError(t, os.WriteFile(fresh, []byte("x\n"), 0o600))
	run(t, dir, "add", "Gerald.md")
	require.NoError(t, snap.Restore())

	assert.NoFileExists(t, fresh)
	assert.Empty(t, run(t, dir, "status", "--porcelain"))
}

func TestFileSnapshotRestore_IgnoredFileSurvives(t *testing.T) {
	dir := newRepo(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("CHANGELOG.md\n"), 0o600))
	run(t, dir, "add", ".gitignore")
	run(t, dir, "commit", "-q", "-m", "chore: ignore changelog")
	mine := filepath.Join(dir, "CHANGELOG.md")
	require.NoError(t, os.WriteFile(mine, []byte("# Arthur's notes\n"), 0o640))
	svc := NewService(Config{Path: dir})
	snap, err := svc.SnapshotFile("CHANGELOG.md")
	require.NoError(t, err)

	require.NoError(t, os.WriteFile(mine, []byte("# generated\n"), 0o600))
	require.NoError(t, snap.Restore())

	got, err := os.ReadFile(mine)
	require.NoError(t, err)
	assert.Equal(t, "# Arthur's notes\n", string(got))
	if runtime.GOOS != "windows" {
		info, err := os.Stat(mine)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o640), info.Mode().Perm())
	}
}

func TestIsIgnored(t *testing.T) {
	dir := newRepo(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("Gerald.md\n"), 0o600))
	svc := NewService(Config{Path: dir})

	ignored, err := svc.IsIgnored("Gerald.md")
	require.NoError(t, err)
	assert.True(t, ignored)

	ignored, err = svc.IsIgnored("Rupert.md")
	require.NoError(t, err)
	assert.False(t, ignored)

	_, err = NewService(Config{Path: t.TempDir()}).IsIgnored("Rupert.md")
	assert.Error(t, err, "a non-repository is an error, not 'not ignored'")
}
