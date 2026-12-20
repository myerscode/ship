package cmd

import (
	"fmt"
	"github.com/myerscode/ship/internal/support/logger"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// mustBindFlag binds a viper key to a cobra flag, panicking on failure.
// Safe to use in init() where there is no caller to return an error to.
func mustBindFlag(key string, flag *pflag.Flag) {
	if err := viper.BindPFlag(key, flag); err != nil {
		panic(fmt.Sprintf("failed to bind flag %q: %v", key, err))
	}
}

// flagKeyAliases maps flag names to the viper key they feed when the two differ.
var flagKeyAliases = map[string]string{
	"template": "changelog-template",
	"latest":   "show-latest",
	"format":   "show-format",
}

// flagKey returns the viper key for a flag name.
func flagKey(name string) string {
	if k, ok := flagKeyAliases[name]; ok {
		return k
	}
	return name
}

// bindCommandFlags binds the flags of the command being executed to viper.
// Several commands share viper keys (push, type, output...), so binding must
// happen per execution, otherwise the last command registered would win.
func bindCommandFlags(cmd *cobra.Command) {
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		if f.Name == "help" || f.Name == "config" {
			return
		}
		mustBindFlag(flagKey(f.Name), f)
	})
}

// version is set at build time: -ldflags "-X github.com/myerscode/ship/cmd.version=1.2.3".
var version = "dev"

// buildVersion returns current unless it is still "dev" and the binary was built
// by `go install module@version`, whose main module version is then the release.
// (version must stay a plain string so -ldflags -X can set it.)
func buildVersion(current string) string {
	if current != "dev" {
		return current
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return current
}

var cfgFile string

var rootCmd = &cobra.Command{
	Use:     "ship",
	Short:   "Automate releases using conventional commits",
	Version: version,
	Long:    `Ship analyzes conventional commit history to determine version bumps, generate changelogs, manage git tags, and orchestrate the full release lifecycle.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Flags parsed fine: any error from here on is a runtime error, not a usage error.
		cmd.SilenceUsage = true
		if configErr != nil {
			return configErr
		}
		bindCommandFlags(cmd)
		return validateBoolKeys()
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	version = buildVersion(version)
	rootCmd.Version = version

	cobra.OnInitialize(initConfig, initLogger)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: $HOME/.ship.yaml, overridden by ./.ship.yaml)")

	rootCmd.PersistentFlags().Bool("debug", false, "enable debug logging (shows all log levels)")
	rootCmd.PersistentFlags().Bool("silent", false, "suppress log messages (command output such as previews is still printed)")
	rootCmd.PersistentFlags().Bool("verbose", false, "no-op, kept for compatibility: info-level logging is already the default (use --debug for more)")

	rootCmd.PersistentFlags().Bool("dry-run", false, "show what would happen without making changes")
	rootCmd.PersistentFlags().StringP("directory", "d", ".", "path to the git repository")
	rootCmd.PersistentFlags().Bool("auto-approve", false, "automatically approve all prompts without asking for confirmation")
	rootCmd.PersistentFlags().String("signing-key", "", "GPG key ID, or SSH key file path / ssh- literal, to use for signing commits and tags")

	mustBindFlag("debug", rootCmd.PersistentFlags().Lookup("debug"))
	mustBindFlag("silent", rootCmd.PersistentFlags().Lookup("silent"))
	mustBindFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
	mustBindFlag("dry-run", rootCmd.PersistentFlags().Lookup("dry-run"))
	mustBindFlag("directory", rootCmd.PersistentFlags().Lookup("directory"))
	mustBindFlag("auto-approve", rootCmd.PersistentFlags().Lookup("auto-approve"))
	mustBindFlag("signing-key", rootCmd.PersistentFlags().Lookup("signing-key"))

	viper.SetDefault("debug", false)
	viper.SetDefault("silent", false)
	viper.SetDefault("verbose", false)
	viper.SetDefault("dry-run", false)
	viper.SetDefault("directory", ".")
	viper.SetDefault("auto-approve", false)
	viper.SetDefault("signing-key", "")
}

// loadedConfigFiles lists the config files read, lowest precedence first.
var loadedConfigFiles []string

// configErr is a failure to read an explicit or discovered config file. The
// cobra initializer cannot return it, so PersistentPreRunE does.
var configErr error

// unknownConfigKeys are top-level keys in the loaded files that ship does not use.
var unknownConfigKeys []string

// initConfig reads in config file(s) and ENV variables if set.
// Without --config, $HOME/.ship.yaml is read first and ./.ship.yaml is merged
// over it, so project settings override home settings.
func initConfig() {
	loadedConfigFiles = nil
	configErr = nil
	unknownConfigKeys = nil
	viper.SetConfigType("yaml")

	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
		if err := viper.ReadInConfig(); err != nil {
			configErr = fmt.Errorf("cannot read config file %s: %w", cfgFile, err)
		} else {
			loadedConfigFiles = append(loadedConfigFiles, cfgFile)
		}
	} else {
		candidates := []string{configFileName}
		// No home directory (e.g. $HOME unset in a container) just means no home config.
		if home, err := os.UserHomeDir(); err == nil {
			candidates = []string{filepath.Join(home, configFileName), configFileName}
		}
		for _, path := range candidates {
			if len(loadedConfigFiles) > 0 && sameFile(loadedConfigFiles[0], path) {
				continue // cwd is $HOME: do not load the same file twice
			}
			if _, err := os.Stat(path); err != nil {
				continue
			}
			viper.SetConfigFile(path)
			read := viper.MergeInConfig
			if len(loadedConfigFiles) == 0 {
				read = viper.ReadInConfig
			}
			if err := read(); err != nil {
				configErr = fmt.Errorf("cannot parse config file %s: %w", path, err)
				break
			}
			loadedConfigFiles = append(loadedConfigFiles, path)
		}
	}

	if configErr == nil {
		known := knownConfigKeys()
		for key := range viper.AllSettings() {
			if !known[key] {
				unknownConfigKeys = append(unknownConfigKeys, key)
			}
		}
		sort.Strings(unknownConfigKeys)
	}

	viper.SetEnvPrefix("SHIP")
	// Keys use hyphens (dry-run) but env vars use underscores (SHIP_DRY_RUN).
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_", ".", "_"))
	viper.AutomaticEnv()
}

func sameFile(a, b string) bool {
	ai, errA := os.Stat(a)
	bi, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(ai, bi)
}

// initLogger initializes the logger based on the provided flags
func initLogger() {
	var logLevel logger.LogLevel

	// Determine log level based on flags (in order of precedence)
	switch {
	case viper.GetBool("silent"):
		logLevel = logger.SilentLevel
	case viper.GetBool("debug"):
		logLevel = logger.DebugLevel
	default:
		logLevel = logger.InfoLevel
	}

	logger.Initialize(logLevel)

	// Log the configuration file usage with our logger instead of fmt
	for _, f := range loadedConfigFiles {
		logger.Debug("Using config file", "file", f)
	}
	if len(unknownConfigKeys) > 0 {
		logger.Warn("Ignoring unknown config keys (run 'ship env' to list valid ones)", "keys", strings.Join(unknownConfigKeys, ", "))
	}
}
