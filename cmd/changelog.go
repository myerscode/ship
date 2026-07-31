package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"ship/internal/changelog"
	"ship/internal/git"
	"ship/internal/services"
	"ship/internal/support/config"
	"ship/internal/support/fsutil"
	"ship/internal/support/logger"
	"ship/internal/support/prompt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var changelogCmd = &cobra.Command{
	Use:   "changelog",
	Short: "Generate or update CHANGELOG.md based on conventional commits",
	Long: `Generate or update a changelog following Keep a Changelog format.

Creates a new changelog if none exists, or adds an entry for the latest tag
to an existing one. Use --regenerate to rebuild from scratch, --reformat to
re-render through a template, or --validate to check structural correctness.

Commit type mapping is configurable via changelog-types in .ship.yaml.`,
	Example: `  ship changelog --dry-run
  ship changelog --regenerate
  ship changelog --reformat --template custom.tmpl
  ship changelog --validate
  ship changelog --commit --auto-approve`,
	RunE: runChangelog,
}

func init() {
	rootCmd.AddCommand(changelogCmd)

	changelogCmd.Flags().Bool("regenerate", false, "regenerate the entire changelog from all tags")
	changelogCmd.Flags().Bool("reformat", false, "reformat existing changelog through the active template")
	changelogCmd.Flags().Bool("validate", false, "validate structural correctness of the changelog")
	changelogCmd.Flags().StringP("output", "o", "CHANGELOG.md", "output file for the changelog")
	changelogCmd.Flags().Bool("commit", false, "automatically commit the changelog file to git")
	changelogCmd.Flags().String("template", "", "path to custom Go template file for changelog rendering")

	mustBindFlag("regenerate", changelogCmd.Flags().Lookup("regenerate"))
	mustBindFlag("reformat", changelogCmd.Flags().Lookup("reformat"))
	mustBindFlag("validate", changelogCmd.Flags().Lookup("validate"))
	mustBindFlag("output", changelogCmd.Flags().Lookup("output"))
	mustBindFlag("commit", changelogCmd.Flags().Lookup("commit"))
	mustBindFlag("changelog-template", changelogCmd.Flags().Lookup("template"))

	viper.SetDefault("regenerate", false)
	viper.SetDefault("reformat", false)
	viper.SetDefault("validate", false)
	viper.SetDefault("output", "CHANGELOG.md")
	viper.SetDefault("commit", false)
	viper.SetDefault("changelog-template", "")

	viper.SetDefault("changelog-date-format", "January 2, 2006")
	viper.SetDefault("changelog-header", "")
	viper.SetDefault("repository-url", "")

	defaultGitConfig := config.GetDefaultCommitConfig()
	viper.SetDefault("git-commit-user-name", defaultGitConfig.UserName)
	viper.SetDefault("git-commit-user-email", defaultGitConfig.UserEmail)
	viper.SetDefault("git-commit-message", defaultGitConfig.Message)
}

