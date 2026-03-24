package cmd

import (
	"fmt"
	"os"
	"sort"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// envCmd represents the env command
var envCmd = &cobra.Command{
	Use:   "env",
	Short: "Display current configuration and environment settings",
	Long: `Display all configurable options for Ship, showing:
- Current values as seen by Ship
- Default values for each option
- Source of each value (environment variable, config file, or default)
- Whether a config file was detected and loaded

This is useful for debugging configuration issues and understanding
how Ship is configured in your environment.

Examples:
  # Show all configuration
  ship env

  # Show configuration with a specific config file
  ship --config /path/to/.ship.yaml env`,
	Run: runEnv,
}

func init() {
	rootCmd.AddCommand(envCmd)
}

// ConfigOption represents a single configuration option
type ConfigOption struct {
	Key          string
	CurrentValue interface{}
	DefaultValue interface{}
	Source       string
	EnvVar       string
}

func runEnv(cmd *cobra.Command, args []string) {
	// Check if config file is detected
	configFile := viper.ConfigFileUsed()

	// Define all configuration options with their defaults
	options := []ConfigOption{
		// Global flags
		{Key: "debug", DefaultValue: false, EnvVar: "SHIP_DEBUG"},
		{Key: "verbose", DefaultValue: false, EnvVar: "SHIP_VERBOSE"},
		{Key: "silent", DefaultValue: false, EnvVar: "SHIP_SILENT"},
		{Key: "dry-run", DefaultValue: false, EnvVar: "SHIP_DRY_RUN"},
		{Key: "directory", DefaultValue: ".", EnvVar: "SHIP_DIRECTORY"},
		{Key: "auto-approve", DefaultValue: false, EnvVar: "SHIP_AUTO_APPROVE"},

		// Bump command flags
		{Key: "push", DefaultValue: false, EnvVar: "SHIP_PUSH"},
		{Key: "force-bump", DefaultValue: false, EnvVar: "SHIP_FORCE_BUMP"},
		{Key: "type", DefaultValue: "patch", EnvVar: "SHIP_TYPE"},
		{Key: "bump-version", DefaultValue: "", EnvVar: "SHIP_BUMP_VERSION"},

		// Changelog command flags
		{Key: "output", DefaultValue: "CHANGELOG.md", EnvVar: "SHIP_OUTPUT"},
		{Key: "regenerate", DefaultValue: false, EnvVar: "SHIP_REGENERATE"},
		{Key: "commit", DefaultValue: false, EnvVar: "SHIP_COMMIT"},
		{Key: "git-commit-user-name", DefaultValue: "", EnvVar: "SHIP_GIT_COMMIT_USER_NAME"},
		{Key: "git-commit-user-email", DefaultValue: "", EnvVar: "SHIP_GIT_COMMIT_USER_EMAIL"},
		{Key: "git-commit-message", DefaultValue: "docs: update CHANGELOG.md", EnvVar: "SHIP_GIT_COMMIT_MESSAGE"},

		// Release command flags
		{Key: "release-commit", DefaultValue: false, EnvVar: "SHIP_RELEASE_COMMIT"},
	}

	// Get current values and determine sources
	for i := range options {
		opt := &options[i]
		opt.CurrentValue = viper.Get(opt.Key)
		opt.Source = determineSource(opt.Key, opt.EnvVar, opt.DefaultValue)
	}

	// Sort options by key for consistent display
	sort.Slice(options, func(i, j int) bool {
		return options[i].Key < options[j].Key
	})

	// Print header
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86"))

	fmt.Println(headerStyle.Render("Ship Configuration Environment"))
	fmt.Println()

	// Config file status
	if configFile != "" {
		successStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
		fmt.Print(successStyle.Render("✓ Config file detected: "))
		fmt.Println(configFile)
	} else {
		warnStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("208"))
		fmt.Println(warnStyle.Render("✗ No config file detected"))
		fmt.Println("  Searched locations:")
		home, _ := os.UserHomeDir()
		fmt.Printf("    - %s/.ship.yaml\n", home)
		fmt.Println("    - ./.ship.yaml")
	}
	fmt.Println()

	// Create table columns
	columns := []table.Column{
		{Title: "Option", Width: 25},
		{Title: "Current Value", Width: 25},
		{Title: "Default", Width: 20},
		{Title: "Source", Width: 10},
	}

	// Convert options to table rows
	rows := make([]table.Row, len(options))
	for i, opt := range options {
		currentStr := formatValue(opt.CurrentValue)
		defaultStr := formatValue(opt.DefaultValue)

		// Truncate long values
		if len(currentStr) > 23 {
			currentStr = currentStr[:20] + "..."
		}
		if len(defaultStr) > 18 {
			defaultStr = defaultStr[:15] + "..."
		}

		rows[i] = table.Row{opt.Key, currentStr, defaultStr, opt.Source}
	}

	// Create table
	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(false),
		table.WithHeight(len(rows)+1),
	)

	// Style the table - remove any row highlighting
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(true)
	s.Selected = lipgloss.NewStyle()
	t.SetStyles(s)

	// Render table
	tableStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240"))

	fmt.Println(tableStyle.Render(t.View()))
	fmt.Println()

	// Legend
	legendStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241"))

	legend := `Source Legend:
  flag    - Set via command line flag (highest priority)
  env     - Set via environment variable
  config  - Set in config file
  default - Using default value (lowest priority)`

	fmt.Println(legendStyle.Render(legend))
	fmt.Println()
}

// determineSource figures out where a configuration value came from
func determineSource(key, envVar string, defaultValue interface{}) string {
	currentValue := viper.Get(key)

	// Check if set via command line flag first (highest priority)
	if cmd := rootCmd; cmd != nil {
		if flag := cmd.PersistentFlags().Lookup(key); flag != nil && flag.Changed {
			return "flag"
		}
		// Check subcommands
		for _, subCmd := range cmd.Commands() {
			if flag := subCmd.Flags().Lookup(key); flag != nil && flag.Changed {
				return "flag"
			}
		}
	}

	// Check if set via environment variable
	if envVar != "" {
		if _, exists := os.LookupEnv(envVar); exists {
			return "env"
		}
	}

	// Check if set in config file
	if viper.ConfigFileUsed() != "" && viper.InConfig(key) {
		// Only consider it from config if it's different from default
		if !valuesEqual(currentValue, defaultValue) {
			return "config"
		}
	}

	return "default"
}

// formatValue formats a value for display
func formatValue(value interface{}) string {
	if value == nil {
		return "<nil>"
	}

	switch v := value.(type) {
	case string:
		if v == "" {
			return `""`
		}
		return v
	case bool:
		if v {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprintf("%v", v)
	}
}

// valuesEqual compares two values for equality
func valuesEqual(a, b interface{}) bool {
	return fmt.Sprintf("%v", a) == fmt.Sprintf("%v", b)
}
