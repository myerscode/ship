package cmd

import (
	"fmt"
	"os"

	"ship/internal/support/config"
	"ship/internal/support/logger"
	"ship/internal/support/prompt"

	"github.com/spf13/cobra"
)

const configFileName = ".ship.yaml"

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Create a .ship.yaml configuration file",
	Long: `Create a .ship.yaml configuration file in the current directory.

By default, runs an interactive wizard to configure common options.
Use --minimal or --full to skip interaction and generate a config directly.

Examples:
  # Interactive setup
  ship init

  # Generate minimal config (git commit settings only)
  ship init --minimal

  # Generate full config with all available options
  ship init --full`,
	RunE: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)

	initCmd.Flags().Bool("minimal", false, "generate minimal config (git commit settings) without interaction")
	initCmd.Flags().Bool("full", false, "generate full config with all options without interaction")
	initCmd.MarkFlagsMutuallyExclusive("minimal", "full")
}

func runInit(cmd *cobra.Command, args []string) error {
	// Check if config already exists
	if _, err := os.Stat(configFileName); err == nil {
		if !prompt.Confirm("A .ship.yaml already exists. Overwrite it?", false) {
			logger.Info("Init cancelled")
			return nil
		}
	}

	minimal, _ := cmd.Flags().GetBool("minimal")
	full, _ := cmd.Flags().GetBool("full")

	var content string
	var err error

	switch {
	case minimal:
		content, err = config.RenderMinimalTemplate()
	case full:
		content, err = config.RenderFullTemplate()
	default:
		content, err = runInteractiveInit()
	}

	if err != nil {
		return fmt.Errorf("failed to generate config: %w", err)
	}

	if err := os.WriteFile(configFileName, []byte(content), 0640); err != nil {
		return fmt.Errorf("failed to write %s: %w", configFileName, err)
	}

	logger.Success("Created .ship.yaml")
	return nil
}

func runInteractiveInit() (string, error) {
	gitCfg := config.GetDefaultCommitConfig()

	pushEnabled := prompt.Confirm("Push tags to remote after creating them?", false)
	autoApprove := prompt.Confirm("Auto-approve prompts (skip confirmations)?", false)
	releaseCommit := prompt.Confirm("Create separate release commits when releasing?", false)

	content := "# Ship Configuration\n\n"

	if pushEnabled {
		content += "push: true\n"
	} else {
		content += "push: false\n"
	}

	if autoApprove {
		content += "auto-approve: true\n"
	} else {
		content += "auto-approve: false\n"
	}

	if releaseCommit {
		content += "release-commit: true\n"
	} else {
		content += "release-commit: false\n"
	}

	content += "\n# Git Commit Configuration\n"
	content += fmt.Sprintf("git-commit-user-name: %q\n", gitCfg.UserName)
	content += fmt.Sprintf("git-commit-user-email: %q\n", gitCfg.UserEmail)
	content += fmt.Sprintf("git-commit-message: %q\n", gitCfg.Message)

	return content, nil
}
