package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/myerscode/ship/internal/support/config"
	"github.com/purpleclay/gitz/gittest"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitConfig_HyphenatedKeysReadFromEnv(t *testing.T) {
	resetState(t)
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
	resetState(t)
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
	resetState(t)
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
	resetState(t)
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
	resetState(t)
	home, project = t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Chdir(project)
	return home, project
}

func TestInitConfig_ExplicitMissingConfigIsAnError(t *testing.T) {
	resetState(t)
	isolateHome(t)
	t.Cleanup(func() { cfgFile = "" })
	cfgFile = filepath.Join(t.TempDir(), "nope.yaml")

	initConfig()

	assert.Error(t, configErr)
}

func TestInitConfig_MalformedDiscoveredConfigIsAnError(t *testing.T) {
	resetState(t)
	_, project := isolateHome(t)
	require.NoError(t, os.WriteFile(filepath.Join(project, ".ship.yaml"), []byte("push: [unclosed\n"), 0o600))

	initConfig()

	require.Error(t, configErr)
	assert.Contains(t, configErr.Error(), ".ship.yaml")
}

func TestInitConfig_NoConfigFileIsNotAnError(t *testing.T) {
	resetState(t)
	isolateHome(t)

	initConfig()

	assert.NoError(t, configErr)
}

func TestInitConfig_UnknownKeysAreReported(t *testing.T) {
	resetState(t)
	_, project := isolateHome(t)
	require.NoError(t, os.WriteFile(filepath.Join(project, ".ship.yaml"), []byte("psuh: true\noutput: CHANGELOG.md\n"), 0o600))

	initConfig()

	require.NoError(t, configErr)
	assert.Equal(t, []string{"psuh"}, unknownConfigKeys)
}

func TestRootCommand_ReportsBrokenExplicitConfig(t *testing.T) {
	resetState(t)
	isolateHome(t)
	t.Cleanup(func() { cfgFile = "" })

	_, err := runRoot(t, "--config", filepath.Join(t.TempDir(), "nope.yaml"), "env")

	assert.Error(t, err)
}

func TestInitConfig_NoHomeDirectoryStillReadsProjectConfig(t *testing.T) {
	resetState(t)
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
	resetState(t)
	isolateHome(t)
	t.Setenv("SHIP_PUSH", "garbage")
	initConfig()

	_, err := runRoot(t, "bump", "--dry-run")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "push")
}

func TestEnvShowsInvalidValuesInsteadOfFailing(t *testing.T) {
	resetState(t)
	_, project := isolateHome(t)
	writeShipYaml(t, project, "output: 42\n")
	t.Setenv("SHIP_PUSH", "garbage")

	out := captureStdout(t, func() {
		_, err := runRoot(t, "env")
		require.NoError(t, err)
	})

	push := lineWith(out, "push ")
	assert.Contains(t, push, "garbage")
	assert.Contains(t, push, "invalid")
	assert.Contains(t, push, "env")
	assert.Contains(t, lineWith(out, "output "), "invalid")
}

func TestValidBooleanEnvIsAccepted(t *testing.T) {
	resetState(t)
	isolateHome(t)
	t.Setenv("SHIP_PUSH", "true")
	initConfig()

	_, err := runRoot(t, "env")

	assert.NoError(t, err)
}

func writeShipYaml(t *testing.T, dir, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".ship.yaml"), []byte(content), 0o600))
}

func TestInitConfig_DirectoryProjectBetweenHomeAndCwd(t *testing.T) {
	resetState(t)
	home, cwd := isolateHome(t)
	repo := t.TempDir()
	require.NoError(t, exec.Command("git", "init", "-q", repo).Run())
	writeShipYaml(t, home, "changelog-header: home\nrepository-url: https://home.example/Arthur\nchangelog-date-format: home\n")
	writeShipYaml(t, repo, "repository-url: https://repo.example/Rupert\nchangelog-date-format: repo\n")
	writeShipYaml(t, cwd, "changelog-date-format: cwd\n")
	t.Setenv("SHIP_DIRECTORY", repo)

	initConfig()

	require.NoError(t, configErr)
	assert.Equal(t, "home", viper.GetString("changelog-header"))
	assert.Equal(t, "https://repo.example/Rupert", viper.GetString("repository-url"))
	assert.Equal(t, "cwd", viper.GetString("changelog-date-format"))
	assert.Len(t, loadedConfigFiles, 3)
}

