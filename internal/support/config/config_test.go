package config

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func repoWithIdentity(t *testing.T, name, email string) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"config", "user.name", name},
		{"config", "user.email", email},
	} {
		out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		require.NoError(t, err, string(out))
	}
	return dir
}

func TestGetDefaultCommitConfig_ReadsGitConfigOfDirectory(t *testing.T) {
	dir := repoWithIdentity(t, "Rupert", "rupert@example.com")
	t.Chdir(t.TempDir()) // the cwd is not the repository

	cfg := GetDefaultCommitConfig(dir)

	assert.Equal(t, "Rupert", cfg.UserName)
	assert.Equal(t, "rupert@example.com", cfg.UserEmail)
	assert.Equal(t, DefaultCommitMessage, cfg.Message)
}

func TestResolveCommitConfig_ConfiguredValuesWin(t *testing.T) {
	dir := repoWithIdentity(t, "Rupert", "rupert@example.com")
	viper.Set("git-commit-user-name", "Gerald")
	t.Cleanup(func() { viper.Set("git-commit-user-name", nil) })

	cfg := ResolveCommitConfig(dir)

	assert.Equal(t, "Gerald", cfg.UserName)
	assert.Equal(t, "rupert@example.com", cfg.UserEmail)
}

func TestGetDefaultCommitConfig_IgnoresExportedGitDir(t *testing.T) {
	dir := repoWithIdentity(t, "Gerald", "gerald@example.com")
	other := repoWithIdentity(t, "Arthur", "arthur@example.com")
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))

	cfg := GetDefaultCommitConfig(dir)

	assert.Equal(t, "Gerald", cfg.UserName)
	assert.Equal(t, "gerald@example.com", cfg.UserEmail)
}

func TestResolveCommitConfigWith_UsesTheGivenGitIdentityWithoutRunningGit(t *testing.T) {
	resetViper(t)
	viper.Set("git-commit-user-email", "gerald@example.com")

	cfg := ResolveCommitConfigWith("Rupert", "ignored@example.com")
	assert.Equal(t, "Rupert", cfg.UserName)
	assert.Equal(t, "gerald@example.com", cfg.UserEmail, "configured values win")
	assert.Equal(t, DefaultCommitMessage, cfg.Message)

	unset := ResolveCommitConfigWith("", "")
	assert.Equal(t, "Ship Bot", unset.UserName)
	assert.Equal(t, "gerald@example.com", unset.UserEmail)
}

func TestGitIdentity_ReturnsEmptyWhenUnset(t *testing.T) {
	dir := t.TempDir()
	out, err := exec.Command("git", "init", "-q", dir).CombinedOutput()
	require.NoError(t, err, string(out))
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "none"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	name, email := GitIdentity(dir)

	assert.Empty(t, name)
	assert.Empty(t, email)
}

func TestGetChangelogConfig_DoesNotNeedAGitRepository(t *testing.T) {
	resetViper(t)
	viper.Set("directory", filepath.Join(t.TempDir(), "absent"))

	cfg := GetChangelogConfig()

	assert.Contains(t, cfg.Directory, "absent")
}
