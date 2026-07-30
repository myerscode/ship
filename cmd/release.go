package cmd

import (
	"fmt"
	"strings"

	"ship/internal/release"
	"ship/internal/support/logger"
	"ship/internal/support/validate"

	"github.com/spf13/cobra"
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
4. Tags the changelog commit (default) OR creates empty release commit and tags it (with --release-commit)
5. Optionally pushes the tag to remote (with --push)

Examples:
  # Preview complete release process
  ship release --dry-run

  # Create complete release locally
  ship release

  # Create and push complete release
  ship release --push --auto-approve

  # Force a specific version bump
  ship release --force-bump --type minor`,
	RunE: runRelease,
}

func init() {
	rootCmd.AddCommand(releaseCmd)

	// Bump-related flags (shared with bump command)
	releaseCmd.Flags().Bool("push", false, "push the new tag to remote repository after creating it")
	releaseCmd.Flags().Bool("force-bump", false, "force a version bump regardless of conventional commits")
	releaseCmd.Flags().StringP("type", "t", "", "specify bump type when using --force-bump (major, minor, patch)")
	releaseCmd.Flags().String("bump-version", "", "specify exact version when using --force-bump (e.g., 2025.1.0)")

	// Changelog-related flags (shared with changelog command, excluding --commit)
	releaseCmd.Flags().Bool("regenerate", false, "regenerate the entire changelog from all tags")
	releaseCmd.Flags().StringP("output", "o", "CHANGELOG.md", "output file for the changelog")

	// Release-specific flags
	releaseCmd.Flags().Bool("release-commit", false, "create a separate empty release commit and tag it (default: tag the changelog commit)")

	// Bind all release flags to viper
	mustBindFlag("release-commit", releaseCmd.Flags().Lookup("release-commit"))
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

func runRelease(cmd *cobra.Command, args []string) error {
	// Collect all options from viper
	opts := release.ReleaseOptions{
		Directory:     viper.GetString("directory"),
		Push:          viper.GetBool("push"),
		AutoApprove:   viper.GetBool("auto-approve"),
		DryRun:        viper.GetBool("dry-run"),
		ReleaseCommit: viper.GetBool("release-commit"),
		Git: release.GitIdentity{
			UserName:  viper.GetString("git-commit-user-name"),
			UserEmail: viper.GetString("git-commit-user-email"),
			SigningKey: viper.GetString("signing-key"),
		},
		Bump: release.BumpOpts{
			Force:         viper.GetBool("force-bump"),
			Type:          viper.GetString("type"),
			CustomVersion: viper.GetString("bump-version"),
		},
		Changelog: release.ChangelogOpts{
			Output:     viper.GetString("output"),
			Regenerate: viper.GetBool("regenerate"),
			GitMessage: getCustomGitMessage(),
		},
	}

	logger.Info("Starting release process")

	// Validate directory
	cleanedDir, err := validate.GitDirectory(opts.Directory)
	if err != nil {
		return fmt.Errorf("invalid directory: %w", err)
	}
	opts.Directory = cleanedDir

	// Create dependencies
	deps := release.NewDeps(opts)

	if opts.DryRun {
		// Show what would happen
		logger.Print("\n" + strings.Repeat("=", 60))
		logger.Print("RELEASE PREVIEW")
		logger.Print(strings.Repeat("=", 60))

		result, err := release.ExecuteRelease(opts, deps)
		if err != nil {
			return fmt.Errorf("failed to preview release: %w", err)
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

			if opts.ReleaseCommit {
				logger.Print("3. Create empty release commit")
				logger.Print(fmt.Sprintf("4. Tag release commit: %s", result.NewVersion.StringWithPrefix()))
				if opts.Push {
					logger.Print("5. Push tag to remote")
				}
			} else {
				logger.Print(fmt.Sprintf("3. Tag changelog commit: %s", result.NewVersion.StringWithPrefix()))
				if opts.Push {
					logger.Print("4. Push tag to remote")
				}
			}
		}

		logger.Print(strings.Repeat("=", 60))
		logger.Info("Dry run complete - no changes made")
		return nil
	}

	// Execute the release
	result, err := release.ExecuteRelease(opts, deps)
	if err != nil {
		return fmt.Errorf("release failed: %w", err)
	}

	// Report success
	logger.Success("Release completed successfully! 🎉",
		"version", result.NewVersion.StringWithPrefix(),
		"changelog-updated", result.ChangelogUpdated,
		"tag-created", result.TagCreated)

	return nil
}
