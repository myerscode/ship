package cmd

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/purpleclay/gitz/gittest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func taggedRepo(t *testing.T) {
	t.Helper()
	gittest.InitRepository(t)
	commitFile(t, "a.txt", "feat: Rupert initial")
	gittest.Tag(t, "v1.0.0")
	commitFile(t, "b.txt", "fix: Gerald repair")
	gittest.Tag(t, "v1.0.1")
}

func TestOutputPathEscapingRepoIsRejected(t *testing.T) {
	resetState(t)
	taggedRepo(t)

	for _, args := range [][]string{
		{"changelog", "--regenerate", "--dry-run", "-o", "../x.md"},
		{"changelog", "--validate", "-o", "../x.md"},
		{"changelog", "show", "--latest", "-o", "../x.md"},
		{"release", "--dry-run", "-o", "../x.md"},
	} {
		_, err := runRoot(t, args...)
		require.Error(t, err, args)
		assert.Contains(t, err.Error(), "inside the repository", args)
	}
}

func TestChangelogShowAcceptsOutputFlag(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	out := "HISTORY.md"

	_, err := runRoot(t, "changelog", "--regenerate", "--auto-approve", "-o", out)
	require.NoError(t, err)

	_, err = runRoot(t, "changelog", "show", "--latest", "-o", out)
	assert.NoError(t, err)
}

func TestChangelogAcceptsAbsoluteOutputInsideRepo(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	abs, err := filepath.Abs("ABS.md")
	require.NoError(t, err)

	_, err = runRoot(t, "changelog", "--regenerate", "--auto-approve", "-o", abs)

	assert.NoError(t, err)
	assert.FileExists(t, abs)
}

func TestBumpDryRunFailsOnUntrackedFiles(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	commitFile(t, "c.txt", "feat: Arthur more")
	gittest.WriteFile(t, "untracked.txt", "x", 0644)

	_, err := runRoot(t, "bump", "--dry-run")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "uncommitted changes")
}

// captureStdout runs fn and returns what it wrote to os.Stdout.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	require.NoError(t, err)
	orig := os.Stdout
	os.Stdout = w
	done := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	fn()
	os.Stdout = orig
	_ = w.Close()
	return <-done
}

func TestSilentKeepsBumpPreview(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	commitFile(t, "c.txt", "feat: Arthur more")

	out := captureStdout(t, func() {
		_, err := runRoot(t, "bump", "--dry-run", "--silent")
		require.NoError(t, err)
	})
	assert.Contains(t, out, "Version bump planned")
}

func TestSilentKeepsValidationOutput(t *testing.T) {
	resetState(t)
	taggedRepo(t)

	_, err := runRoot(t, "changelog", "--regenerate", "--auto-approve")
	require.NoError(t, err)
	out := captureStdout(t, func() {
		_, err := runRoot(t, "changelog", "--validate", "--silent")
		require.NoError(t, err)
	})
	assert.Contains(t, out, "version entries found")
}

func TestTypeWithoutForceBumpIsRejected(t *testing.T) {
	resetState(t)
	taggedRepo(t)

	for _, args := range [][]string{
		{"bump", "--dry-run", "--type", "major"},
		{"bump", "--dry-run", "--bump-version", "2.0.0"},
		{"release", "--dry-run", "--type", "major"},
	} {
		_, err := runRoot(t, args...)
		require.Error(t, err, args)
		assert.Contains(t, err.Error(), "--force-bump", args)
	}

	_, err := runRoot(t, "bump", "--dry-run", "--force-bump", "--type", "major")
	assert.NoError(t, err)
}

func TestHistoryWithoutTTYPrintsPlainTable(t *testing.T) {
	resetState(t)
	taggedRepo(t)

	out := captureStdout(t, func() {
		_, err := runRoot(t, "history")
		require.NoError(t, err)
	})

	assert.Contains(t, out, "v1.0.1")
	assert.Contains(t, out, "TAG")
}

func TestMutuallyExclusiveFlagsReportedBeforeTemplateLoad(t *testing.T) {
	resetState(t)
	taggedRepo(t)

	_, err := runRoot(t, "changelog", "--reformat", "--validate", "--template", "missing.tmpl")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "mutually exclusive")
}

