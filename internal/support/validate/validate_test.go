package validate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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

func TestGitDirectory_ReturnsAnAbsolutePath(t *testing.T) {
	gittest.InitRepository(t)

	result, err := GitDirectory(".")

	require.NoError(t, err)
	assert.True(t, filepath.IsAbs(result))
}

func TestGitDirectory_CleansPath(t *testing.T) {
	repo := t.TempDir()
	out, err := exec.Command("git", "init", "-q", repo).CombinedOutput()
	require.NoError(t, err, string(out))
	require.NoError(t, os.Mkdir(filepath.Join(repo, "sub"), 0o750))

	// A path with redundant components resolves to the plain absolute directory.
	result, err := GitDirectory(filepath.Join(repo, "sub", "..", ".", "sub", ".."))

	require.NoError(t, err)
	assert.Equal(t, filepath.Clean(repo), result)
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
		{"second separator is invalid", "1.0.0..2.0.0..3.0.0", "", "", true},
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

func TestOutputPath(t *testing.T) {
	dir := t.TempDir()

	t.Run("relative joins to directory", func(t *testing.T) {
		abs, rel, err := OutputPath(dir, "docs/CHANGELOG.md")
		require.NoError(t, err)
		assert.Equal(t, filepath.Join("docs", "CHANGELOG.md"), rel)
		assert.Equal(t, filepath.Join(dir, "docs", "CHANGELOG.md"), abs)
	})

	t.Run("absolute inside the repo is accepted", func(t *testing.T) {
		abs, rel, err := OutputPath(dir, filepath.Join(dir, "x.md"))
		require.NoError(t, err)
		assert.Equal(t, "x.md", rel)
		assert.Equal(t, filepath.Join(dir, "x.md"), abs)
	})

	t.Run("escaping paths are rejected", func(t *testing.T) {
		outside := filepath.Join(t.TempDir(), "x.md")
		for _, out := range []string{"../x.md", "a/../../x.md", outside, ".", ""} {
			_, _, err := OutputPath(dir, out)
			assert.Error(t, err, out)
		}
	})

	t.Run("a symlink pointing out of the repository is rejected", func(t *testing.T) {
		outside := t.TempDir()
		if err := os.Symlink(outside, filepath.Join(dir, "linked")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		_, _, err := OutputPath(dir, filepath.Join("linked", "CHANGELOG.md"))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "inside the repository")
	})

	t.Run("a symlink inside the repository is accepted and resolves to the real path", func(t *testing.T) {
		real := filepath.Join(dir, "real")
		require.NoError(t, os.Mkdir(real, 0o750))
		if err := os.Symlink(real, filepath.Join(dir, "alias")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		_, rel, err := OutputPath(dir, filepath.Join("alias", "x.md"))
		require.NoError(t, err)
		assert.Equal(t, filepath.Join("real", "x.md"), rel)
	})

	t.Run("the error names the absolute directory, quoted", func(t *testing.T) {
		t.Chdir(dir)
		_, _, err := OutputPath(".", "../x.md")
		require.Error(t, err)
		cwd, werr := os.Getwd()
		require.NoError(t, werr)
		assert.Contains(t, err.Error(), strconv.Quote(cwd))
	})
}

func TestGitDirectory_IgnoresExportedGitDir(t *testing.T) {
	repo := t.TempDir()
	out, err := exec.Command("git", "init", "-q", repo).CombinedOutput()
	require.NoError(t, err, string(out))
	t.Setenv("GIT_DIR", filepath.Join(repo, ".git"))

	_, err = GitDirectory(t.TempDir()) // not a repository, whatever GIT_DIR says

	require.Error(t, err)
	assert.Contains(t, err.Error(), "not a git repository")
}
