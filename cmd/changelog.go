package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/myerscode/ship/internal/changelog"
	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/services"
	"github.com/myerscode/ship/internal/support/config"
	"github.com/myerscode/ship/internal/support/fsutil"
	"github.com/myerscode/ship/internal/support/logger"
	"github.com/myerscode/ship/internal/support/prompt"
	"github.com/myerscode/ship/internal/support/validate"

	"github.com/spf13/cobra"
)

var changelogCmd = &cobra.Command{
	Use:   "changelog",
	Short: "Generate or update CHANGELOG.md based on conventional commits",
	Long: `Generate or update a changelog following Keep a Changelog format.

Creates a new changelog if none exists, or adds an entry for every tag
the existing one does not have yet. Use --regenerate to rebuild from scratch, --reformat to
re-render through a template, or --validate to check structural correctness.

Commit type mapping is configurable via changelog-types in .ship.yaml.`,
	Example: `  ship changelog --dry-run
  ship changelog --regenerate
  ship changelog --reformat --template custom.tmpl
  ship changelog --validate
  ship changelog --commit --auto-approve`,
	RunE: runChangelog,
}

func init() {
	rootCmd.AddCommand(changelogCmd)

	changelogCmd.Flags().Bool("regenerate", false, "regenerate the entire changelog from all tags")
	changelogCmd.Flags().Bool("reformat", false, "reformat existing changelog through the active template")
	changelogCmd.Flags().Bool("validate", false, "validate structural correctness of the changelog")
	changelogCmd.PersistentFlags().StringP("output", "o", config.DefaultChangelogFile, "output file for the changelog")
	changelogCmd.Flags().Bool("commit", false, "automatically commit the changelog file to git")
	changelogCmd.PersistentFlags().String("template", "", "path to custom Go template file for changelog rendering")
}

func runChangelog(cmd *cobra.Command, args []string) error {
	cfg := config.GetChangelogConfig()
	// Mode flags are CLI-only: a config file or env var must not switch every run into a mode.
	reformat, _ := cmd.Flags().GetBool("reformat")
	validateOnly, _ := cmd.Flags().GetBool("validate")
	regenerate, _ := cmd.Flags().GetBool("regenerate")

	// Check flag combinations before touching the filesystem.
	if reformat && validateOnly {
		return fmt.Errorf("--reformat and --validate are mutually exclusive")
	}
	if regenerate && (reformat || validateOnly) {
		mode := "--reformat"
		if validateOnly {
			mode = "--validate"
		}
		return fmt.Errorf("%s and --regenerate cannot be combined: %s does not rebuild the changelog", mode, mode)
	}
	if validateOnly && cfg.Commit {
		return fmt.Errorf("--validate and --commit cannot be combined: validation writes nothing to commit")
	}

	if err := cfg.ValidateDirectory(); err != nil {
		return fmt.Errorf("invalid directory: %w", err)
	}

	outputPath, outputRel, err := validate.OutputPath(cfg.Directory, cfg.Output)
	if err != nil {
		return err
	}

	// A write that is then committed must be undoable, and git add refuses an ignored file:
	// refuse before writing and remember what the file held.
	var snapshot *git.FileSnapshot
	if cfg.Commit && !cfg.DryRun && !validateOnly {
		snapshot, err = snapshotForCommit(cfg, outputRel)
		if err != nil {
			return err
		}
	}

	// Load template (uses default if cfg.Template is empty)
	tmpl, err := loadChangelogTemplate(cmd, cfg.Directory, cfg.Template)
	if err != nil {
		return fmt.Errorf("failed to load template: %w", err)
	}

	mode := "Generating changelog"
	switch {
	case reformat:
		mode = "Reformatting changelog"
	case validateOnly:
		mode = "Validating changelog"
	case regenerate:
		mode = "Regenerating changelog"
	}
	logger.Info(mode, "directory", cfg.Directory, "output", outputRel, "dry-run", cfg.DryRun, "commit", cfg.Commit)

	if reformat {
		changelogService := services.NewChangelogService(nil, config.ChangelogTypes())

		result, err := changelogService.Reformat(outputPath, tmpl)
		if err != nil {
			return fmt.Errorf("failed to reformat changelog: %w", err)
		}

		if cfg.DryRun {
			logger.Info("Dry run - showing generated content:")
			logger.Print(result)
			logger.Success("Dry run complete - no files written")
			return nil
		}

		confirmed, err := prompt.ConfirmWithDetails("Ready to update changelog", []string{fmt.Sprintf("reformat %s", outputPath), "Re-render through active template"}, cfg.AutoApprove)
		if err != nil {
			return err
		}
		if !confirmed {
			logger.Warn("Reformat cancelled; no changes made")
			return nil
		}

		if err := fsutil.WriteFile(outputPath, []byte(result)); err != nil {
			return fmt.Errorf("failed to write reformatted changelog: %w", err)
		}

		logger.Success("Changelog reformatted successfully", "file", outputPath)
		if cfg.Commit {
			gitSvc := git.NewService(git.Config{Path: cfg.Directory, SigningKey: cfg.SigningKey})
			return commitChangelog(gitSvc, cfg, outputRel, snapshot)
		}
		return nil
	}

	if validateOnly {
		content, err := os.ReadFile(outputPath)
		if err != nil {
			return fmt.Errorf("failed to read changelog: %w", err)
		}
		parsed, err := changelog.Parse(string(content))
		if err != nil {
			return fmt.Errorf("failed to parse changelog: %w", err)
		}

		gitSvc := git.NewService(git.Config{Path: cfg.Directory, SigningKey: cfg.SigningKey, AllowShallow: cfg.AllowShallow})
		// Generation only covers tags reachable from HEAD, so validate the same set.
		tags, err := gitSvc.GetReachableTags()
		if err != nil {
			return fmt.Errorf("failed to get repository tags: %w", err)
		}

		var result *changelog.ValidationResult
		if len(tags) > 0 {
			result = changelog.ValidateWithTags(parsed, tags)
		} else {
			result = changelog.Validate(parsed)
		}

		printValidationResult(result)

		if result.HasIssues() {
			return fmt.Errorf("%d issue(s) found", len(result.Issues))
		}
		return nil
	}

	gitSvc := git.NewService(git.Config{
		Path:       cfg.Directory,
		SigningKey: cfg.SigningKey,

		AllowShallow: cfg.AllowShallow,
	})
	changelogService := services.NewChangelogService(gitSvc, config.ChangelogTypes())

	tags, err := gitSvc.GetAllTags()
	if err != nil {
		return fmt.Errorf("failed to get repository tags: %w", err)
	}

	if len(tags) == 0 {
		return fmt.Errorf("no tags found in repository — create some tags first using 'ship bump'")
	}

	operation, err := changelogService.DetermineOperation(outputPath, regenerate)
	if err != nil {
		return fmt.Errorf("failed to determine changelog operation: %w", err)
	}

	if cfg.DryRun {
		content, err := changelogService.GeneratePreview(operation, nil, tmpl)
		if errors.Is(err, services.ErrAlreadyExists) {
			logger.Info("nothing to add: the changelog is up to date", "reason", err.Error())
			return nil
		}
		if err != nil {
			return fmt.Errorf("failed to generate preview: %w", err)
		}

		logger.Info("Dry run - showing generated content:")
		logger.Print(content)
		logger.Success("Dry run complete - no files written")
		return nil
	}

	if operation.Type == services.OpUpdate {
		// Compute the update once, here: a run certain to fail must not prompt,
		// and the execute below reuses this result.
		if _, err := changelogService.GeneratePreview(operation, nil, tmpl); errors.Is(err, services.ErrAlreadyExists) {
			logger.Info("nothing to add: the changelog is up to date", "reason", err.Error())
			return nil
		} else if err != nil {
			return fmt.Errorf("failed to generate preview: %w", err)
		}
	}

	var changelogDetails []string
	changelogDetails = append(changelogDetails, fmt.Sprintf("%s %s", operation.Type, outputPath))
	switch operation.Type {
	case services.OpUpdate:
		changelogDetails = append(changelogDetails, "Add entries for tags not yet in the file")
	default:
		changelogDetails = append(changelogDetails, fmt.Sprintf("Include %d version entries", operation.VersionCount))
	}
	confirmed, err := prompt.ConfirmWithDetails("Ready to update changelog", changelogDetails, cfg.AutoApprove)
	if err != nil {
		return err
	}
	if !confirmed {
		logger.Warn("Changelog generation cancelled; no changes made")
		return nil
	}

	if err := changelogService.ExecuteOperation(operation, nil, tmpl); err != nil {
		return fmt.Errorf("failed to execute changelog operation: %w", err)
	}

	if cfg.Commit {
		return commitChangelog(gitSvc, cfg, outputRel, snapshot)
	}

	return nil
}