func TestTemplateResolvedRelativeToDirectory(t *testing.T) {
	resetState(t)
	repo := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(repo, "Gerald.tmpl"), []byte("x"), 0o600))
	t.Chdir(t.TempDir())

	assert.Equal(t, filepath.Join(repo, "Gerald.tmpl"), resolveTemplatePath(repo, "Gerald.tmpl"))
	assert.Equal(t, "absent.tmpl", resolveTemplatePath(repo, "absent.tmpl"))

	require.NoError(t, os.WriteFile("Gerald.tmpl", []byte("y"), 0o600))
	assert.Equal(t, "Gerald.tmpl", resolveTemplatePath(repo, "Gerald.tmpl"), "cwd wins for backward compatibility")
}

func TestChangelogUpToDateIsNotAnError(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	_, err := runRoot(t, "changelog", "--regenerate", "--auto-approve")
	require.NoError(t, err)

	for _, args := range [][]string{
		{"changelog", "--auto-approve"},
		{"changelog", "--dry-run"},
	} {
		_, err = runRoot(t, args...)
		assert.NoError(t, err, args)
	}
}

func TestValidateIgnoresTagsOnUnmergedBranches(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	_, err := runRoot(t, "changelog", "--regenerate", "--auto-approve")
	require.NoError(t, err)
	base, err := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD").Output()
	require.NoError(t, err)
	require.NoError(t, exec.Command("git", "checkout", "-q", "-b", "arthur").Run())
	commitFile(t, "c.txt", "feat: Arthur side work")
	gittest.Tag(t, "v9.0.0")
	require.NoError(t, exec.Command("git", "checkout", "-q", strings.TrimSpace(string(base))).Run())

	captureStdout(t, func() {
		_, err = runRoot(t, "changelog", "--validate", "--silent")
	})
	require.NoError(t, err)
}

func TestReformatCommitCommitsTheFile(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	_, err := runRoot(t, "changelog", "--regenerate", "--auto-approve")
	require.NoError(t, err)
	content, err := os.ReadFile("CHANGELOG.md")
	require.NoError(t, err)
	starred := strings.ReplaceAll(string(content), "\n- ", "\n* ")
	require.NotEqual(t, string(content), starred)
	require.NoError(t, os.WriteFile("CHANGELOG.md", []byte(starred), 0o600))
	require.NoError(t, exec.Command("git", "add", "CHANGELOG.md").Run())
	gittest.Commit(t, "docs: star bullets")

	_, err = runRoot(t, "changelog", "--reformat", "--commit", "--auto-approve")

	require.NoError(t, err)
	status, err := exec.Command("git", "status", "--porcelain", "--untracked-files=no").Output()
	require.NoError(t, err)
	assert.Empty(t, strings.TrimSpace(string(status)))
	subject, err := exec.Command("git", "log", "-1", "--format=%s").Output()
	require.NoError(t, err)
	assert.Equal(t, "docs: update CHANGELOG.md", strings.TrimSpace(string(subject)))
	got, err := os.ReadFile("CHANGELOG.md")
	require.NoError(t, err)
	assert.Equal(t, string(content), string(got))
}

func TestShowOutputEndsWithANewline(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	_, err := runRoot(t, "changelog", "--regenerate", "--auto-approve")
	require.NoError(t, err)

	for _, format := range []string{"json", "markdown"} {
		out := captureStdout(t, func() {
			_, err = runRoot(t, "changelog", "show", "1.0.0", "--format", format)
			require.NoError(t, err)
		})
		assert.True(t, strings.HasSuffix(out, "\n"), format)
		assert.False(t, strings.HasSuffix(out, "\n\n\n"), format)
	}
}

func TestOutputPathErrorNamesTheDirectory(t *testing.T) {
	resetState(t)
	taggedRepo(t)

	_, err := runRoot(t, "changelog", "--output", "../x.md", "--dry-run")

	require.Error(t, err)
	cwd, werr := os.Getwd()
	require.NoError(t, werr)
	assert.Contains(t, err.Error(), strconv.Quote(cwd))
}

func TestTemplateFromConfigOrEnvMustBeInsideTheRepository(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	outside := filepath.Join(t.TempDir(), "Arthur.tmpl")
	require.NoError(t, os.WriteFile(outside, []byte("TOP-SECRET\n"), 0o600))

	t.Run("config file", func(t *testing.T) {
		writeShipYaml(t, ".", "changelog-template: "+strconv.Quote(filepath.ToSlash(outside))+"\n")
		_, err := runRoot(t, "changelog", "--regenerate", "--dry-run")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "inside the repository")
		require.NoError(t, os.Remove(".ship.yaml"))
	})
	t.Run("environment", func(t *testing.T) {
		t.Setenv("SHIP_CHANGELOG_TEMPLATE", outside)
		for _, args := range [][]string{
			{"changelog", "--regenerate", "--dry-run"},
			{"release", "--dry-run", "--force-bump"},
			{"changelog", "show", "--latest"},
		} {
			_, err := runRoot(t, args...)
			require.Error(t, err, args)
			assert.Contains(t, err.Error(), "inside the repository", args)
		}
	})
	t.Run("explicit --template is trusted", func(t *testing.T) {
		out := captureStdout(t, func() {
			_, err := runRoot(t, "changelog", "--regenerate", "--dry-run", "--template", outside)
			require.NoError(t, err)
		})
		assert.Contains(t, out, "TOP-SECRET")
	})
}

