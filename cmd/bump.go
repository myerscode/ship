package cmd

import (
	"fmt"

	"ship/internal/git"
	"ship/internal/services"
	"ship/internal/support/config"
	"ship/internal/support/logger"
	"ship/internal/support/prompt"
	"ship/internal/version"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var bumpCmd = &cobra.Command{
	Use:   "bump",
	Short: "Bump the version tag based on conventional commits",
	Long: `Analyze commits since the last tag to determine the appropriate semver bump.
Use --force-bump to override automatic detection, or --bump-version for an exact version.

Bump types are configurable via bump-major-types, bump-minor-types, and
bump-patch-types in .ship.yaml.`,
	Example: `  ship bump --dry-run
  ship bump --push
  ship bump --force-bump --type minor
  ship bump --force-bump --bump-version 2.0.0`,
	RunE: runBump,
}

func init() {
	rootCmd.AddCommand(bumpCmd)

	bumpCmd.Flags().Bool("push", false, "push the new tag to remote repository after creating it")
	bumpCmd.Flags().Bool("force-bump", false, "force a version bump regardless of conventional commits")
	bumpCmd.Flags().StringP("type", "t", "", "specify bump type when using --force-bump (major, minor, patch)")
	bumpCmd.Flags().String("bump-version", "", "specify exact version when using --force-bump (e.g., 2025.1.0)")

	mustBindFlag("push", bumpCmd.Flags().Lookup("push"))
	mustBindFlag("force-bump", bumpCmd.Flags().Lookup("force-bump"))
	mustBindFlag("type", bumpCmd.Flags().Lookup("type"))
	mustBindFlag("bump-version", bumpCmd.Flags().Lookup("bump-version"))

	viper.SetDefault("push", false)
	viper.SetDefault("force-bump", false)
	viper.SetDefault("type", version.BumpPatch)
	viper.SetDefault("bump-version", "")
}

func runBump(cmd *cobra.Command, args []string) error {
	cfg := config.GetBumpConfig()

	if err := cfg.ValidateDirectory(); err != nil {
		return fmt.Errorf("invalid directory: %w", err)
	}

	logger.Debug("Starting version bump analysis", "directory", cfg.Directory, "dry-run", cfg.DryRun)

	gitSvc := git.NewService(git.Config{
		Path:       cfg.Directory,
		SigningKey: cfg.SigningKey,
	})
	versionService := services.NewVersionService(gitSvc)

	if !cfg.DryRun {
		if err := gitSvc.ValidateClean(); err != nil {
			return fmt.Errorf("repository validation failed: %w", err)
		}
	}

	currentVersion, err := gitSvc.GetCurrentVersion()
	if err != nil {
		return fmt.Errorf("failed to get current version: %w", err)
	}

	newVersion, err := versionService.CalculateNewVersion(currentVersion, cfg.ForceBump, cfg.BumpType, cfg.CustomVersion)
	if err != nil {
		return err
	}

	logger.Info("Version bump planned",
		"from", currentVersion.String(),
		"to", newVersion.String())

	if cfg.DryRun {
		logger.Success("Dry run complete - no changes made")
		return nil
	}

	tagName := newVersion.StringWithPrefix()
	details := []string{fmt.Sprintf("Create tag: %s", tagName)}
	if cfg.Push {
		details = append(details, "Push tag to remote repository")
	}
	if !prompt.ConfirmWithDetails("Ready to bump version", details, cfg.AutoApprove) {
		logger.Debug("Version bump cancelled by user")
		return nil
	}

	logger.Debug("Creating tag", "tag", tagName)
	if err := gitSvc.CreateVersionTag(newVersion); err != nil {
		return fmt.Errorf("failed to create tag %s: %w", tagName, err)
	}

	logger.Success("Tag created successfully", "tag", tagName)

	if cfg.Push {
		logger.Debug("Pushing tag to remote", "tag", tagName)
		if err := gitSvc.PushVersionTag(newVersion); err != nil {
			return fmt.Errorf("failed to push tag %s: %w", tagName, err)
		}
		logger.Success("Tag pushed successfully", "tag", tagName)
	}

	return nil
}
