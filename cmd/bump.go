package cmd

import (
	"os"

	"ship/internal/git"
	"ship/internal/services"
	"ship/internal/support/logger"
	"ship/internal/version"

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
  ship bump --dry-run

  # Bump version and create tag locally
  ship bump

  # Bump version, create tag, and push to remote
  ship bump --push

  # Force a version bump regardless of commits (defaults to patch)
  ship bump --force-bump
  
  # Force a specific bump type
  ship bump --force-bump --type major
  ship bump --force-bump --type minor  
  ship bump --force-bump --type patch

  # Force a specific version number
  ship bump --force-bump --bump-version 2025.1.0
  ship bump --force-bump --bump-version 2.0.0

Configuration via environment variables:
  SHIP_PUSH=true               # Auto-push tags to remote
  SHIP_DRY_RUN=true            # Show what would happen without making changes
  SHIP_AUTO_APPROVE=true       # Skip confirmation prompts
  SHIP_FORCE_BUMP=true         # Force version bump regardless of commits
  SHIP_TYPE=major              # Specify bump type when forcing
  SHIP_BUMP_VERSION=2025.1.0   # Specify exact version when forcing
  SHIP_SIGNING_KEY=ABCD1234    # GPG key ID for signing commits and tags`,
	Run: runBump,
}

func init() {
	rootCmd.AddCommand(bumpCmd)

	// Define flags specific to the bump command
	bumpCmd.Flags().Bool("push", false, "push the new tag to remote repository after creating it")
	bumpCmd.Flags().Bool("force-bump", false, "force a version bump regardless of conventional commits")
	bumpCmd.Flags().StringP("type", "t", "", "specify bump type when using --force-bump (major, minor, patch)")
	bumpCmd.Flags().String("bump-version", "", "specify exact version when using --force-bump (e.g., 2025.1.0)")

	// Bind flags to viper for config file and env var support
	viper.BindPFlag("push", bumpCmd.Flags().Lookup("push"))
	viper.BindPFlag("force-bump", bumpCmd.Flags().Lookup("force-bump"))
	viper.BindPFlag("type", bumpCmd.Flags().Lookup("type"))
	viper.BindPFlag("bump-version", bumpCmd.Flags().Lookup("bump-version"))

	// Set defaults
	viper.SetDefault("push", false)
	viper.SetDefault("force-bump", false)
	viper.SetDefault("type", version.BumpPatch)
	viper.SetDefault("bump-version", "")
}

func runBump(cmd *cobra.Command, args []string) {
	// Get configuration
	config := services.GetBumpConfig()

	// Validate directory
	if err := config.ValidateDirectory(); err != nil {
		logger.Error("Invalid directory", "error", err)
		os.Exit(1)
	}

	logger.Debug("Starting version bump analysis", "directory", config.Directory, "dry-run", config.DryRun)

	// Initialize services
	gitSvc := git.NewService(git.Config{
		Path:       config.Directory,
		SigningKey: config.SigningKey,
	})
	versionService := services.NewVersionService(gitSvc)
	confirmationService := services.NewConfirmationService()

	// Check if repository is clean (unless dry-run)
	if !config.DryRun {
		if err := gitSvc.ValidateClean(); err != nil {
			logger.Error("Repository validation failed", "error", err)
			os.Exit(1)
		}
	}

	// Get current version
	currentVersion, err := gitSvc.GetCurrentVersion()
	if err != nil {
		logger.Error("Failed to get current version", "error", err)
		os.Exit(1)
	}

	// Determine new version
	newVersion := versionService.CalculateNewVersion(currentVersion, config.ForceBump, config.BumpType, config.CustomVersion)
	if newVersion == nil {
		// logger.Error("Failed to determine new version")
		os.Exit(1)
	}

	// Show the planned change
	logger.Info("Version bump planned",
		"from", currentVersion.VersionString(),
		"to", newVersion.VersionString())

	// Handle dry-run
	if confirmationService.HandleDryRun(config.DryRun, "Dry run complete - no changes made") {
		return
	}

	// Confirm the action before proceeding
	tagName := newVersion.StringWithPrefix() // keep prefix for creation
	if !confirmationService.ConfirmBumpAction(tagName, config.Push, config.AutoApprove) {
		logger.Debug("Version bump cancelled by user")
		return
	}

	// Create the tag
	logger.Debug("Creating tag", "tag", tagName)
	if err := gitSvc.CreateVersionTag(newVersion); err != nil {
		logger.Error("Failed to create tag", "tag", tagName, "error", err)
		os.Exit(1)
	}

	logger.Success("Tag created successfully", "tag", tagName)

	// Push the tag if requested
	if config.Push {
		logger.Debug("Pushing tag to remote", "tag", tagName)
		if err := gitSvc.PushVersionTag(newVersion); err != nil {
			logger.Error("Failed to push tag", "tag", tagName, "error", err)
			os.Exit(1)
		}
		logger.Success("Tag pushed successfully", "tag", tagName)
	}
}
