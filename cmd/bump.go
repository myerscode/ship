package cmd

import (
	"fmt"
	"os"

	"shipit/internal/git"
	"shipit/internal/support/logger"
	"shipit/internal/support/prompt"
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
	// Get configuration values
	dryRun := viper.GetBool("dry-run")
	push := viper.GetBool("push")
	forceBump := viper.GetBool("force-bump")
	bumpType := viper.GetString("type")
	directory := viper.GetString("directory")
	autoApprove := viper.GetBool("auto-approve")

	logger.Info("Starting version bump analysis", "directory", directory, "dry-run", dryRun)

	// Initialize git repository
	repo := git.NewRepository(directory)

	// Check if repository is clean (unless dry-run)
	if !dryRun {
		clean, err := repo.IsClean()
		if err != nil {
			logger.Error("Failed to check repository status", "error", err)
			os.Exit(1)
		}
		if !clean {
			logger.Error("Repository has uncommitted changes. Please commit or stash changes before bumping version.")
			os.Exit(1)
		}
	}

	// Get current version
	currentVersion, err := repo.GetLatestTag()
	if err != nil {
		logger.Warn("No existing version tags found, starting from v0.0.0", "error", err)
		currentVersion = version.New(0, 0, 0)
	} else {
		logger.Info("Current version", "version", currentVersion.StringWithPrefix())
	}

	// Determine new version
	var newVersion *version.Version
	if forceBump {
		newVersion = calculateForcedBump(currentVersion, bumpType)
	} else {
		// Analyze commits to determine bump type
		newVersion = calculateAutomaticBump(repo, currentVersion)
	}

	if newVersion == nil {
		logger.Error("Failed to determine new version")
		os.Exit(1)
	}

	// Show the planned change
	logger.Info("Version bump planned",
		"from", currentVersion.StringWithPrefix(),
		"to", newVersion.StringWithPrefix())

	if dryRun {
		logger.Success("Dry run complete - no changes made")
		return
	}

	// Confirm the action before proceeding
	tagName := newVersion.StringWithPrefix()
	var confirmDetails []string
	confirmDetails = append(confirmDetails, fmt.Sprintf("Create tag: %s", tagName))
	if push {
		confirmDetails = append(confirmDetails, "Push tag to remote repository")
	}

	if !prompt.ConfirmWithDetails("Ready to bump version", confirmDetails, autoApprove) {
		logger.Info("Version bump cancelled by user")
		return
	}

	// Create the new tag
	tagMessage := fmt.Sprintf("Release %s", tagName)

	logger.Info("Creating tag", "tag", tagName)
	if err := repo.CreateTag(tagName, tagMessage); err != nil {
		logger.Error("Failed to create tag", "tag", tagName, "error", err)
		os.Exit(1)
	}

	logger.Success("Tag created successfully", "tag", tagName)

	// Push tag if requested
	if push {
		logger.Info("Pushing tag to remote", "tag", tagName)
		if err := repo.PushTag(tagName); err != nil {
			logger.Error("Failed to push tag", "tag", tagName, "error", err)
			os.Exit(1)
		}
		logger.Success("Tag pushed successfully", "tag", tagName)
	}
}

func calculateForcedBump(currentVersion *version.Version, bumpType string) *version.Version {
	logger.Debug("Using forced bump type", "type", bumpType)

	switch bumpType {
	case "major":
		return currentVersion.Bump(version.BumpMajor)
	case "minor":
		return currentVersion.Bump(version.BumpMinor)
	case "patch":
		return currentVersion.Bump(version.BumpPatch)
	default:
		logger.Error("Invalid bump type. Must be one of: major, minor, patch", "provided", bumpType)
		return nil
	}
}

func calculateAutomaticBump(repo *git.Repository, currentVersion *version.Version) *version.Version {
	logger.Debug("Analyzing commits for automatic bump type determination")

	// Get commits since last tag
	var commits []git.Commit
	var err error

	if currentVersion.Major == 0 && currentVersion.Minor == 0 && currentVersion.Patch == 0 {
		// No previous tags, get all commits
		commits, err = repo.GetCommitsSinceTag("")
	} else {
		// Get commits since last tag
		commits, err = repo.GetCommitsSinceTag(currentVersion.StringWithPrefix())
	}

	if err != nil {
		logger.Error("Failed to get commits", "error", err)
		return nil
	}

	if len(commits) == 0 {
		logger.Warn("No new commits found since last tag")
		return currentVersion
	}

	logger.Info("Analyzing commits", "count", len(commits))

	// Parse conventional commits
	var conventionalCommits []git.ConventionalCommit
	for _, commit := range commits {
		conventionalCommit := git.ParseConventionalCommit(commit)
		conventionalCommits = append(conventionalCommits, *conventionalCommit)

		logger.Debug("Parsed commit",
			"hash", commit.Hash[:8],
			"type", conventionalCommit.Type,
			"breaking", conventionalCommit.Breaking,
			"message", commit.Message)
	}

	// Determine bump type
	bumpType := git.DetermineBumpType(conventionalCommits)
	logger.Info("Determined bump type", "type", bumpType)

	return currentVersion.Bump(bumpType)
}
