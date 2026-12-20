package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/myerscode/ship/internal/support/config"
	"github.com/myerscode/ship/internal/support/logger"
	"github.com/myerscode/ship/internal/support/prompt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const configFileName = ".ship.yaml"

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Create a .ship.yaml configuration file",
	Long: `Create a .ship.yaml in the current directory (or --directory). Runs an interactive wizard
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
	dir := viper.GetString("directory")
	dryRun := viper.GetBool("dry-run")

	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return fmt.Errorf("invalid directory: %s is not an existing directory", dir)
	}
	// Write where `ship --directory <dir>` looks for the project file.
	configPath := filepath.Join(dir, configFileName)
	if p := directoryProjectConfig(dir); p != "" {
		configPath = p
	}

	if _, err := os.Stat(configPath); err == nil && !dryRun {
		overwrite, err := prompt.Confirm("A .ship.yaml already exists. Overwrite it?", viper.GetBool("auto-approve"))
		if err != nil {
			return err
		}
		if !overwrite {
			logger.Warn("Init cancelled; existing config left unchanged")
			return nil
		}
	}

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

	if dryRun {
		logger.Info("Dry run - would write config", "file", configPath)
		logger.Print(content)
		logger.Success("Dry run complete - no files written")
		return nil
	}

	if err := os.WriteFile(configPath, []byte(content), 0640); err != nil {
		return fmt.Errorf("failed to write %s: %w", configPath, err)
	}

	logger.Success("Created .ship.yaml", "file", configPath)
	return nil
}

func runInteractiveInit(dir string) (string, error) {
	gitCfg := config.GetDefaultCommitConfig(dir)

	// --auto-approve cannot answer the wizard's questions, so hide the generic hint.
	ask := func(q string) (bool, error) {
		ok, err := prompt.Confirm(q, false)
		if errors.Is(err, prompt.ErrNotInteractive) {
			return false, errors.New("the interactive wizard needs a terminal; use --minimal or --full to create the config without prompts")
		}
		return ok, err
	}

	pushEnabled, err := ask("Push tags to remote after creating them?")
	if err != nil {
		return "", err
	}
	autoApprove, err := ask("Auto-approve prompts (skip confirmations)?")
	if err != nil {
		return "", err
	}
	releaseCommit, err := ask("Create separate release commits when releasing?")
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

	return content, nil
}
