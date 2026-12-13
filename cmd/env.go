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
	"github.com/spf13/pflag"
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

// configOnlyOptions are settings that have no flag, so they cannot be derived from one.
var configOnlyOptions = []ConfigOption{
	{Key: "git-commit-user-name", DefaultValue: ""},
	{Key: "git-commit-user-email", DefaultValue: ""},
	{Key: "git-commit-message", DefaultValue: config.DefaultCommitMessage},
	{Key: "changelog-date-format", DefaultValue: "January 2, 2006"},
	{Key: "changelog-header", DefaultValue: ""},
	{Key: "repository-url", DefaultValue: ""},
}

// defaultOverrides are viper defaults that differ from the flag's own default.
var defaultOverrides = map[string]any{"type": "patch"}

// collectOptions lists every option: all flags of the root and its commands,
// plus the config-only settings. flags maps each key to the flags feeding it.
func collectOptions() ([]ConfigOption, map[string][]*pflag.Flag) {
	flags := map[string][]*pflag.Flag{}
	var options []ConfigOption

	add := func(f *pflag.Flag) {
		if f.Name == "help" || f.Name == "config" || f.Name == "version" {
			return
		}
		key := flagKey(f.Name)
		if _, seen := flags[key]; !seen {
			var def any = f.DefValue
			if f.Value.Type() == "bool" {
				def = f.DefValue == "true"
			}
			if o, ok := defaultOverrides[key]; ok {
				def = o
			}
			options = append(options, ConfigOption{Key: key, DefaultValue: def})
		}
		flags[key] = append(flags[key], f)
	}

	rootCmd.PersistentFlags().VisitAll(add)
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		for _, sub := range c.Commands() {
			sub.LocalFlags().VisitAll(add)
			walk(sub)
		}
	}
	walk(rootCmd)

	return append(options, configOnlyOptions...), flags
}

func runEnv(cmd *cobra.Command, args []string) {
	options, flags := collectOptions()

	commit := config.ResolveCommitConfig(viper.GetString("directory"))
	resolved := map[string]string{
		"git-commit-user-name":  commit.UserName,
		"git-commit-user-email": commit.UserEmail,
		"git-commit-message":    commit.Message,
	}

	for i := range options {
		opt := &options[i]
		opt.EnvVar = config.EnvVarName(opt.Key)
		opt.CurrentValue = viper.Get(opt.Key)
		if v, ok := resolved[opt.Key]; ok {
			opt.CurrentValue = v
		}
		if opt.CurrentValue == nil {
			opt.CurrentValue = opt.DefaultValue
		}
		opt.Source = determineSource(opt.Key, opt.EnvVar, flags[opt.Key])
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

// determineSource figures out where a configuration value came from.
func determineSource(key, envVar string, flags []*pflag.Flag) string {
	for _, f := range flags {
		if f.Changed {
			return "flag"
		}
	}

	if _, exists := os.LookupEnv(envVar); exists {
		return "env"
	}

	if viper.InConfig(key) {
		return "config"
	}

	return "default"
}
