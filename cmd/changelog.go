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

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// changelogCmd represents the changelog command
var changelogCmd = &cobra.Command{
	Use:   "changelog",
	Short: "Generate or update CHANGELOG.md based on conventional commits",
	Long: `Generate or update CHANGELOG.md using conventional commit messages.

Commits are grouped into sections based on their conventional commit type.
The default mapping can be customised via changelog-types and exclude-types
in .ship.yaml. See 'ship env' for the current resolved configuration.

Behavior:
- If CHANGELOG.md doesn't exist, creates a new one with all existing tags
- If CHANGELOG.md exists, adds an entry for the latest tag (between last two tags)
- Commit types not in the mapping are excluded from the changelog

Examples:
  # Generate or update changelog
  ship changelog

  # Preview what would be generated without writing
  ship changelog --dry-run

  # Generate changelog for a different repository
  ship changelog --directory /path/to/repo

  # Force regeneration of entire changelog
  ship changelog --regenerate

  # Specify custom changelog file location
  ship changelog --output HISTORY.md

Configuration via environment variables:
  SHIP_OUTPUT=HISTORY.md      # Custom changelog filename
  SHIP_REGENERATE=true        # Force full regeneration
  SHIP_DRY_RUN=true          # Preview without writing
  SHIP_AUTO_APPROVE=true     # Skip confirmation prompts
  SHIP_COMMIT=true           # Automatically commit changelog to git
  SHIP_SIGNING_KEY=ABCD1234  # GPG key ID for signing commits
  
Git commit configuration:
  SHIP_GIT_COMMIT_USER_NAME="Bot Name"           # Git commit author name
  SHIP_GIT_COMMIT_USER_EMAIL="bot@example.com"  # Git commit author email
  SHIP_GIT_COMMIT_MESSAGE="Custom message"      # Git commit message`,
	RunE: runChangelog,
}

func init() {
	rootCmd.AddCommand(changelogCmd)

	// Define flags specific to the changelog command
	changelogCmd.Flags().Bool("regenerate", false, "regenerate the entire changelog from all tags")
	changelogCmd.Flags().Bool("reformat", false, "reformat existing changelog through the active template")
	changelogCmd.Flags().Bool("validate", false, "validate structural correctness of the changelog")
	changelogCmd.Flags().StringP("output", "o", "CHANGELOG.md", "output file for the changelog")
	changelogCmd.Flags().Bool("commit", false, "automatically commit the changelog file to git")
	changelogCmd.Flags().String("template", "", "path to custom Go template file for changelog rendering")

	// Bind flags to viper for config file and env var support
	mustBindFlag("regenerate", changelogCmd.Flags().Lookup("regenerate"))
	mustBindFlag("reformat", changelogCmd.Flags().Lookup("reformat"))
	mustBindFlag("validate", changelogCmd.Flags().Lookup("validate"))
	mustBindFlag("output", changelogCmd.Flags().Lookup("output"))
	mustBindFlag("commit", changelogCmd.Flags().Lookup("commit"))
	mustBindFlag("changelog-template", changelogCmd.Flags().Lookup("template"))

	// Set defaults
	viper.SetDefault("regenerate", false)
	viper.SetDefault("reformat", false)
	viper.SetDefault("validate", false)
	viper.SetDefault("output", "CHANGELOG.md")
	viper.SetDefault("commit", false)
	viper.SetDefault("changelog-template", "")

	// Changelog configuration defaults
	viper.SetDefault("changelog-date-format", "January 2, 2006")
	viper.SetDefault("changelog-header", "")
	viper.SetDefault("repository-url", "")

	// Git commit configuration defaults
	defaultGitConfig := config.GetDefaultCommitConfig()
	viper.SetDefault("git-commit-user-name", defaultGitConfig.UserName)
	viper.SetDefault("git-commit-user-email", defaultGitConfig.UserEmail)
	viper.SetDefault("git-commit-message", defaultGitConfig.Message)
}