func TestTemplateInsideTheRepositoryFromConfigIsAccepted(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	require.NoError(t, os.WriteFile("Gerald.tmpl", []byte("FROM-REPO\n"), 0o600))
	writeShipYaml(t, ".", "changelog-template: Gerald.tmpl\n")

	out := captureStdout(t, func() {
		_, err := runRoot(t, "changelog", "--regenerate", "--dry-run")
		require.NoError(t, err)
	})

	assert.Contains(t, out, "FROM-REPO")
}

func TestReleaseAcceptsTemplateFlag(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	commitFile(t, "c.txt", "feat: Rupert more")
	tmpl := filepath.Join(t.TempDir(), "Rupert.tmpl")
	require.NoError(t, os.WriteFile(tmpl, []byte("{{ index .Nope 3 }}"), 0o600))

	_, err := runRoot(t, "release", "--dry-run", "--template", tmpl)

	require.Error(t, err)
	assert.NotContains(t, err.Error(), "unknown flag")
	assert.Contains(t, err.Error(), "Nope", "the template was used, so its render error surfaces")
}

func TestMeaninglessChangelogFlagCombinationsAreRejected(t *testing.T) {
	resetState(t)
	taggedRepo(t)

	for _, args := range [][]string{
		{"changelog", "--reformat", "--regenerate"},
		{"changelog", "--validate", "--regenerate"},
		{"changelog", "--validate", "--commit"},
		{"changelog", "--reformat", "--validate"},
	} {
		_, err := runRoot(t, args...)
		require.Error(t, err, args)
		assert.NotContains(t, err.Error(), "unknown flag", args)
	}
	assert.NoFileExists(t, "CHANGELOG.md")
}

func TestChangelogCommitRefusesAnIgnoredOutputBeforeWriting(t *testing.T) {
	for _, args := range [][]string{
		{"changelog", "--commit", "--auto-approve"},
		{"changelog", "--regenerate", "--commit", "--auto-approve"},
		{"changelog", "--reformat", "--commit", "--auto-approve"},
	} {
		resetState(t)
		taggedRepo(t)
		require.NoError(t, os.WriteFile(".gitignore", []byte("CHANGELOG.md\n"), 0o600))
		require.NoError(t, os.WriteFile("CHANGELOG.md", []byte("# Rupert's notes\n"), 0o600))

		_, err := runRoot(t, args...)

		require.Error(t, err, args)
		assert.Contains(t, err.Error(), "ignored by git", args)
		got, err := os.ReadFile("CHANGELOG.md")
		require.NoError(t, err)
		assert.Equal(t, "# Rupert's notes\n", string(got), args)
	}
}

func TestChangelogCommitRestoresTheFileWhenTheCommitFails(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell hooks are not portable to Windows")
	}
	for _, args := range [][]string{
		{"changelog", "--regenerate", "--commit", "--auto-approve"},
		{"changelog", "--reformat", "--commit", "--auto-approve"},
	} {
		resetState(t)
		taggedRepo(t)
		original := "# Changelog\n\n## [1.0.0] - January 2, 2025\n\n### Added\n\n* Gerald's entry\n"
		require.NoError(t, os.WriteFile("CHANGELOG.md", []byte(original), 0o600))
		require.NoError(t, exec.Command("git", "add", "CHANGELOG.md").Run())
		gittest.Commit(t, "docs: Arthur changelog")
		hook := filepath.Join(".git", "hooks", "pre-commit")
		require.NoError(t, os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0o755)) //nolint:gosec // hooks must be executable

		_, err := runRoot(t, args...)

		require.Error(t, err, args)
		assert.Contains(t, err.Error(), "restored", args)
		got, err := os.ReadFile("CHANGELOG.md")
		require.NoError(t, err)
		assert.Equal(t, original, string(got), args)
		status, err := exec.Command("git", "status", "--porcelain", "--untracked-files=no").Output()
		require.NoError(t, err)
		assert.Empty(t, strings.TrimSpace(string(status)), args)
	}
}
