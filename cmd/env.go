package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/myerscode/ship/internal/support/config"
	"github.com/myerscode/ship/internal/support/format"
	shipversion "github.com/myerscode/ship/internal/version"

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
}

// configOnlyDefaults are the defaults of settings that have no flag, so they cannot be read from one.
var configOnlyDefaults = map[string]any{
	"git-commit-user-name":  "",
	"git-commit-user-email": "",
	"git-commit-message":    config.DefaultCommitMessage,
	"changelog-date-format": config.DefaultDateFormat,
	"changelog-header":      "",
	"repository-url":        "",
	"changelog-types":       map[string]string{},
	"exclude-types":         []string{},
	"bump-major-types":      config.DefaultBumpMajor,
	"bump-minor-types":      config.DefaultBumpMinor,
	"bump-patch-types":      config.DefaultBumpPatch,
}

// defaultOverrides are viper defaults that differ from the flag's own default.
var defaultOverrides = map[string]any{"type": shipversion.BumpPatch}

// collectOptions lists every config key (see configKeys). flags maps each viper
// key to the flags feeding it, including flags that are not config keys.
func collectOptions() ([]ConfigOption, map[string][]*pflag.Flag) {
	flags := map[string][]*pflag.Flag{}
	add := func(f *pflag.Flag) {
		if f.Name == "help" || f.Name == "config" || f.Name == "version" {
			return
		}
		key := flagKey(f.Name)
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

	options := make([]ConfigOption, 0, len(configKeys))
	for _, key := range configKeys {
		var def any = ""
		if d, ok := configOnlyDefaults[key]; ok {
			def = d
		} else if fl := flags[key]; len(fl) > 0 {
			def = fl[0].DefValue
			if fl[0].Value.Type() == "bool" {
				def = fl[0].DefValue == "true"
			}
		}
		if o, ok := defaultOverrides[key]; ok {
			def = o
		}
		options = append(options, ConfigOption{Key: key, DefaultValue: def})
	}
	return options, flags
}

func runEnv(cmd *cobra.Command, args []string) {
	options, flags := collectOptions()

	gitName, gitEmail := config.GitIdentity(viper.GetString("directory")) // read once, reused below
	commit := config.ResolveCommitConfigWith(gitName, gitEmail)
	gitValues := map[string]string{"git-commit-user-name": gitName, "git-commit-user-email": gitEmail}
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
		if opt.CurrentValue == nil {
			opt.CurrentValue = opt.DefaultValue
		}
		opt.Source = determineSource(opt.Key, config.EnvVarName(opt.Key), flags[opt.Key])
		if gitValues[opt.Key] != "" && opt.Source == "default" {
			opt.Source = "git"
		}
	}

	sort.Slice(options, func(i, j int) bool {
		return options[i].Key < options[j].Key
	})

	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86"))

	fmt.Println(headerStyle.Render("Ship Configuration Environment"))
	fmt.Println()

	if configErr != nil {
		errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
		fmt.Println(errStyle.Render("✗ Config file error (showing the values that could be read): ") + configErr.Error())
		fmt.Println()
	}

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
		fmt.Printf("    - %s\n", filepath.Join(home, configFileName))
		fmt.Println("    - " + filepath.Join(".", configFileName))
		if p := directoryProjectConfig(requestedDirectory()); p != "" {
			fmt.Println("    - " + p)
		}
	}
	fmt.Println()

	rows := make([]table.Row, len(options))
	for i, opt := range options {
		currentStr := singleLine(format.Value(opt.CurrentValue))
		if (slices.Contains(boolConfigKeys, opt.Key) && invalidBool(opt.Key)) || validateConfigTypesFor(opt.Key) {
			currentStr += " (invalid)"
		}
		rows[i] = table.Row{opt.Key, currentStr, singleLine(format.Value(opt.DefaultValue)), opt.Source}
	}

	// Size each column from its content: a value cut short cannot be checked, which is the
	// point of this command.
	titles := []string{"Option", "Current Value", "Default", "Source"}
	columns := make([]table.Column, len(titles))
	for c, title := range titles {
		width := lipgloss.Width(title)
		for _, row := range rows {
			width = max(width, lipgloss.Width(row[c]))
		}
		columns[c] = table.Column{Title: title, Width: width}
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
  git     - Taken from the repository's git config (user.name/user.email)
  default - Using default value (lowest priority)`

	fmt.Println(legendStyle.Render(legend))
	fmt.Println()
}

// singleLine keeps a multi-line value (a header or template string) on one table row.
func singleLine(s string) string {
	return strings.NewReplacer("\r", `\r`, "\n", `\n`).Replace(s)
}

// determineSource figures out where a configuration value came from.
func determineSource(key, envVar string, flags []*pflag.Flag) string {
	for _, f := range flags {
		if f.Changed {
			return "flag"
		}
	}

	// viper ignores an empty variable, so it does not count as set.
	if v, exists := os.LookupEnv(envVar); exists && v != "" {
		return "env"
	}

	if viper.InConfig(key) {
		return "config"
	}

	return "default"
}