// snapshotForCommit refuses an ignored output file and snapshots it before it is written.
func snapshotForCommit(cfg config.ChangelogConfig, outputRel string) (*git.FileSnapshot, error) {
	gitSvc := git.NewService(git.Config{Path: cfg.Directory, SigningKey: cfg.SigningKey})
	ignored, err := gitSvc.IsIgnored(outputRel)
	if err != nil {
		return nil, err
	}
	if ignored {
		return nil, fmt.Errorf("%s is ignored by git, so ship cannot commit it: choose another --output or remove it from your ignore rules", outputRel)
	}
	return gitSvc.SnapshotFile(outputRel)
}

// commitChangelog commits the written changelog file.
// When the commit fails the file is put back exactly as it was before ship wrote it.
func commitChangelog(gitSvc *git.Service, cfg config.ChangelogConfig, outputRel string, snapshot *git.FileSnapshot) error {
	logger.Info("Committing changelog to git", "file", outputRel)
	commit := config.ResolveCommitConfig(cfg.Directory) // only a commit needs the identity
	if err := gitSvc.Commit(outputRel, commit.UserName, commit.UserEmail, commit.Message); err != nil {
		err = fmt.Errorf("failed to commit changelog: %w", err)
		if snapshot == nil {
			return err
		}
		if rerr := snapshot.Restore(); rerr != nil {
			return fmt.Errorf("%w\n%s was written but could not be restored (%v); restore it by hand", err, outputRel, rerr)
		}
		return fmt.Errorf("%w\n%s was restored to its previous state", err, outputRel)
	}
	logger.Success("Changelog committed successfully")
	return nil
}

// printValidationResult prints the validation report as command output (stdout, ignores --silent).
func printValidationResult(result *changelog.ValidationResult) {
	logger.Print(fmt.Sprintf("✓ %d version entries found", result.EntryCount))

	for _, issue := range result.Issues {
		logger.Print(fmt.Sprintf("✗ %s", issue.Message))
	}

	if !result.HasIssues() {
		logger.Print("No issues found")
	} else {
		logger.Print(fmt.Sprintf("\n%d issue(s) found", len(result.Issues)))
	}
}