func TestInitConfig_DirectoryFlagFindsRepoTopLevelFromSubdirectory(t *testing.T) {
	resetState(t)
	isolateHome(t)
	repo := t.TempDir()
	require.NoError(t, exec.Command("git", "init", "-q", repo).Run())
	sub := filepath.Join(repo, "Gerald")
	require.NoError(t, os.Mkdir(sub, 0o750))
	writeShipYaml(t, repo, "repository-url: https://repo.example/Gerald\n")

	flag := rootCmd.PersistentFlags().Lookup("directory")
	require.NoError(t, rootCmd.PersistentFlags().Set("directory", sub))
	t.Cleanup(func() { _ = flag.Value.Set(flag.DefValue); flag.Changed = false })

	initConfig()

	assert.Equal(t, "https://repo.example/Gerald", viper.GetString("repository-url"))
}

func TestInitWritesWhereDirectoryDiscoveryLooks(t *testing.T) {
	resetState(t)
	isolateHome(t)
	repo := t.TempDir()
	require.NoError(t, exec.Command("git", "init", "-q", repo).Run())
	sub := filepath.Join(repo, "Arthur")
	require.NoError(t, os.Mkdir(sub, 0o750))

	_, err := runRoot(t, "init", "--minimal", "--directory", sub)

	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(repo, ".ship.yaml"))
	assert.NoFileExists(t, filepath.Join(sub, ".ship.yaml"))
}

func TestWrongTypedConfigValuesAreRejected(t *testing.T) {
	resetState(t)
	for name, content := range map[string]string{
		"output":          "output: 42\n",
		"changelog-types": "changelog-types: [deps]\n",
		"type values":     "changelog-types:\n  deps: 3\n",
		"exclude-types":   "exclude-types: {a: b}\n",
		"bump list item":  "bump-minor-types: [feat, 7]\n",
		"signing-key":     "signing-key: [Rupert]\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, project := isolateHome(t)
			writeShipYaml(t, project, content)
			initConfig()
			require.NoError(t, configErr)

			err := validateConfigTypes()

			require.Error(t, err)
			assert.Contains(t, err.Error(), ".ship.yaml")
		})
	}
}

func TestWellTypedConfigValuesAreAccepted(t *testing.T) {
	resetState(t)
	_, project := isolateHome(t)
	writeShipYaml(t, project, "output: Gerald.md\nchangelog-types:\n  deps: Dependencies\nexclude-types: [chore]\nbump-minor-types: []\n")
	initConfig()

	assert.NoError(t, validateConfigTypes())
}

func TestRepoTopLevelIgnoresExportedGitDir(t *testing.T) {
	resetState(t)
	repo, other := t.TempDir(), t.TempDir()
	for _, d := range []string{repo, other} {
		out, err := exec.Command("git", "init", "-q", d).CombinedOutput()
		require.NoError(t, err, string(out))
	}
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))

	got := repoTopLevel(repo)

	want, err := filepath.EvalSymlinks(repo)
	require.NoError(t, err)
	gotResolved, err := filepath.EvalSymlinks(got)
	require.NoError(t, err)
	assert.Equal(t, want, gotResolved)
}

func TestListEnvIsSplitOnCommasAndWhitespace(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	commitFile(t, "c.txt", "chore: Rupert tidy")
	commitFile(t, "d.txt", "docs: Gerald words")
	gittest.Tag(t, "v1.1.0")

	for _, value := range []string{"chore,docs", "chore docs", "chore, docs"} {
		t.Setenv("SHIP_EXCLUDE_TYPES", value)
		out := captureStdout(t, func() {
			_, err := runRoot(t, "changelog", "--regenerate", "--dry-run")
			require.NoError(t, err, value)
		})
		assert.NotContains(t, out, "Rupert tidy", value)
		assert.NotContains(t, out, "Gerald words", value)
		assert.Contains(t, out, "Gerald repair", value) // other types are still listed
		assert.NotContains(t, out, "Chores", value)
	}
}

func TestChangelogTypesFromEnvironment(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	commitFile(t, "c.txt", "deps: Arthur bump")
	gittest.Tag(t, "v1.1.0")

	for _, value := range []string{`{"deps":"Dependencies"}`, "deps=Dependencies"} {
		t.Setenv("SHIP_CHANGELOG_TYPES", value)
		out := captureStdout(t, func() {
			_, err := runRoot(t, "changelog", "--regenerate", "--dry-run")
			require.NoError(t, err, value)
		})
		assert.Contains(t, out, "### Dependencies", value)
		assert.Contains(t, out, "Arthur bump", value)
	}
}

func TestChangelogTypesFromEnvironmentMalformedIsRejectedClearly(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	t.Setenv("SHIP_CHANGELOG_TYPES", "deps Dependencies")

	_, err := runRoot(t, "changelog", "--dry-run")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "changelog-types")
	assert.Contains(t, err.Error(), "type=Header")
}

