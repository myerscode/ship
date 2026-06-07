package cmd

import (
	"fmt"

	"ship/internal/git"
	"ship/internal/support/config"
	"ship/internal/support/logger"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

// checkCmd represents the check command
var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Validate commits follow conventional commit format",
	Long: `Check validates that commits since the last tag follow the conventional
commit specification (https://www.conventionalcommits.org).

Reports non-conforming commits with their hash and message.

The allowed commit types are determined by the resolved type mapping from
.ship.yaml (changelog-types and exclude-types keys) merged with built-in
defaults. Run 'ship env' to inspect the resolved configuration.

Examples:
  # Check commits since last tag
  ship check

  # Use in CI to gate merges
  ship check || echo "Non-conventional commits found"`,
	RunE:         runCheck,
	SilenceUsage: true,
}

func init() {
	rootCmd.AddCommand(checkCmd)
}

// CheckResult holds the three-way classification of commits.
type CheckResult struct {
	Wanted     []CheckedCommit // type in resolved mapping
	Ignored    []CheckedCommit // valid conventional commit, type not in mapping
	Violations []CheckedCommit // not a conventional commit
}

// CheckedCommit represents a commit that has been classified.
type CheckedCommit struct {
	Hash    string
	Message string
	Type    string // parsed type (empty for violations)
	Reason  string // explanation for ignored/violation
}

func runCheck(cmd *cobra.Command, args []string) error {
	cfg := config.GetCommonConfig()

	if err := cfg.ValidateDirectory(); err != nil {
		return fmt.Errorf("invalid directory: %w", err)
	}

	gitSvc := git.NewService(git.Config{
		Path:       cfg.Directory,
		SigningKey: cfg.SigningKey,
	})

	currentVersion, err := gitSvc.GetCurrentVersion()
	if err != nil {
		return fmt.Errorf("failed to get current version: %w", err)
	}

	commits, err := gitSvc.GetCommitsSinceVersion(currentVersion)
	if err != nil {
		return fmt.Errorf("failed to get commits: %w", err)
	}

	if len(commits) == 0 {
		logger.Info("No commits to check since last tag")
		return nil
	}

	// Build type mapping from config
	mapping := config.ChangelogTypes()

	// Classify each commit into three categories
	result := classifyCommits(commits, mapping)

	// Report results
	total := len(commits)

	if len(result.Violations) == 0 && len(result.Ignored) == 0 {
		logger.Success(fmt.Sprintf("All %d commits follow conventional commit format", total))
		return nil
	}

	// Print violations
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

	// Print ignored commits
	if len(result.Ignored) > 0 {
		hashStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
		reasonStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("11"))

		fmt.Println()
		for _, ig := range result.Ignored {
			hash := hashStyle.Render(ig.Hash)
			reason := reasonStyle.Render(fmt.Sprintf(" (%s: %s)", ig.Type, ig.Reason))
			fmt.Printf("  ~ %s %s%s\n", hash, ig.Message, reason)
		}
		fmt.Println()
	}

	// Display three-way summary
	logger.Info(fmt.Sprintf("Checked %d commits", total),
		"wanted", len(result.Wanted), "ignored", len(result.Ignored), "violations", len(result.Violations))

	return nil
}

// classifyCommits classifies commits into wanted, ignored, and violations
// based on the resolved type mapping.
func classifyCommits(commits []git.Commit, mapping config.TypeMapping) CheckResult {
	var result CheckResult

	for _, commit := range commits {
		parsed := git.ParseConventionalCommit(commit)

		hash := commit.Hash
		if len(hash) > 8 {
			hash = hash[:8]
		}

		if parsed.Type == "other" {
			result.Violations = append(result.Violations, CheckedCommit{
				Hash:    hash,
				Message: commit.Message,
				Reason:  "not a conventional commit",
			})
		} else if _, ok := mapping[parsed.Type]; ok {
			result.Wanted = append(result.Wanted, CheckedCommit{
				Hash:    hash,
				Message: commit.Message,
				Type:    parsed.Type,
			})
		} else {
			result.Ignored = append(result.Ignored, CheckedCommit{
				Hash:    hash,
				Message: commit.Message,
				Type:    parsed.Type,
				Reason:  fmt.Sprintf("type %q not in changelog mapping", parsed.Type),
			})
		}
	}

	return result
}
