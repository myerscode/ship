package cmd

import (
	"fmt"
	"path/filepath"

	"ship/internal/changelog"
	"ship/internal/services"
	"ship/internal/support/config"
	"ship/internal/support/validate"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// changelogShowCmd represents the "changelog show" subcommand
var changelogShowCmd = &cobra.Command{
	Use:   "show [version | from..to]",
	Short: "Query and display changelog entries",
	Long: `Display changelog entries without modifying the file.

Pass a version to show that specific entry, a range (from..to) to show
entries between two versions (inclusive), or --latest for the newest entry.

Examples:
  # Show a specific version
  ship changelog show 1.2.0

  # Show the latest entry
  ship changelog show --latest

  # Show a range of versions
  ship changelog show 1.0.0..2.0.0

  # Output as JSON (useful for scripting)
  ship changelog show --latest --format json

  # Read from a custom file
  ship changelog show 1.0.0 --output HISTORY.md`,
	Args: cobra.MaximumNArgs(1),
	RunE: runChangelogShow,
}

func init() {
	changelogCmd.AddCommand(changelogShowCmd)

	changelogShowCmd.Flags().Bool("latest", false, "show the most recent changelog entry")
	changelogShowCmd.Flags().String("format", "markdown", "output format: markdown or json")

	mustBindFlag("show-latest", changelogShowCmd.Flags().Lookup("latest"))
	mustBindFlag("show-format", changelogShowCmd.Flags().Lookup("format"))

	viper.SetDefault("show-latest", false)
	viper.SetDefault("show-format", "markdown")
}

func runChangelogShow(cmd *cobra.Command, args []string) error {
	cfg := config.GetChangelogConfig()

	if err := cfg.ValidateDirectory(); err != nil {
		return fmt.Errorf("invalid directory: %w", err)
	}

	latest := viper.GetBool("show-latest")
	format := viper.GetString("show-format")
	outputPath := filepath.Join(cfg.Directory, cfg.Output)

	changelogService := services.NewChangelogService(nil, config.ChangelogTypes())

	// Determine what to show
	hasArg := len(args) == 1

	if !hasArg && !latest {
		return fmt.Errorf("provide a version (e.g. '1.2.0'), a range (e.g. '1.0.0..2.0.0'), or use --latest")
	}

	if hasArg && latest {
		return fmt.Errorf("cannot use both a version argument and --latest")
	}

	var output string

	if latest {
		entry, err := changelogService.FindLatest(outputPath)
		if err != nil {
			return err
		}
		out, err := changelog.FormatQueryOutput(entry, nil, format)
		if err != nil {
			return err
		}
		output = out
	} else {
		arg := args[0]

		// Check if it's a range (contains "..")
		if from, to, err := validate.DiffRange(arg); err == nil {
			// It's a range
			entries, err := changelogService.FindRange(outputPath, from, to)
			if err != nil {
				return err
			}
			out, err := changelog.FormatQueryOutput(nil, entries, format)
			if err != nil {
				return err
			}
			output = out
		} else {
			// It's a single version
			entry, err := changelogService.FindVersion(outputPath, arg)
			if err != nil {
				return err
			}
			out, err := changelog.FormatQueryOutput(entry, nil, format)
			if err != nil {
				return err
			}
			output = out
		}
	}

	fmt.Print(output)
	return nil
}