func TestInitConfig_DirectoryFromCwdConfigLoadsThatReposConfig(t *testing.T) {
	home, cwd := isolateHome(t)
	repo := t.TempDir()
	require.NoError(t, exec.Command("git", "init", "-q", repo).Run())
	writeShipYaml(t, home, "changelog-header: home\n")
	writeShipYaml(t, repo, "repository-url: https://repo.example/Rupert\nchangelog-date-format: repo\n")
	writeShipYaml(t, cwd, "directory: "+filepath.ToSlash(repo)+"\nchangelog-date-format: cwd\n")

	initConfig()

	require.NoError(t, configErr)
	assert.Equal(t, "https://repo.example/Rupert", viper.GetString("repository-url"))
	assert.Equal(t, "cwd", viper.GetString("changelog-date-format"), "the cwd file still wins over the repo's")
	assert.Equal(t, "home", viper.GetString("changelog-header"))
	assert.Len(t, loadedConfigFiles, 3)
}

func TestInitProceedsPastAMalformedDiscoveredConfig(t *testing.T) {
	_, project := isolateHome(t)
	writeShipYaml(t, project, "push: [oops\n")

	_, err := runRoot(t, "init", "--minimal", "--auto-approve")

	require.NoError(t, err)
	written, err := os.ReadFile(filepath.Join(project, ".ship.yaml"))
	require.NoError(t, err)
	assert.Contains(t, string(written), "# Ship Configuration")
}

func TestEnvShowsAMalformedDiscoveredConfigAndContinues(t *testing.T) {
	_, project := isolateHome(t)
	writeShipYaml(t, project, "push: [oops\n")

	out := captureStdout(t, func() {
		_, err := runRoot(t, "env")
		require.NoError(t, err)
	})

	assert.Contains(t, out, "cannot parse config file")
	assert.Contains(t, out, ".ship.yaml")
	assert.Contains(t, lineWith(out, "│ output"), "CHANGELOG.md")
}

func TestExplicitBrokenConfigStillFailsInitAndEnv(t *testing.T) {
	isolateHome(t)
	broken := filepath.Join(t.TempDir(), "broken.yaml")
	require.NoError(t, os.WriteFile(broken, []byte("push: [oops\n"), 0o600))

	for _, cmd := range []string{"init", "env"} {
		_, err := runRoot(t, "--config", broken, cmd, "--auto-approve")
		assert.Error(t, err, cmd)
	}
}

func TestConfigErrorsUseOneWording(t *testing.T) {
	isolateHome(t)
	broken := filepath.Join(t.TempDir(), "broken.yaml")
	require.NoError(t, os.WriteFile(broken, []byte("push: [oops\n"), 0o600))
	t.Cleanup(func() { cfgFile = "" })

	cfgFile = broken
	initConfig()
	explicitErr := configErr

	cfgFile = ""
	require.NoError(t, os.WriteFile(".ship.yaml", []byte("push: [oops\n"), 0o600))
	initConfig()
	discoveredErr := configErr

	require.Error(t, explicitErr)
	require.Error(t, discoveredErr)
	assert.Contains(t, explicitErr.Error(), "cannot parse config file")
	assert.Contains(t, discoveredErr.Error(), "cannot parse config file")

	cfgFile = filepath.Join(t.TempDir(), "absent.yaml")
	initConfig()
	assert.ErrorContains(t, configErr, "does not exist")
}

func TestFlagHelpDescribesConfigAndSigningKey(t *testing.T) {
	config := rootCmd.PersistentFlags().Lookup("config").Usage
	assert.Contains(t, config, "--directory")
	assert.Contains(t, config, "only this file")

	key := rootCmd.PersistentFlags().Lookup("signing-key").Usage
	for _, form := range []string{"GPG key ID", "email identity", "key file path", "ssh-", "commits and tags"} {
		assert.Contains(t, key, form)
	}
}

func TestInitTemplatesUseOnlyKnownConfigKeys(t *testing.T) {
	for name, render := range map[string]func(string) (string, error){
		"minimal": config.RenderMinimalTemplate,
		"full":    config.RenderFullTemplate,
	} {
		t.Run(name, func(t *testing.T) {
			resetState(t)
			_, project := isolateHome(t)
			require.NoError(t, exec.Command("git", "init", "-q", project).Run())
			out, err := render(project)
			require.NoError(t, err)
			writeShipYaml(t, project, out)

			initConfig()

			require.NoError(t, configErr)
			assert.Empty(t, unknownConfigKeys)
		})
	}
}
