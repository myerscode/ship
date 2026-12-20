package cmd

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// parseAndBind parses args into c's flags, binds them like a real execution
// and restores the flags afterwards so tests stay independent.
func parseAndBind(t *testing.T, c *cobra.Command, args ...string) {
	t.Helper()
	t.Cleanup(func() {
		c.Flags().VisitAll(func(f *pflag.Flag) {
			_ = f.Value.Set(f.DefValue)
			f.Changed = false
		})
	})
	require.NoError(t, c.ParseFlags(args))
	bindCommandFlags(c)
}

func TestBindCommandFlags_ReleaseFlagsWin(t *testing.T) {
	resetState(t)
	parseAndBind(t, releaseCmd, "--push", "--force-bump", "--type", "minor", "-o", "REL.md", "--regenerate", "--bump-version", "2.0.0")

	assert.True(t, viper.GetBool("push"))
	assert.True(t, viper.GetBool("force-bump"))
	assert.Equal(t, "minor", viper.GetString("type"))
	assert.Equal(t, "REL.md", viper.GetString("output"))
	regenerate, err := releaseCmd.Flags().GetBool("regenerate")
	require.NoError(t, err)
	assert.True(t, regenerate, "--regenerate stays a working flag")
	assert.False(t, viper.GetBool("regenerate"), "but it is not a viper key")
	assert.Equal(t, "2.0.0", viper.GetString("bump-version"))
}

func TestBindCommandFlags_BumpAndChangelogStillBind(t *testing.T) {
	resetState(t)
	parseAndBind(t, bumpCmd, "--push", "--type", "major")
	assert.True(t, viper.GetBool("push"))
	assert.Equal(t, "major", viper.GetString("type"))

	parseAndBind(t, changelogCmd, "-o", "HISTORY.md", "--template", "t.tmpl")
	assert.Equal(t, "HISTORY.md", viper.GetString("output"))
	assert.Equal(t, "t.tmpl", viper.GetString("changelog-template"))
}

func TestBindCommandFlags_UnsetFlagKeepsDefault(t *testing.T) {
	resetState(t)
	parseAndBind(t, releaseCmd)

	assert.False(t, viper.GetBool("push"))
	assert.Equal(t, "patch", viper.GetString("type"))
}
