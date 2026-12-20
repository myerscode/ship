package cmd

import (
	"fmt"
	"strings"

	"github.com/myerscode/ship/internal/changelog"
	"github.com/myerscode/ship/internal/services"
	"github.com/myerscode/ship/internal/support/config"
	"github.com/myerscode/ship/internal/support/validate"

	"github.com/spf13/cobra"
)

var changelogShowCmd = &cobra.Command{
	Use:   "show [version | from..to]",
	Short: "Query and display changelog entries",
	Long: `Display changelog entries without modifying the file.
Accepts a version, a range (from..to), or --latest.`,
	Example: `  ship changelog show 1.2.0
  ship changelog show --latest --format json
  ship changelog show 1.0.0..2.0.0`,
	Args: cobra.MaximumNArgs(1),
	RunE: runChangelogShow,
}

func init() {
	changelogCmd.AddCommand(changelogShowCmd)

	changelogShowCmd.Flags().Bool("latest", false, "show the most recent changelog entry")
	changelogShowCmd.Flags().String("format", "markdown", "output format: markdown or json")
}

func runChangelogShow(cmd *cobra.Command, args []string) error {
	cfg := config.GetChangelogConfig()

	if err := cfg.ValidateDirectory(); err != nil {
		return fmt.Errorf("invalid directory: %w", err)
	}

	// Mode flags are CLI-only: a config file or env var must not switch the query.
	latest, _ := cmd.Flags().GetBool("latest")
	format, _ := cmd.Flags().GetString("format")
	outputPath, _, err := validate.OutputPath(cfg.Directory, cfg.Output)
	if err != nil {
		return err
	}

	tmpl, err := changelog.LoadTemplate(resolveTemplatePath(cfg.Directory, cfg.Template))
	if err != nil {
		return fmt.Errorf("failed to load template: %w", err)
	}

	changelogService := services.NewChangelogService(nil, config.ChangelogTypes())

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
		out, err := changelog.FormatQueryOutput(entry, nil, format, tmpl)
		if err != nil {
			return err
		}
		output = out
	} else {
		arg := args[0]

		if from, to, err := validate.DiffRange(arg); err == nil {
			entries, err := changelogService.FindRange(outputPath, from, to)
			if err != nil {
				return err
			}
			out, err := changelog.FormatQueryOutput(nil, entries, format, tmpl)
			if err != nil {
				return err
			}
			output = out
		} else {
			entry, err := changelogService.FindVersion(outputPath, arg)
			if err != nil {
				return err
			}
			out, err := changelog.FormatQueryOutput(entry, nil, format, tmpl)
			if err != nil {
				return err
			}
			output = out
		}
	}

	if !strings.HasSuffix(output, "\n") {
		output += "\n" // JSON output has no trailing newline; markdown already ends with one
	}
	fmt.Print(output)
	return nil
}
