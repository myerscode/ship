package cmd

import (
	"os"
	"path/filepath"

	"ship/internal/git"
	"ship/internal/services"
	"ship/internal/support/logger"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// changelogCmd represents the changelog command
var changelogCmd = &cobra.Command{
	Use:   "changelog",
	Short: "Generate or update CHANGELOG.md based on conventional commits",
	Long: `Generate or update CHANGELOG.md using conventional commit messages.
Follows the Keep a Changelog format (https://keepachangelog.com).

The changelog includes these categories:
- Added - New features (feat: commits)
- Changed - Changes in existing functionality (breaking changes, perf: commits, refactor: commits)
- Deprecated - Soon-to-be removed features
- Removed - Now removed features  
- Fixed - Bug fixes (fix: commits)
- Security - Security improvements (security: commits)

Behavior:
- If CHANGELOG.md doesn't exist, creates a new one with all existing tags
- If CHANGELOG.md exists, adds an entry for the latest tag (between last two tags)
- Only includes user-facing changes (skips docs, test, chore, ci, build, etc.)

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
	Run: runChangelog,
}

func init() {
	rootCmd.AddCommand(changelogCmd)

	// Define flags specific to the changelog command
	changelogCmd.Flags().Bool("regenerate", false, "regenerate the entire changelog from all tags")
	changelogCmd.Flags().StringP("output", "o", "CHANGELOG.md", "output file for the changelog")
	changelogCmd.Flags().Bool("commit", false, "automatically commit the changelog file to git")

	// Bind flags to viper for config file and env var support
	viper.BindPFlag("regenerate", changelogCmd.Flags().Lookup("regenerate"))
	viper.BindPFlag("output", changelogCmd.Flags().Lookup("output"))
	viper.BindPFlag("commit", changelogCmd.Flags().Lookup("commit"))

	// Set defaults
	viper.SetDefault("regenerate", false)
	viper.SetDefault("output", "CHANGELOG.md")
	viper.SetDefault("commit", false)

	// Git commit configuration defaults
	defaultGitConfig := services.GetDefaultCommitConfig()
	viper.SetDefault("git-commit-user-name", defaultGitConfig.UserName)
	viper.SetDefault("git-commit-user-email", defaultGitConfig.UserEmail)
	viper.SetDefault("git-commit-message", defaultGitConfig.Message)
}

func runChangelog(cmd *cobra.Command, args []string) {
	// Get configuration
	config := services.GetChangelogConfig()

	// Validate directory
	if err := config.ValidateDirectory(); err != nil {
		logger.Error("Invalid directory", "error", err)
		os.Exit(1)
	}

	logger.Info("Starting changelog generation", "directory", config.Directory, "output", config.Output, "dry-run", config.DryRun, "commit", config.Commit)

	// Initialize services
	gitSvc := git.NewService(git.Config{
		Path:       config.Directory,
		SigningKey: config.SigningKey,
	})
	changelogService := services.NewChangelogService(gitSvc)
	confirmationService := services.NewConfirmationService()

	// Check if we have any tags
	tags, err := gitSvc.GetAllTags()
	if err != nil {
		logger.Error("Failed to get repository tags", "error", err)
		os.Exit(1)
	}

	if len(tags) == 0 {
		logger.Error("No tags found in repository. Create some tags first using 'shipit bump'")
		os.Exit(1)
	}

	// Determine output file path
	outputPath := filepath.Join(config.Directory, config.Output)

	// Determine what operation to perform
	operation, err := changelogService.DetermineOperation(outputPath, config.Regenerate)
	if err != nil {
		logger.Error("Failed to determine changelog operation", "error", err)
		os.Exit(1)
	}

	// Handle special case for update operations
	if operation.Type == "update" && len(tags) < 2 {
		logger.Warn("Need at least 2 tags to update changelog. Use --regenerate to create full changelog.")
		return
	}

	// Show preview for dry-run
	if config.DryRun {
		content, err := changelogService.GeneratePreview(operation)
		if err != nil {
			logger.Error("Failed to generate preview", "error", err)
			os.Exit(1)
		}

		confirmationService.LogDryRunPreview(content)
		logger.Success("Dry run complete - no files written")
		return
	}

	// Confirm before writing
	if !confirmationService.ConfirmChangelogAction(operation.Type, outputPath, operation.VersionCount, config.AutoApprove) {
		logger.Info("Changelog generation cancelled by user")
		return
	}

	// Execute the changelog operation
	if err := changelogService.ExecuteOperation(operation); err != nil {
		logger.Error("Failed to execute changelog operation", "error", err)
		os.Exit(1)
	}

	// Commit the changelog file if requested
	if config.Commit {
		logger.Info("Committing changelog to git", "file", config.Output)
		if err := gitSvc.CommitFile(config.Output, config.GitUserName, config.GitUserEmail, config.GitCommitMessage); err != nil {
			logger.Error("Failed to commit changelog", "error", err)
			os.Exit(1)
		}
		logger.Success("Changelog committed successfully")
	}
}
