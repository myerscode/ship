package cmd

import (
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// resetState puts every piece of process-global state a cmd test can touch back to
// what a fresh process has: viper (with the production defaults and root flag
// bindings), cobra flag values, the config-loading results and SHIP_* variables.
// Call it first in every test so results do not depend on test order.
func resetState(t *testing.T) {
	t.Helper()

	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "SHIP_") {
			t.Setenv(name, "") // registers the restore; the variable is removed next
			_ = os.Unsetenv(name)
		}
	}

	viper.Reset()
	seedDefaults()
	bindRootFlags()
	cfgFile, configErr = "", nil
	loadedConfigFiles, unknownConfigKeys = nil, nil

	resetFlags(rootCmd)
	t.Cleanup(func() {
		resetFlags(rootCmd)
		viper.Reset()
		seedDefaults()
		bindRootFlags()
		cfgFile, configErr = "", nil
		loadedConfigFiles, unknownConfigKeys = nil, nil
	})
}

// resetFlags restores every flag of c and its subcommands to its default.
func resetFlags(c *cobra.Command) {
	restore := func(f *pflag.Flag) {
		if sv, ok := f.Value.(pflag.SliceValue); ok {
			_ = sv.Replace(nil)
		}
		_ = f.Value.Set(f.DefValue)
		f.Changed = false
	}
	c.SilenceUsage = false
	c.Flags().VisitAll(restore)
	c.PersistentFlags().VisitAll(restore)
	for _, sub := range c.Commands() {
		resetFlags(sub)
	}
}
