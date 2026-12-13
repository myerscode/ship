package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitConfig_HyphenatedKeysReadFromEnv(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Chdir(t.TempDir())
	t.Setenv("SHIP_DRY_RUN", "true")
	t.Setenv("SHIP_GIT_COMMIT_USER_NAME", "Arthur")

	initConfig()

	assert.True(t, viper.GetBool("dry-run"))
	assert.Equal(t, "Arthur", viper.GetString("git-commit-user-name"))
}

func TestInitConfig_ProjectOverridesHome(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Chdir(project)
	require.NoError(t, os.WriteFile(filepath.Join(home, ".ship.yaml"), []byte("repository-url: https://home.example/Rupert\nchangelog-header: from home\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(project, ".ship.yaml"), []byte("repository-url: https://project.example/Gerald\n"), 0o600))

	initConfig()

	assert.Equal(t, "https://project.example/Gerald", viper.GetString("repository-url"))
	assert.Equal(t, "from home", viper.GetString("changelog-header"))
	assert.Len(t, loadedConfigFiles, 2)
}

func TestInitConfig_HomeOnly(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile(filepath.Join(home, ".ship.yaml"), []byte("repository-url: https://home.example/Arthur\n"), 0o600))

	initConfig()

	assert.Equal(t, "https://home.example/Arthur", viper.GetString("repository-url"))
	assert.Len(t, loadedConfigFiles, 1)
}

func TestGetCustomGitMessage(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Chdir(t.TempDir())

	initConfig()
	assert.Equal(t, "", getCustomGitMessage(), "default is not an explicit value")

	t.Setenv("SHIP_GIT_COMMIT_MESSAGE", "docs: update CHANGELOG.md")
	assert.Equal(t, "docs: update CHANGELOG.md", getCustomGitMessage(), "explicit value equal to the default is honoured")
}
