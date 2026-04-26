package cmd

import (
	"fmt"
	"os"
	"ship/internal/support/logger"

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

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "ship",
	Short: "Ship - A powerful CLI tool for shipping applications",
	Long: `Ship is a CLI application built with Cobra and Viper that helps you
ship your applications with ease. Configure it via environment variables,
config files, or command line flags.`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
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
	cobra.OnInitialize(initConfig, initLogger)

	// Global persistent flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.ship.yaml)")

	// Logging flags - these are mutually exclusive
	rootCmd.PersistentFlags().Bool("debug", false, "enable debug logging (shows all log levels)")
	rootCmd.PersistentFlags().Bool("silent", false, "disable all logging output")
	rootCmd.PersistentFlags().Bool("verbose", false, "enable verbose logging (info level and above)")

	// Common operation flags
	rootCmd.PersistentFlags().Bool("dry-run", false, "show what would happen without making changes")
	rootCmd.PersistentFlags().StringP("directory", "d", ".", "path to the git repository")
	rootCmd.PersistentFlags().Bool("auto-approve", false, "automatically approve all prompts without asking for confirmation")
	rootCmd.PersistentFlags().String("signing-key", "", "GPG key ID to use for signing commits and tags")

	// Bind flags to viper
	mustBindFlag("debug", rootCmd.PersistentFlags().Lookup("debug"))
	mustBindFlag("silent", rootCmd.PersistentFlags().Lookup("silent"))
	mustBindFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
	mustBindFlag("dry-run", rootCmd.PersistentFlags().Lookup("dry-run"))
	mustBindFlag("directory", rootCmd.PersistentFlags().Lookup("directory"))
	mustBindFlag("auto-approve", rootCmd.PersistentFlags().Lookup("auto-approve"))
	mustBindFlag("signing-key", rootCmd.PersistentFlags().Lookup("signing-key"))

	// Set defaults
	viper.SetDefault("debug", false)
	viper.SetDefault("silent", false)
	viper.SetDefault("verbose", false)
	viper.SetDefault("dry-run", false)
	viper.SetDefault("directory", ".")
	viper.SetDefault("auto-approve", false)
	viper.SetDefault("signing-key", "")
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		// Search config in home directory with name ".ship" (without extension).
		viper.AddConfigPath(home)
		viper.AddConfigPath(".")
		viper.SetConfigType("yaml")
		viper.SetConfigName(".ship")
	}

	// Set environment variable prefix
	viper.SetEnvPrefix("SHIP")
	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	_ = viper.ReadInConfig()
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
	case viper.GetBool("verbose"):
		logLevel = logger.InfoLevel
	default:
		logLevel = logger.InfoLevel // Default to warn level
	}

	logger.Initialize(logLevel)

	// Log the configuration file usage with our logger instead of fmt
	if viper.ConfigFileUsed() != "" {
		logger.Debug("Using config file", "file", viper.ConfigFileUsed())
	}
}
