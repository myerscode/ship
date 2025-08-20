package cmd

import (
	"fmt"
	"strings"

	"shipit/internal/release"
	"shipit/internal/support/logger"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// releaseCmd represents the release command
var releaseCmd = &cobra.Command{
	Use:   "release",
	Short: "Create a complete release with version bump and changelog",
	Long: `Create a complete release by combining version bumping and changelog generation.

The release process:
1. Analyzes commits since last tag to determine new version
2. Updates CHANGELOG.md with changes for the new version
3. Commits the changelog changes
4. Creates an empty release commit
5. Tags the release commit with the new version
6. Optionally pushes the tag to remote (with --push)

Examples:
  # Preview complete release process
  shipit release --dry-run

  # Create complete release locally
  shipit release

  # Create and push complete release
  shipit release --push --auto-approve

  # Force a specific version bump
  shipit release --force-bump --type minor`,
	Run: runRelease,
}

func init() {
	rootCmd.AddCommand(releaseCmd)

	// Inherit flags from bump and changelog commands
	bumpCmd.Flags().VisitAll(func(flag *pflag.Flag) {
		releaseCmd.Flags().AddFlag(flag)
	})

	changelogCmd.Flags().VisitAll(func(flag *pflag.Flag) {
		// Skip the commit flag since release always commits
		if flag.Name == "commit" {
			return
		}
		if releaseCmd.Flags().Lookup(flag.Name) == nil {
			releaseCmd.Flags().AddFlag(flag)
		}
	})
}

// getCustomGitMessage returns the git commit message only if explicitly set by user
func getCustomGitMessage() string {
	// Check if the git-commit-message flag was explicitly set
	if viper.IsSet("git-commit-message") {
		message := viper.GetString("git-commit-message")
		// Don't use the default changelog message for release commits
		if message != "docs: update CHANGELOG.md" {
			return message
		}
	}
	return ""
}

func runRelease(cmd *cobra.Command, args []string) {
	// Collect all options from viper
	opts := release.ReleaseOptions{
		Directory:    viper.GetString("directory"),
		Push:         viper.GetBool("push"),
		ForceBump:    viper.GetBool("force-bump"),
		BumpType:     viper.GetString("type"),
		Output:       viper.GetString("output"),
		Regenerate:   viper.GetBool("regenerate"),
		Commit:       true, // Release always commits
		AutoApprove:  viper.GetBool("auto-approve"),
		DryRun:       viper.GetBool("dry-run"),
		GitUserName:  viper.GetString("git-commit-user-name"),
		GitUserEmail: viper.GetString("git-commit-user-email"),
		GitMessage:   getCustomGitMessage(),
	}

	logger.Info("Starting release process")

	if opts.DryRun {
		// Show what would happen
		logger.Print("\n" + strings.Repeat("=", 60))
		logger.Print("RELEASE PREVIEW")
		logger.Print(strings.Repeat("=", 60))

		result, err := release.ExecuteRelease(opts)
		if err != nil {
			logger.Error("Failed to preview release", "error", err)
			return
		}

		logger.Print(fmt.Sprintf("Current version: %s", result.CurrentVersion.StringWithPrefix()))

		// Check if there are any changes to release
		if result.NewVersion == nil {
			logger.Print("New version:     (no changes)")
			logger.Print("\nNo changes found since last tag.")
			logger.Print("Use --force-bump to create a release anyway.")
		} else {
			logger.Print(fmt.Sprintf("New version:     %s", result.NewVersion.StringWithPrefix()))
			logger.Print("\nActions that would be performed:")
			logger.Print(fmt.Sprintf("1. Update changelog: %s", result.ChangelogPath))
			logger.Print("2. Commit changelog to git")
			logger.Print("3. Create empty release commit")
			logger.Print(fmt.Sprintf("4. Tag release commit: %s", result.NewVersion.StringWithPrefix()))
			if opts.Push {
				logger.Print("5. Push tag to remote")
			}
		}

		logger.Print(strings.Repeat("=", 60))
		logger.Info("Dry run complete - no changes made")
		return
	}

	// Execute the release
	result, err := release.ExecuteRelease(opts)
	if err != nil {
		logger.Error("Release failed", "error", err)
		return
	}

	// Report success
	logger.Success("Release completed successfully! 🎉",
		"version", result.NewVersion.StringWithPrefix(),
		"changelog-updated", result.ChangelogUpdated,
		"tag-created", result.TagCreated)
}
