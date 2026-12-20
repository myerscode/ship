package cmd

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func runRoot(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var buf bytes.Buffer
	resetFlags(rootCmd) // flags of an earlier runRoot in the same test must not carry over
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs(args)
	t.Cleanup(func() {
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
		rootCmd.SetArgs(nil)
		for _, c := range append(rootCmd.Commands(), rootCmd) {
			c.SilenceUsage = false
			reset := func(f *pflag.Flag) { _ = f.Value.Set(f.DefValue); f.Changed = false }
			c.Flags().VisitAll(reset)
			c.PersistentFlags().VisitAll(reset)
		}
	})
	err := rootCmd.Execute()
	return buf.String(), err
}

func TestRuntimeErrorDoesNotPrintUsage(t *testing.T) {
	resetState(t)
	out, err := runRoot(t, "bump", "--directory", t.TempDir())

	assert.Error(t, err)
	assert.NotContains(t, out, "Usage:")
}

func TestUsageErrorPrintsUsage(t *testing.T) {
	resetState(t)
	out, err := runRoot(t, "bump", "--no-such-flag")

	assert.Error(t, err)
	assert.Contains(t, out, "Usage:")
}

func TestVersionFlag(t *testing.T) {
	resetState(t)
	out, err := runRoot(t, "--version")

	assert.NoError(t, err)
	assert.Contains(t, out, version)
}

func TestInitWritesToDirectory(t *testing.T) {
	resetState(t)
	t.Chdir(t.TempDir())
	target := t.TempDir()

	_, err := runRoot(t, "init", "--minimal", "--directory", target)

	assert.NoError(t, err)
	assert.FileExists(t, filepath.Join(target, ".ship.yaml"))
	assert.NoFileExists(t, ".ship.yaml")
}

func TestInitDryRunWritesNothing(t *testing.T) {
	resetState(t)
	t.Chdir(t.TempDir())
	target := t.TempDir()

	_, err := runRoot(t, "init", "--minimal", "--dry-run", "--directory", target)

	assert.NoError(t, err)
	assert.NoFileExists(t, filepath.Join(target, ".ship.yaml"))
}

func TestInitRejectsMissingDirectory(t *testing.T) {
	resetState(t)
	t.Chdir(t.TempDir())
	missing := filepath.Join(t.TempDir(), "Arthur")

	_, err := runRoot(t, "init", "--minimal", "--directory", missing)

	assert.Error(t, err)
	assert.NoDirExists(t, missing)
}

func TestInitWizardWithoutTTYGivesWizardSpecificError(t *testing.T) {
	resetState(t)
	t.Chdir(t.TempDir())

	_, err := runRoot(t, "init", "--directory", t.TempDir())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "--minimal")
	assert.NotContains(t, err.Error(), "--auto-approve")
}

func TestBuildVersionKeepsLdflagsValue(t *testing.T) {
	resetState(t)
	assert.Equal(t, "1.2.3", buildVersion("1.2.3"))
}

func TestBuildVersionHasNoLeadingV(t *testing.T) {
	assert.Equal(t, "1.2.3", buildVersion("v1.2.3"), "a tag-derived ldflags value")
	assert.Equal(t, "dev", buildVersion("dev"))
}

func TestInitWritesNoActiveGitIdentity(t *testing.T) {
	resetState(t)
	isolateHome(t)
	repo := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.name", "Rupert"}, {"config", "user.email", "rupert@example.com"}} {
		out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput()
		require.NoError(t, err, string(out))
	}

	for _, mode := range []string{"--minimal", "--full"} {
		_, err := runRoot(t, "init", mode, "--auto-approve", "--directory", repo)
		require.NoError(t, err, mode)

		written, err := os.ReadFile(filepath.Join(repo, ".ship.yaml"))
		require.NoError(t, err)
		var parsed map[string]any
		require.NoError(t, yaml.Unmarshal(written, &parsed))
		assert.NotContains(t, parsed, "git-commit-user-name", mode)
		assert.NotContains(t, parsed, "git-commit-user-email", mode)
	}
}

func TestInitRefusesASymlinkedConfig(t *testing.T) {
	resetState(t)
	isolateHome(t)
	repo := t.TempDir()
	outside := filepath.Join(t.TempDir(), "Arthur.txt")
	require.NoError(t, os.WriteFile(outside, []byte("precious\n"), 0o600))
	if err := os.Symlink(outside, filepath.Join(repo, ".ship.yaml")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	for _, args := range [][]string{
		{"init", "--minimal", "--auto-approve", "--directory", repo},
		{"init", "--minimal", "--dry-run", "--directory", repo},
	} {
		_, err := runRoot(t, args...)

		require.Error(t, err, args)
		assert.Contains(t, err.Error(), "symlink", args)
	}
	got, err := os.ReadFile(outside)
	require.NoError(t, err)
	assert.Equal(t, "precious\n", string(got))
}

func TestInitOverwritesARegularConfigAtomically(t *testing.T) {
	resetState(t)
	isolateHome(t)
	repo := t.TempDir()
	target := filepath.Join(repo, ".ship.yaml")
	require.NoError(t, os.WriteFile(target, []byte("push: true\n"), 0o600))

	_, err := runRoot(t, "init", "--minimal", "--auto-approve", "--directory", repo)

	require.NoError(t, err)
	got, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Contains(t, string(got), "# Ship Configuration")
	entries, err := os.ReadDir(repo)
	require.NoError(t, err)
	for _, e := range entries {
		assert.NotContains(t, e.Name(), ".tmp-", "no temp file is left behind")
	}
}
