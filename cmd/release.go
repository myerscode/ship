package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/myerscode/ship/internal/changelog"
	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/release"
	"github.com/myerscode/ship/internal/support/config"
	"github.com/myerscode/ship/internal/support/logger"
	"github.com/myerscode/ship/internal/support/validate"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var releaseCmd = &cobra.Command{
	Use:   "release",
	Short: "Create a complete release with version bump and changelog",
	Long: `Perform a full release: analyze commits, bump version, update changelog,
commit, tag, and optionally push. Combines bump + changelog into one step.

By default, tags the changelog commit. Use --release-commit to create a
separate empty release commit for the tag.`,
	Example: `  ship release --dry-run
  ship release --push --auto-approve
  ship release --force-bump --type minor`,
	RunE: runRelease,
}

func init() {
	rootCmd.AddCommand(releaseCmd)

	// Bump-related flags (shared with bump command)
	releaseCmd.Flags().Bool("push", false, "push the new tag (only the tag, not the branch) to the remote after creating it")
	releaseCmd.Flags().Bool("force-bump", false, "force a version bump regardless of conventional commits")
	releaseCmd.Flags().StringP("type", "t", "", "specify bump type when using --force-bump (major, minor, patch)")
	releaseCmd.Flags().String("bump-version", "", "specify exact version when using --force-bump (e.g., 2025.1.0)")

	// Changelog-related flags (shared with changelog command, excluding --commit)
	releaseCmd.Flags().Bool("regenerate", false, "regenerate the entire changelog from all tags")
	releaseCmd.Flags().StringP("output", "o", config.DefaultChangelogFile, "output file for the changelog")

	releaseCmd.Flags().String("template", "", "path to custom Go template file for changelog rendering")

	// Release-specific flags
	releaseCmd.Flags().Bool("allow-shallow", false, allowShallowUsage)
	releaseCmd.Flags().Bool("release-commit", false, "create a separate empty release commit and tag it (default: tag the changelog commit)")

}

// resolveTemplatePath keeps a template path that exists relative to the cwd
// (backward compatible) and otherwise tries it relative to --directory.
func resolveTemplatePath(dir, path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	if _, err := os.Stat(path); err == nil {
		return path
	}
	if alt := filepath.Join(dir, path); fileExists(alt) {
		return alt
	}
	return path
}

// loadChangelogTemplate loads the changelog template at path ("" means the default). A path
// typed with --template is trusted; one that comes from config or SHIP_CHANGELOG_TEMPLATE
// must resolve inside dir, so a repository's .ship.yaml cannot pull in files from elsewhere.
func loadChangelogTemplate(cmd *cobra.Command, dir, path string) (*template.Template, error) {
	resolved := resolveTemplatePath(dir, path)
	if resolved != "" && !cmd.Flags().Changed("template") {
		if _, _, err := validate.ContainedPath(dir, resolved, "template path"); err != nil {
			return nil, fmt.Errorf("%w (a template set in config or the environment must be inside the repository; use --template for another location)", err)
		}
	}
	if resolved == "" {
		logger.Debug("Using the built-in changelog template")
	} else {
		logger.Debug("Using changelog template", "path", resolved)
	}
	return changelog.LoadTemplate(resolved)
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

// getCustomGitMessage returns the git commit message only if explicitly set by user
func getCustomGitMessage() string {
	// The default (a changelog message) must not be used for release commits,
	// so only a value from config or env counts, even if it equals the default.
	if config.IsExplicit("git-commit-message") {
		return viper.GetString("git-commit-message")
	}
	return ""
}

func runRelease(cmd *cobra.Command, args []string) error {
	if err := requireForceBump(cmd); err != nil {
		return err
	}
	// --regenerate is CLI-only: a config file or env var must not turn every release into a rebuild.
	regenerate, _ := cmd.Flags().GetBool("regenerate")
	opts := release.ReleaseOptions{
		Directory:     viper.GetString("directory"),
		Push:          viper.GetBool("push"),
		AutoApprove:   viper.GetBool("auto-approve"),
		DryRun:        viper.GetBool("dry-run"),
		AllowShallow:  viper.GetBool("allow-shallow"),
		ReleaseCommit: viper.GetBool("release-commit"),
		Git: release.GitIdentity{
			SigningKey: viper.GetString("signing-key"),
		},
		Bump: release.BumpOpts{
			Force:         viper.GetBool("force-bump"),
			Type:          viper.GetString("type"),
			CustomVersion: viper.GetString("bump-version"),
		},
		Changelog: release.ChangelogOpts{
			Output:     viper.GetString("output"),
			Regenerate: regenerate,
			GitMessage: getCustomGitMessage(),
		},
	}

	// Validate before anything is written or staged.
	if err := git.ValidateSigningKey(opts.Git.SigningKey); err != nil {
		return err
	}

	logger.Info("Starting release process")

	cleanedDir, err := validate.GitDirectory(opts.Directory)
	if err != nil {
		return fmt.Errorf("invalid directory: %w", err)
	}
	opts.Directory = cleanedDir

	_, outRel, err := validate.OutputPath(cleanedDir, opts.Changelog.Output)
	if err != nil {
		return err
	}
	opts.Changelog.Output = outRel

	tmpl, err := loadChangelogTemplate(cmd, cleanedDir, viper.GetString("changelog-template"))
	if err != nil {
		return fmt.Errorf("failed to load template: %w", err)
	}
	opts.Changelog.Template = tmpl

	if !opts.DryRun { // only committing and tagging need the identity
		commit := config.ResolveCommitConfig(cleanedDir)
		opts.Git.UserName = commit.UserName
		opts.Git.UserEmail = commit.UserEmail
	}

	deps := release.NewDeps(opts)

	if opts.Push {
		if err := deps.Git.RequireOrigin(); err != nil {
			return err
		}
	}

	if opts.DryRun {
		result, err := release.ExecuteRelease(opts, deps)
		if err != nil {
			return fmt.Errorf("failed to preview release: %w", err)
		}

		logger.Print("\n" + strings.Repeat("=", 60))
		logger.Print("RELEASE PREVIEW")
		logger.Print(strings.Repeat("=", 60))

		logger.Print(fmt.Sprintf("Current version: %s", result.CurrentVersion.StringWithPrefix()))

		logger.Print(fmt.Sprintf("New version:     %s", result.NewVersion.StringWithPrefix()))
		logger.Print("\nActions that would be performed:")
		logger.Print(fmt.Sprintf("1. Update changelog: %s", result.ChangelogPath))
		logger.Print("2. Commit changelog to git")

		if opts.ReleaseCommit {
			logger.Print("3. Create empty release commit")
			logger.Print(fmt.Sprintf("4. Tag release commit: %s", result.NewVersion.StringWithPrefix()))
			if opts.Push {
				logger.Print("5. Push tag to remote (the branch is not pushed)")
			}
		} else {
			logger.Print(fmt.Sprintf("3. Tag changelog commit: %s", result.NewVersion.StringWithPrefix()))
			if opts.Push {
				logger.Print("4. Push tag to remote (the branch is not pushed)")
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

	if result.Cancelled {
		logger.Warn("Release cancelled; no changes made")
		return nil
	}

	// Report success
	logger.Success("Release completed successfully! 🎉",
		"version", result.NewVersion.StringWithPrefix(),
		"changelog-updated", result.ChangelogUpdated,
		"tag-created", result.TagCreated)

	return nil
}