func runChangelog(cmd *cobra.Command, args []string) error {
	// Get configuration
	cfg := config.GetChangelogConfig()

	// Validate directory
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

	// Handle reformat mode (mutually exclusive with generate/update)
	if cfg.Reformat {
		outputPath := filepath.Join(cfg.Directory, cfg.Output)
		changelogService := services.NewChangelogService(nil, config.ChangelogTypes())

		result, err := changelogService.Reformat(outputPath, tmpl)
		if err != nil {
			return fmt.Errorf("failed to reformat changelog: %w", err)
		}

		if cfg.DryRun {
			services.LogDryRunPreview(result)
			logger.Success("Dry run complete - no files written")
			return nil
		}

		if !services.ConfirmChangelogAction("reformat", outputPath, 0, cfg.AutoApprove) {
			logger.Info("Reformat cancelled by user")
			return nil
		}

		if err := fsutil.WriteFile(outputPath, []byte(result)); err != nil {
			return fmt.Errorf("failed to write reformatted changelog: %w", err)
		}

		logger.Success("Changelog reformatted successfully", "file", outputPath)
		return nil
	}

	// Handle validate mode (mutually exclusive with generate/update and reformat)
	if cfg.Validate {
		outputPath := filepath.Join(cfg.Directory, cfg.Output)

		// Read and parse the changelog
		content, err := os.ReadFile(outputPath)
		if err != nil {
			return fmt.Errorf("failed to read changelog: %w", err)
		}
		parsed, err := changelog.Parse(string(content))
		if err != nil {
			return fmt.Errorf("failed to parse changelog: %w", err)
		}

		// Get git tags for cross-reference (optional — don't fail if git not available)
		gitSvc := git.NewService(git.Config{Path: cfg.Directory, SigningKey: cfg.SigningKey})
		tags, _ := gitSvc.GetAllTags() // Ignore error — validate works without tags

		// Run validation
		var result *changelog.ValidationResult
		if len(tags) > 0 {
			result = changelog.ValidateWithTags(parsed, tags)
		} else {
			result = changelog.Validate(parsed)
		}

		// Output summary
		printValidationResult(result)

		if result.HasIssues() {
			return fmt.Errorf("%d issue(s) found", len(result.Issues))
		}
		return nil
	}

	// Initialize services
	gitSvc := git.NewService(git.Config{
		Path:       cfg.Directory,
		SigningKey: cfg.SigningKey,
	})
	changelogService := services.NewChangelogService(gitSvc, config.ChangelogTypes())

	// Check if we have any tags
	tags, err := gitSvc.GetAllTags()
	if err != nil {
		return fmt.Errorf("failed to get repository tags: %w", err)
	}

	if len(tags) == 0 {
		return fmt.Errorf("no tags found in repository — create some tags first using 'ship bump'")
	}

	// Determine output file path
	outputPath := filepath.Join(cfg.Directory, cfg.Output)

	// Determine what operation to perform
	operation, err := changelogService.DetermineOperation(outputPath, cfg.Regenerate)
	if err != nil {
		return fmt.Errorf("failed to determine changelog operation: %w", err)
	}

	// Handle special case for update operations
	if operation.Type == "update" && len(tags) < 2 {
		logger.Warn("Need at least 2 tags to update changelog. Use --regenerate to create full changelog.")
		return nil
	}

	// Show preview for dry-run
	if cfg.DryRun {
		content, err := changelogService.GeneratePreview(operation, nil, tmpl)
		if err != nil {
			return fmt.Errorf("failed to generate preview: %w", err)
		}

		services.LogDryRunPreview(content)
		logger.Success("Dry run complete - no files written")
		return nil
	}

	// Confirm before writing
	if !services.ConfirmChangelogAction(operation.Type, outputPath, operation.VersionCount, cfg.AutoApprove) {
		logger.Info("Changelog generation cancelled by user")
		return nil
	}

	// Execute the changelog operation
	if err := changelogService.ExecuteOperation(operation, nil, tmpl); err != nil {
		return fmt.Errorf("failed to execute changelog operation: %w", err)
	}

	// Commit the changelog file if requested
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


