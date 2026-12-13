package cmd

import (
	"fmt"
	"os"

	"ship/internal/support/config"
	"ship/internal/support/logger"
	"ship/internal/support/prompt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const configFileName = ".ship.yaml"

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Create a .ship.yaml configuration file",
	Long: `Create a .ship.yaml in the current directory. Runs an interactive wizard
by default, or use --minimal/--full to skip interaction.`,
	Example: `  ship init
  ship init --minimal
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
	if _, err := os.Stat(configFileName); err == nil {
		overwrite, err := prompt.Confirm("A .ship.yaml already exists. Overwrite it?", viper.GetBool("auto-approve"))
		if err != nil {
			return err
		}
		if !overwrite {
			logger.Warn("Init cancelled; existing config left unchanged")
			return nil
		}
	}

	dir := viper.GetString("directory")
	minimal, _ := cmd.Flags().GetBool("minimal")
	full, _ := cmd.Flags().GetBool("full")

	var content string
	var err error

	switch {
	case minimal:
		content, err = config.RenderMinimalTemplate(dir)
	case full:
		content, err = config.RenderFullTemplate(dir)
	default:
		content, err = runInteractiveInit(dir)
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

func runInteractiveInit(dir string) (string, error) {
	gitCfg := config.GetDefaultCommitConfig(dir)

	pushEnabled, err := prompt.Confirm("Push tags to remote after creating them?", false)
	if err != nil {
		return "", fmt.Errorf("the interactive wizard needs a terminal (use --minimal or --full): %w", err)
	}
	autoApprove, err := prompt.Confirm("Auto-approve prompts (skip confirmations)?", false)
	if err != nil {
		return "", err
	}
	releaseCommit, err := prompt.Confirm("Create separate release commits when releasing?", false)
	if err != nil {
		return "", err
	}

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
