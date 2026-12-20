package cmd

import (
	"errors"
	"fmt"
	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/support/config"
	"github.com/myerscode/ship/internal/support/logger"
	shipversion "github.com/myerscode/ship/internal/version"
	"io/fs"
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
}

// cliOnlyFlags are mode switches that are read from the command line only (cmd.Flags()),
// never from viper, so a config file or SHIP_* variable cannot turn them on and they
// are not config keys (a config file that sets them gets the unknown-key warning).
var cliOnlyFlags = map[string]bool{
	"reformat": true, "validate": true, "regenerate": true, // changelog, release
	"latest": true, "format": true, // changelog show
	"minimal": true, "full": true, // init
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
		if f.Name == "help" || f.Name == "config" || cliOnlyFlags[f.Name] {
			return
		}
		mustBindFlag(flagKey(f.Name), f)
	})
}

// version is set at build time: -ldflags "-X github.com/myerscode/ship/cmd.version=1.2.3".
var version = "dev"

// buildVersion returns current unless it is still "dev" and the binary was built
// by `go install module@version`, whose main module version is then the release.
// The result never has a leading "v", so every install method prints the same.
// (version must stay a plain string so -ldflags -X can set it.)
func buildVersion(current string) string {
	if current != "dev" {
		return strings.TrimPrefix(current, "v")
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return strings.TrimPrefix(info.Main.Version, "v")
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
			switch {
			case cfgFile == "" && cmd.Name() == "env":
				// ship env is the diagnostic: runEnv reports the error and shows the defaults.
			case cfgFile == "" && cmd.Name() == "init":
				// init is the tool that repairs a broken discovered file: it overwrites it.
				logger.Warn("Ignoring unreadable config file", "error", configErr.Error())
			default:
				return configErr
			}
		}
		bindCommandFlags(cmd)
		if cmd.Name() == "env" {
			return nil // ship env is a diagnostic: it flags bad values instead of failing on them
		}
		if err := validateBoolKeys(); err != nil {
			return err
		}
		return validateConfigTypes()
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

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file; when set, only this file is read (default: $HOME/.ship.yaml, then the --directory repository's .ship.yaml, then ./.ship.yaml, each overriding the last)")

	rootCmd.PersistentFlags().Bool("debug", false, "enable debug logging (shows all log levels)")
	rootCmd.PersistentFlags().Bool("silent", false, "suppress log messages (command output such as previews is still printed)")
	rootCmd.PersistentFlags().Bool("verbose", false, "no-op, kept for compatibility: info-level logging is already the default (use --debug for more)")

	rootCmd.PersistentFlags().Bool("dry-run", false, "show what would happen without making changes")
	rootCmd.PersistentFlags().StringP("directory", "d", ".", "path to the git repository")
	rootCmd.PersistentFlags().Bool("auto-approve", false, "automatically approve all prompts without asking for confirmation")
	rootCmd.PersistentFlags().String("signing-key", "", "key to sign commits and tags with (git commit -S, git tag -u): GPG key ID, email identity, GPG or SSH key file path, or ssh- public key literal")

	bindRootFlags()
	seedDefaults()
}

// bindRootFlags binds the persistent root flags to their viper keys.
func bindRootFlags() {
	for _, name := range []string{"debug", "silent", "verbose", "dry-run", "directory", "auto-approve", "signing-key"} {
		mustBindFlag(name, rootCmd.PersistentFlags().Lookup(name))
	}
}

// seedDefaults registers every viper default. It is a function (not scattered init
// code) so tests can rebuild viper's defaults after a reset.
func seedDefaults() {
	for key, def := range map[string]any{
		"debug": false, "silent": false, "verbose": false, "dry-run": false,
		"directory": ".", "auto-approve": false, "signing-key": "",
		"push": false, "force-bump": false, "type": shipversion.BumpPatch, "bump-version": "",
		"output": config.DefaultChangelogFile, "commit": false, "changelog-template": "",
		"changelog-date-format": config.DefaultDateFormat, "changelog-header": "", "repository-url": "",
	} {
		viper.SetDefault(key, def)
	}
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
			configErr = configLoadError(cfgFile, err)
		} else {
			loadedConfigFiles = append(loadedConfigFiles, cfgFile)
		}
	} else {
		// Lowest precedence first: home, then the --directory repo's project file, then the cwd's.
		var home string
		if h, err := os.UserHomeDir(); err == nil { // no home (e.g. $HOME unset in a container) just means no home config
			home = h
		}
		load := func(path string) bool {
			if path == "" || configErr != nil {
				return false
			}
			for _, loaded := range loadedConfigFiles {
				if sameFile(loaded, path) {
					return false // e.g. cwd is $HOME: do not load the same file twice
				}
			}
			if _, err := os.Stat(path); err != nil {
				return false
			}
			viper.SetConfigFile(path)
			read := viper.MergeInConfig
			if len(loadedConfigFiles) == 0 {
				read = viper.ReadInConfig
			}
			if err := read(); err != nil {
				configErr = configLoadError(path, err)
				return false
			}
			loadedConfigFiles = append(loadedConfigFiles, path)
			return true
		}
		if home != "" {
			load(filepath.Join(home, configFileName))
		}
		// Flags are not bound to viper yet, so resolve --directory > env > a directory set in
		// the home or cwd file by hand. The cwd file is merged last so it still overrides the repo's.
		load(directoryProjectConfig(resolveDirectory(configuredDirectory(home))))
		load(configFileName)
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

// configLoadError words a config file failure the same way for --config and discovered files.
func configLoadError(path string, err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("config file %s does not exist", path)
	}
	return fmt.Errorf("cannot parse config file %s: %w", path, err)
}

// requestedDirectory resolves the --directory value before viper is bound to the flags:
// the flag, then SHIP_DIRECTORY, then a directory set in the loaded config.
func requestedDirectory() string {
	configured := ""
	if viper.InConfig("directory") {
		configured = viper.GetString("directory")
	}
	return resolveDirectory(configured)
}

// resolveDirectory picks the directory: the flag, then SHIP_DIRECTORY, then configured
// (a `directory:` from a config file), then ".".
func resolveDirectory(configured string) string {
	if f := rootCmd.PersistentFlags().Lookup("directory"); f != nil && f.Changed {
		return f.Value.String()
	}
	if v := os.Getenv(config.EnvVarName("directory")); v != "" {
		return v
	}
	if configured != "" {
		return configured
	}
	return "."
}

// configuredDirectory returns `directory:` from the home or cwd file (the cwd file wins),
// read before the repository's own file is chosen. Parse errors surface when the files load.
func configuredDirectory(home string) string {
	dir := ""
	paths := []string{configFileName}
	if home != "" {
		paths = []string{filepath.Join(home, configFileName), configFileName}
	}
	for _, path := range paths {
		v := viper.New()
		v.SetConfigFile(path)
		v.SetConfigType("yaml")
		if v.ReadInConfig() == nil && v.InConfig("directory") {
			dir = v.GetString("directory")
		}
	}
	return dir
}

// repoTopLevel returns the top-level directory of the git repository containing dir, or "".
func repoTopLevel(dir string) string {
	out, err := git.Run("-C", dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return ""
	}
	return filepath.FromSlash(strings.TrimSpace(string(out)))
}

// directoryProjectConfig is the project config of the repository at dir. It is "" when
// dir is not a repository, and for the default ".".
func directoryProjectConfig(dir string) string {
	if dir == "." {
		return "" // the default: the cwd file is loaded on its own
	}
	if top := repoTopLevel(dir); top != "" {
		return filepath.Join(top, configFileName)
	}
	return ""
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
