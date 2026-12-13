package cmd

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCollectOptions_DerivedFromFlags(t *testing.T) {
	options, _ := collectOptions()

	keys := map[string]ConfigOption{}
	for _, o := range options {
		keys[o.Key] = o
	}

	assert.Contains(t, keys, "signing-key")
	assert.Contains(t, keys, "changelog-template")
	assert.NotContains(t, keys, "template")
	assert.Contains(t, keys, "git-commit-message")
	assert.Contains(t, keys, "show-format")
	assert.Equal(t, "patch", keys["type"].DefaultValue)
	assert.Equal(t, false, keys["dry-run"].DefaultValue)
}

func TestDetermineSource(t *testing.T) {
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
	assert.Equal(t, "default", determineSource("regenerate", "SHIP_REGENERATE", flags["regenerate"]))

	parseAndBind(t, releaseCmd, "--regenerate")
	_, flags = collectOptions()
	assert.Equal(t, "flag", determineSource("regenerate", "SHIP_REGENERATE", flags["regenerate"]))
}
