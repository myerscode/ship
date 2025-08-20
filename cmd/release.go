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

This command is equivalent to running:
  shipit bump [flags]
  shipit changelog [flags]

All flags from both bump and changelog commands are supported.

Examples:
  # Preview complete release process
  shipit release --dry-run

  # Create and push complete release
  shipit release --push --commit --auto-approve`,
	Run: runRelease,
}

func init() {
	rootCmd.AddCommand(releaseCmd)

	// Inherit flags from bump and changelog commands
	bumpCmd.Flags().VisitAll(func(flag *pflag.Flag) {
		releaseCmd.Flags().AddFlag(flag)
	})

	changelogCmd.Flags().VisitAll(func(flag *pflag.Flag) {
		if releaseCmd.Flags().Lookup(flag.Name) == nil {
			releaseCmd.Flags().AddFlag(flag)
		}
	})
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
		Commit:       viper.GetBool("commit"),
		AutoApprove:  viper.GetBool("auto-approve"),
		DryRun:       viper.GetBool("dry-run"),
		GitUserName:  viper.GetString("git-commit-user-name"),
		GitUserEmail: viper.GetString("git-commit-user-email"),
		GitMessage:   viper.GetString("git-commit-message"),
	}

	logger.Info("Starting release process")

	if opts.DryRun {
		// Show what would happen
		fmt.Println("\n" + strings.Repeat("=", 60))
		fmt.Println("RELEASE PREVIEW")
		fmt.Println(strings.Repeat("=", 60))

		result, err := release.ExecuteRelease(opts)
		if err != nil {
			logger.Error("Failed to preview release", "error", err)
			return
		}

		fmt.Printf("Current version: %s\n", result.CurrentVersion.StringWithPrefix())
		fmt.Printf("New version:     %s\n", result.NewVersion.StringWithPrefix())

		// Check if there are any changes to release
		if result.CurrentVersion.String() == result.NewVersion.String() {
			fmt.Println("\nNo changes found since last tag.")
			fmt.Println("Use --force-bump to create a release anyway.")
		} else {
			fmt.Println("\nActions that would be performed:")
			fmt.Printf("1. Update changelog: %s\n", result.ChangelogPath)
			if opts.Commit {
				fmt.Println("2. Commit changelog to git")
			}
			fmt.Printf("3. Create version tag: %s\n", result.NewVersion.StringWithPrefix())
			if opts.Push {
				fmt.Println("4. Push tag to remote")
			}
		}

		fmt.Println(strings.Repeat("=", 60))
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