func runChangelog(cmd *cobra.Command, args []string) error {
	cfg := config.GetChangelogConfig()

	if err := cfg.ValidateDirectory(); err != nil {
		return fmt.Errorf("invalid directory: %w", err)
	}

	// Load template (uses default if cfg.Template is empty)
	tmpl, err := changelog.LoadTemplate(cfg.Template)
	if err != nil {
		return fmt.Errorf("failed to load template: %w", err)
	}

	logger.Info("Starting changelog generation", "directory", cfg.Directory, "output", cfg.Output, "dry-run", cfg.DryRun, "commit", cfg.Commit)

	// Enforce mutual exclusivity between reformat and validate
	if cfg.Reformat && cfg.Validate {
		return fmt.Errorf("--reformat and --validate are mutually exclusive")
	}

	if cfg.Reformat {
		outputPath := filepath.Join(cfg.Directory, cfg.Output)
		changelogService := services.NewChangelogService(nil, config.ChangelogTypes())

		result, err := changelogService.Reformat(outputPath, tmpl)
		if err != nil {
			return fmt.Errorf("failed to reformat changelog: %w", err)
		}

		if cfg.DryRun {
			logger.Info("Dry run - showing generated content:")
			logger.Print(result)
			logger.Success("Dry run complete - no files written")
			return nil
		}

		if !prompt.ConfirmWithDetails("Ready to update changelog", []string{fmt.Sprintf("reformat %s", outputPath), "Re-render through active template"}, cfg.AutoApprove) {
			logger.Info("Reformat cancelled by user")
			return nil
		}

		if err := fsutil.WriteFile(outputPath, []byte(result)); err != nil {
			return fmt.Errorf("failed to write reformatted changelog: %w", err)
		}

		logger.Success("Changelog reformatted successfully", "file", outputPath)
		return nil
	}

	if cfg.Validate {
		outputPath := filepath.Join(cfg.Directory, cfg.Output)

		content, err := os.ReadFile(outputPath)
		if err != nil {
			return fmt.Errorf("failed to read changelog: %w", err)
		}
		parsed, err := changelog.Parse(string(content))
		if err != nil {
			return fmt.Errorf("failed to parse changelog: %w", err)
		}

		gitSvc := git.NewService(git.Config{Path: cfg.Directory, SigningKey: cfg.SigningKey})
		tags, _ := gitSvc.GetAllTags()

		var result *changelog.ValidationResult
		if len(tags) > 0 {
			result = changelog.ValidateWithTags(parsed, tags)
		} else {
			result = changelog.Validate(parsed)
		}

		printValidationResult(result)

		if result.HasIssues() {
			return fmt.Errorf("%d issue(s) found", len(result.Issues))
		}
		return nil
	}

	gitSvc := git.NewService(git.Config{
		Path:       cfg.Directory,
		SigningKey: cfg.SigningKey,
	})
	changelogService := services.NewChangelogService(gitSvc, config.ChangelogTypes())

	tags, err := gitSvc.GetAllTags()
	if err != nil {
		return fmt.Errorf("failed to get repository tags: %w", err)
	}

	if len(tags) == 0 {
		return fmt.Errorf("no tags found in repository — create some tags first using 'ship bump'")
	}

	outputPath := filepath.Join(cfg.Directory, cfg.Output)

	operation, err := changelogService.DetermineOperation(outputPath, cfg.Regenerate)
	if err != nil {
		return fmt.Errorf("failed to determine changelog operation: %w", err)
	}

	if operation.Type == "update" && len(tags) < 2 {
		logger.Warn("Need at least 2 tags to update changelog. Use --regenerate to create full changelog.")
		return nil
	}

	if cfg.DryRun {
		content, err := changelogService.GeneratePreview(operation, nil, tmpl)
		if err != nil {
			return fmt.Errorf("failed to generate preview: %w", err)
		}

		logger.Info("Dry run - showing generated content:")
		logger.Print(content)
		logger.Success("Dry run complete - no files written")
		return nil
	}

	var changelogDetails []string
	changelogDetails = append(changelogDetails, fmt.Sprintf("%s %s", operation.Type, outputPath))
	switch operation.Type {
	case "update":
		changelogDetails = append(changelogDetails, "Add entry for latest version")
	default:
		changelogDetails = append(changelogDetails, fmt.Sprintf("Include %d version entries", operation.VersionCount))
	}
	if !prompt.ConfirmWithDetails("Ready to update changelog", changelogDetails, cfg.AutoApprove) {
		logger.Info("Changelog generation cancelled by user")
		return nil
	}

	if err := changelogService.ExecuteOperation(operation, nil, tmpl); err != nil {
		return fmt.Errorf("failed to execute changelog operation: %w", err)
	}

	if cfg.Commit {
		logger.Info("Committing changelog to git", "file", cfg.Output)
		if err := gitSvc.Commit(cfg.Output, cfg.GitUserName, cfg.GitUserEmail, cfg.GitCommitMessage); err != nil {
			return fmt.Errorf("failed to commit changelog: %w", err)
		}
		logger.Success("Changelog committed successfully")
	}

	return nil
}

func printValidationResult(result *changelog.ValidationResult) {
	logger.Info(fmt.Sprintf("✓ %d version entries found", result.EntryCount))

	for _, issue := range result.Issues {
		logger.Warn(fmt.Sprintf("✗ %s", issue.Message))
	}

	if !result.HasIssues() {
		logger.Success("No issues found")
	} else {
		logger.Warn(fmt.Sprintf("\n%d issue(s) found", len(result.Issues)))
	}
}


