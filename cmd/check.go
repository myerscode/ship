package cmd

import (
	"fmt"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/services"
	"github.com/myerscode/ship/internal/support/config"
	"github.com/myerscode/ship/internal/support/logger"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Validate commits follow conventional commit format",
	Long: `Validate that commits since the last tag conform to the conventional commit
specification. Reports non-conforming commits with their hash and message.

Allowed types are determined by the resolved type mapping in .ship.yaml.`,
	Example: `  ship check
  ship check || echo "Non-conventional commits found"`,
	RunE: runCheck,
}

func init() {
	rootCmd.AddCommand(checkCmd)
}

func runCheck(cmd *cobra.Command, args []string) error {
	cfg := config.GetCommonConfig()

	if err := cfg.ValidateDirectory(); err != nil {
		return fmt.Errorf("invalid directory: %w", err)
	}

	gitSvc := git.NewService(git.Config{
		Path:       cfg.Directory,
		SigningKey: cfg.SigningKey,

		AllowShallow: cfg.AllowShallow,
	})

	currentVersion, err := gitSvc.GetCurrentVersion()
	if err != nil {
		return fmt.Errorf("failed to get current version: %w", err)
	}

	commits, err := gitSvc.GetNonMergeCommitsSinceVersion(currentVersion)
	if err != nil {
		return fmt.Errorf("failed to get commits: %w", err)
	}

	if len(commits) == 0 {
		logger.Info("No commits to check since last tag")
		return nil
	}

	mapping := config.ChangelogTypes()

	result := services.ClassifyCommits(commits, mapping)

	total := len(commits)

	if len(result.Violations) == 0 && len(result.Ignored) == 0 {
		logger.Success(fmt.Sprintf("All %d commits follow conventional commit format", total))
		return nil
	}

	if len(result.Violations) > 0 {
		errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
		hashStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))

		fmt.Println()
		for _, v := range result.Violations {
			hash := hashStyle.Render(v.Hash)
			msg := errorStyle.Render(v.Message)
			fmt.Printf("  ✗ %s %s\n", hash, msg)
		}
		fmt.Println()
	}

	if len(result.Ignored) > 0 {
		hashStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
		reasonStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("11"))

		if len(result.Violations) == 0 { // the violations block already ended with a blank line
			fmt.Println()
		}
		for _, ig := range result.Ignored {
			hash := hashStyle.Render(ig.Hash)
			reason := reasonStyle.Render(fmt.Sprintf(" (%s: %s)", ig.Type, ig.Reason))
			fmt.Printf("  ~ %s %s%s\n", hash, ig.Message, reason)
		}
		fmt.Println()
	}

	logger.Info(fmt.Sprintf("Checked %d commits", total),
		"wanted", len(result.Wanted), "ignored", len(result.Ignored), "violations", len(result.Violations))

	if len(result.Violations) > 0 {
		return fmt.Errorf("%d commit(s) do not follow the conventional commit format", len(result.Violations))
	}

	return nil
}
