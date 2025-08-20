package cmd

import (
	"os"

	"shipit/internal/services"
	"shipit/internal/support/logger"
	"shipit/internal/version"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// bumpCmd represents the bump command
var bumpCmd = &cobra.Command{
	Use:   "bump",
	Short: "Bump the version tag based on conventional commits",
	Long: `Bump automatically increments the version tag based on conventional commit messages
since the last tag. It analyzes commit history to determine the appropriate version bump:

- Breaking changes (feat!, BREAKING CHANGE:) → Major version bump (1.0.0 → 2.0.0)
- Features (feat:) → Minor version bump (1.0.0 → 1.1.0)  
- Fixes (fix:, perf:) → Patch version bump (1.0.0 → 1.0.1)

Examples:
  # Analyze commits and show what version would be bumped to
  shipit bump --dry-run

  # Bump version and create tag locally
  shipit bump

  # Bump version, create tag, and push to remote
  shipit bump --push

  # Force a version bump regardless of commits (defaults to patch)
  shipit bump --force-bump
  
  # Force a specific bump type
  shipit bump --force-bump --type major
  shipit bump --force-bump --type minor  
  shipit bump --force-bump --type patch

Configuration via environment variables:
  SHIPIT_PUSH=true          # Auto-push tags to remote
  SHIPIT_DRY_RUN=true       # Show what would happen without making changes
  SHIPIT_AUTO_APPROVE=true  # Skip confirmation prompts
  SHIPIT_FORCE_BUMP=true    # Force version bump regardless of commits
  SHIPIT_TYPE=major         # Specify bump type when forcing`,
	Run: runBump,
}

func init() {
	rootCmd.AddCommand(bumpCmd)

	// Define flags specific to the bump command
	bumpCmd.Flags().Bool("push", false, "push the new tag to remote repository after creating it")
	bumpCmd.Flags().Bool("force-bump", false, "force a version bump regardless of conventional commits")
	bumpCmd.Flags().StringP("type", "t", "", "specify bump type when using --force-bump (major, minor, patch)")

	// Bind flags to viper for config file and env var support
	viper.BindPFlag("push", bumpCmd.Flags().Lookup("push"))
	viper.BindPFlag("force-bump", bumpCmd.Flags().Lookup("force-bump"))
	viper.BindPFlag("type", bumpCmd.Flags().Lookup("type"))

	// Set defaults
	viper.SetDefault("push", false)
	viper.SetDefault("force-bump", false)
	viper.SetDefault("type", version.BumpPatch)
}

func runBump(cmd *cobra.Command, args []string) {
	// Get configuration
	config := services.GetBumpConfig()

	logger.Info("Starting version bump analysis", "directory", config.Directory, "dry-run", config.DryRun)

	// Initialize services
	repoService := services.NewRepositoryService(config.Directory)
	versionService := services.NewVersionService(repoService.Repository())
	confirmationService := services.NewConfirmationService()

	// Check if repository is clean (unless dry-run)
	if !config.DryRun {
		if err := repoService.ValidateClean(); err != nil {
			logger.Error("Repository validation failed", "error", err)
			os.Exit(1)
		}
	}

	// Get current version
	currentVersion, err := repoService.GetCurrentVersion()
	if err != nil {
		logger.Error("Failed to get current version", "error", err)
		os.Exit(1)
	}

	// Determine new version
	newVersion := versionService.CalculateNewVersion(currentVersion, config.ForceBump, config.BumpType)
	if newVersion == nil {
		logger.Error("Failed to determine new version")
		os.Exit(1)
	}

	// Show the planned change
	logger.Info("Version bump planned",
		"from", currentVersion.StringWithPrefix(),
		"to", newVersion.StringWithPrefix())

	// Handle dry-run
	if confirmationService.HandleDryRun(config.DryRun, "Dry run complete - no changes made") {
		return
	}

	// Confirm the action before proceeding
	tagName := newVersion.StringWithPrefix()
	if !confirmationService.ConfirmBumpAction(tagName, config.Push, config.AutoApprove) {
		logger.Info("Version bump cancelled by user")
		return
	}

	// Create the tag
	logger.Info("Creating tag", "tag", tagName)
	if err := repoService.CreateTag(newVersion); err != nil {
		logger.Error("Failed to create tag", "tag", tagName, "error", err)
		os.Exit(1)
	}

	logger.Success("Tag created successfully", "tag", tagName)

	// Push the tag if requested
	if config.Push {
		logger.Info("Pushing tag to remote", "tag", tagName)
		if err := repoService.PushTag(newVersion); err != nil {
			logger.Error("Failed to push tag", "tag", tagName, "error", err)
			os.Exit(1)
		}
		logger.Success("Tag pushed successfully", "tag", tagName)
	}
}
