package cmd

import (
	"fmt"
	"os"
	"sort"

	"ship/internal/support/config"
	"ship/internal/support/format"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var envCmd = &cobra.Command{
	Use:   "env",
	Short: "Display current configuration and environment settings",
	Long: `Show all configuration options with their current values, defaults, and sources
(flag, env, config file, or default). Useful for debugging configuration issues.`,
	Example: `  ship env
  ship --config /path/to/.ship.yaml env`,
	Run: runEnv,
}

func init() {
	rootCmd.AddCommand(envCmd)
}

// ConfigOption represents a single configuration option
type ConfigOption struct {
	Key          string
	CurrentValue any
	DefaultValue any
	Source       string
	EnvVar       string
}

func runEnv(cmd *cobra.Command, args []string) {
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
		{Key: "changelog-template", DefaultValue: "", EnvVar: "SHIP_CHANGELOG_TEMPLATE"},
		{Key: "changelog-date-format", DefaultValue: "January 2, 2006", EnvVar: "SHIP_CHANGELOG_DATE_FORMAT"},
		{Key: "changelog-header", DefaultValue: "", EnvVar: "SHIP_CHANGELOG_HEADER"},
		{Key: "repository-url", DefaultValue: "", EnvVar: "SHIP_REPOSITORY_URL"},

		// Release command flags
		{Key: "release-commit", DefaultValue: false, EnvVar: "SHIP_RELEASE_COMMIT"},
	}

	commit := config.ResolveCommitConfig(viper.GetString("directory"))
	resolved := map[string]string{
		"git-commit-user-name":  commit.UserName,
		"git-commit-user-email": commit.UserEmail,
		"git-commit-message":    commit.Message,
	}

	for i := range options {
		opt := &options[i]
		opt.CurrentValue = viper.Get(opt.Key)
		if v, ok := resolved[opt.Key]; ok {
			opt.CurrentValue = v
		}
		opt.Source = determineSource(opt.Key, opt.EnvVar, opt.DefaultValue)
	}

	sort.Slice(options, func(i, j int) bool {
		return options[i].Key < options[j].Key
	})

	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86"))

	fmt.Println(headerStyle.Render("Ship Configuration Environment"))
	fmt.Println()

	if len(loadedConfigFiles) > 0 {
		successStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
		fmt.Print(successStyle.Render("✓ Config file detected: "))
		last := len(loadedConfigFiles) - 1
		fmt.Println(loadedConfigFiles[last])
		for i := last - 1; i >= 0; i-- {
			fmt.Printf("  also loaded (lower precedence): %s\n", loadedConfigFiles[i])
		}
	} else {
		warnStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("208"))
		fmt.Println(warnStyle.Render("✗ No config file detected"))
		fmt.Println("  Searched locations:")
		home, _ := os.UserHomeDir()
		fmt.Printf("    - %s/.ship.yaml\n", home)
		fmt.Println("    - ./.ship.yaml")
	}
	fmt.Println()

	columns := []table.Column{
		{Title: "Option", Width: 25},
		{Title: "Current Value", Width: 25},
		{Title: "Default", Width: 20},
		{Title: "Source", Width: 10},
	}

	rows := make([]table.Row, len(options))
	for i, opt := range options {
		currentStr := format.Value(opt.CurrentValue)
		defaultStr := format.Value(opt.DefaultValue)

		// Truncate long values
		if len(currentStr) > 23 {
			currentStr = currentStr[:20] + "..."
		}
		if len(defaultStr) > 18 {
			defaultStr = defaultStr[:15] + "..."
		}

		rows[i] = table.Row{opt.Key, currentStr, defaultStr, opt.Source}
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(false),
		table.WithHeight(len(rows)+1),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(true)
	s.Selected = lipgloss.NewStyle()
	t.SetStyles(s)

	tableStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240"))

	fmt.Println(tableStyle.Render(t.View()))
	fmt.Println()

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
func determineSource(key, envVar string, defaultValue any) string {
	currentValue := viper.Get(key)

	if cmd := rootCmd; cmd != nil {
		if flag := cmd.PersistentFlags().Lookup(key); flag != nil && flag.Changed {
			return "flag"
		}
		for _, subCmd := range cmd.Commands() {
			if flag := subCmd.Flags().Lookup(key); flag != nil && flag.Changed {
				return "flag"
			}
		}
	}

	if envVar != "" {
		if _, exists := os.LookupEnv(envVar); exists {
			return "env"
		}
	}

	if len(loadedConfigFiles) > 0 && viper.InConfig(key) {
		// Only consider it from config if it's different from default
		if !format.ValuesEqual(currentValue, defaultValue) {
			return "config"
		}
	}

	return "default"
}

