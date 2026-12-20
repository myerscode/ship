package cmd

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/myerscode/ship/internal/support/config"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCollectOptions_DerivedFromFlags(t *testing.T) {
	resetState(t)
	options, _ := collectOptions()

	keys := map[string]ConfigOption{}
	for _, o := range options {
		keys[o.Key] = o
	}

	assert.Contains(t, keys, "signing-key")
	assert.Contains(t, keys, "changelog-template")
	assert.NotContains(t, keys, "template")
	assert.Contains(t, keys, "git-commit-message")
	assert.NotContains(t, keys, "show-format")
	for _, cliOnly := range []string{"regenerate", "show-latest", "latest", "format", "minimal", "full"} {
		assert.NotContains(t, keys, cliOnly)
	}
	assert.NotContains(t, keys, "validate")
	assert.NotContains(t, keys, "minimal")
	assert.Contains(t, keys, "changelog-types")
	assert.Contains(t, keys, "bump-minor-types")
	assert.Equal(t, "patch", keys["type"].DefaultValue)
	assert.Equal(t, false, keys["dry-run"].DefaultValue)
}

func TestDetermineSource(t *testing.T) {
	resetState(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	project := t.TempDir()
	t.Chdir(project)
	// The configured value equals the default; it must still be reported as config.
	require.NoError(t, os.WriteFile(".ship.yaml", []byte("output: CHANGELOG.md\n"), 0o600))
	t.Setenv("SHIP_PUSH", "true")
	initConfig()
	_, flags := collectOptions()

	assert.Equal(t, "config", determineSource("output", "SHIP_OUTPUT", flags["output"]))
	assert.Equal(t, "env", determineSource("push", "SHIP_PUSH", flags["push"]))
	assert.Equal(t, "default", determineSource("force-bump", "SHIP_FORCE_BUMP", flags["force-bump"]))

	parseAndBind(t, releaseCmd, "--force-bump")
	_, flags = collectOptions()
	assert.Equal(t, "flag", determineSource("force-bump", "SHIP_FORCE_BUMP", flags["force-bump"]))
}

func TestEmptyEnvVarIsTreatedAsUnset(t *testing.T) {
	resetState(t)
	isolateHome(t)
	t.Setenv("SHIP_SIGNING_KEY", "")
	initConfig()
	_, flags := collectOptions()

	assert.Equal(t, "default", determineSource("signing-key", "SHIP_SIGNING_KEY", flags["signing-key"]))
	assert.False(t, config.IsExplicit("signing-key"))
}

func TestEnvReportsGitDerivedIdentity(t *testing.T) {
	resetState(t)
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.name", "Rupert"}} {
		out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		require.NoError(t, err, string(out))
	}
	viper.Set("directory", dir)
	t.Cleanup(func() { viper.Set("directory", nil) })

	out := captureStdout(t, func() { runEnv(envCmd, nil) })

	line := lineWith(out, "git-commit-user-name")
	assert.Contains(t, line, "Rupert")
	assert.Contains(t, line, "git")
	assert.NotContains(t, lineWith(out, "git-commit-user-name"), "default")
}

func lineWith(out, key string) string {
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, key) {
			return l
		}
	}
	return ""
}

func TestEnvMarksOnlyInvalidValues(t *testing.T) {
	resetState(t)
	isolateHome(t)
	initConfig()
	out := captureStdout(t, func() { runEnv(envCmd, nil) })
	assert.NotContains(t, out, "(invalid)")

	t.Setenv("SHIP_PUSH", "maybe")
	initConfig()
	out = captureStdout(t, func() { runEnv(envCmd, nil) })
	assert.Contains(t, lineWith(out, "│ push"), "(invalid)")
	assert.NotContains(t, lineWith(out, "│ output"), "(invalid)")
}

func TestEnvPrintsLongValuesInFullAndKeepsTheInvalidMarker(t *testing.T) {
	resetState(t)
	isolateHome(t)
	longURL := "https://github.com/example-org/some-very-long-repository-name-for-Rupert"
	t.Setenv("SHIP_REPOSITORY_URL", longURL)
	t.Setenv("SHIP_CHANGELOG_TYPES", `{"improvement":"New"} not json`)
	initConfig()

	out := captureStdout(t, func() { runEnv(envCmd, nil) })

	assert.Contains(t, lineWith(out, "│ repository-url"), longURL)
	types := lineWith(out, "│ changelog-types")
	assert.Contains(t, types, `{"improvement":"New"} not json (invalid)`)
	assert.NotContains(t, out, "...")
}

func TestEnvKeepsMultiLineValuesOnOneRow(t *testing.T) {
	resetState(t)
	_, project := isolateHome(t)
	writeShipYaml(t, project, "changelog-header: \"# Title\\n\\nBody text\"\n")
	initConfig()

	out := captureStdout(t, func() { runEnv(envCmd, nil) })

	assert.Contains(t, lineWith(out, "│ changelog-header"), `# Title\n\nBody text`)
}
