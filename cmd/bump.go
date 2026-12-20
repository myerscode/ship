package cmd

import (
	"fmt"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/services"
	"github.com/myerscode/ship/internal/support/config"
	"github.com/myerscode/ship/internal/support/logger"
	"github.com/myerscode/ship/internal/support/prompt"
	shipversion "github.com/myerscode/ship/internal/version"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const allowShallowUsage = "run in a shallow clone even though tags or commits may be missing (default: refuse)"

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

	bumpCmd.Flags().Bool("allow-shallow", false, allowShallowUsage)

	viper.SetDefault("allow-shallow", false)
	viper.SetDefault("push", false)
	viper.SetDefault("force-bump", false)
	viper.SetDefault("type", shipversion.BumpPatch)
	viper.SetDefault("bump-version", "")
}

// requireForceBump rejects --type/--bump-version given without --force-bump,
// which would otherwise be ignored silently.
func requireForceBump(cmd *cobra.Command) error {
	if viper.GetBool("force-bump") {
		return nil
	}
	for _, name := range []string{"type", "bump-version"} {
		if cmd.Flags().Changed(name) {
			return fmt.Errorf("--%s has no effect without --force-bump; add --force-bump", name)
		}
	}
	return nil
}

func runBump(cmd *cobra.Command, args []string) error {
	if err := requireForceBump(cmd); err != nil {
		return err
	}
	cfg := config.GetBumpConfig()

	if err := git.ValidateSigningKey(cfg.SigningKey); err != nil {
		return err
	}

	if err := cfg.ValidateDirectory(); err != nil {
		return fmt.Errorf("invalid directory: %w", err)
	}

	logger.Debug("Starting version bump analysis", "directory", cfg.Directory, "dry-run", cfg.DryRun)

	commit := config.ResolveCommitConfig(cfg.Directory)
	gitSvc := git.NewService(git.Config{
		Path:       cfg.Directory,
		SigningKey: cfg.SigningKey,
		UserName:   commit.UserName,
		UserEmail:  commit.UserEmail,

		AllowShallow: cfg.AllowShallow,
	})
	versionService := services.NewVersionService(gitSvc)

	if cfg.Push {
		if err := gitSvc.RequireOrigin(); err != nil {
			return err
		}
	}

	// Dry runs check too, so a CI preview fails the way the real run would.
	if err := gitSvc.ValidateClean(); err != nil {
		return fmt.Errorf("repository validation failed: %w", err)
	}

	currentVersion, err := gitSvc.GetCurrentVersion()
	if err != nil {
		return fmt.Errorf("failed to get current version: %w", err)
	}

	newVersion, err := versionService.CalculateNewVersion(currentVersion, cfg.ForceBump, cfg.BumpType, cfg.CustomVersion)
	if err != nil {
		return err
	}

	if err := gitSvc.EnsureTagFree(newVersion); err != nil {
		return err
	}
	if gitSvc.IsDetachedHead() {
		logger.Warn(git.DetachedHeadWarning)
	}

	if cfg.DryRun {
		// The preview is the command's output, so it must survive --silent.
		logger.Print(fmt.Sprintf("Version bump planned: %s -> %s", currentVersion.String(), newVersion.String()))
		logger.Success("Dry run complete - no changes made")
		return nil
	}

	logger.Info("Version bump planned",
		"from", currentVersion.String(),
		"to", newVersion.String())

	tagName := newVersion.StringWithPrefix()
	details := []string{fmt.Sprintf("Create tag: %s", tagName)}
	if cfg.Push {
		details = append(details, "Push tag to remote repository")
	}
	confirmed, err := prompt.ConfirmWithDetails("Ready to bump version", details, cfg.AutoApprove)
	if err != nil {
		return err
	}
	if !confirmed {
		logger.Warn("Version bump cancelled; no changes made")
		return nil
	}

	logger.Debug("Creating tag", "tag", tagName)
	if err := gitSvc.CreateVersionTag(newVersion); err != nil {
		return err
	}

	logger.Success("Tag created successfully", "tag", tagName)

	if cfg.Push {
		logger.Debug("Pushing tag to remote", "tag", tagName)
		if err := gitSvc.PushVersionTag(newVersion); err != nil {
			return err
		}
		logger.Success("Tag pushed successfully", "tag", tagName)
	}

	return nil
}
