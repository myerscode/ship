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

func isolateHome(t *testing.T) (home, project string) {
	t.Helper()
	home, project = t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Chdir(project)
	return home, project
}

func TestInitConfig_ExplicitMissingConfigIsAnError(t *testing.T) {
	isolateHome(t)
	t.Cleanup(func() { cfgFile = "" })
	cfgFile = filepath.Join(t.TempDir(), "nope.yaml")

	initConfig()

	assert.Error(t, configErr)
}

func TestInitConfig_MalformedDiscoveredConfigIsAnError(t *testing.T) {
	_, project := isolateHome(t)
	require.NoError(t, os.WriteFile(filepath.Join(project, ".ship.yaml"), []byte("push: [unclosed\n"), 0o600))

	initConfig()

	require.Error(t, configErr)
	assert.Contains(t, configErr.Error(), ".ship.yaml")
}

func TestInitConfig_NoConfigFileIsNotAnError(t *testing.T) {
	isolateHome(t)

	initConfig()

	assert.NoError(t, configErr)
}

func TestInitConfig_UnknownKeysAreReported(t *testing.T) {
	_, project := isolateHome(t)
	require.NoError(t, os.WriteFile(filepath.Join(project, ".ship.yaml"), []byte("psuh: true\noutput: CHANGELOG.md\n"), 0o600))

	initConfig()

	require.NoError(t, configErr)
	assert.Equal(t, []string{"psuh"}, unknownConfigKeys)
}

func TestRootCommand_ReportsBrokenExplicitConfig(t *testing.T) {
	isolateHome(t)
	t.Cleanup(func() { cfgFile = "" })

	_, err := runRoot(t, "--config", filepath.Join(t.TempDir(), "nope.yaml"), "env")

	assert.Error(t, err)
}

func TestInitConfig_NoHomeDirectoryStillReadsProjectConfig(t *testing.T) {
	_, project := isolateHome(t)
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	t.Setenv("HOMEDRIVE", "")
	t.Setenv("HOMEPATH", "")
	require.NoError(t, os.WriteFile(filepath.Join(project, ".ship.yaml"), []byte("repository-url: https://project.example/Rupert\n"), 0o600))

	initConfig()

	assert.NoError(t, configErr)
	assert.Equal(t, "https://project.example/Rupert", viper.GetString("repository-url"))
}

func TestInvalidBooleanEnvIsRejected(t *testing.T) {
	isolateHome(t)
	t.Setenv("SHIP_PUSH", "garbage")
	initConfig()

	_, err := runRoot(t, "env")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "push")
}

func TestValidBooleanEnvIsAccepted(t *testing.T) {
	isolateHome(t)
	t.Setenv("SHIP_PUSH", "true")
	initConfig()

	_, err := runRoot(t, "env")

	assert.NoError(t, err)
}
