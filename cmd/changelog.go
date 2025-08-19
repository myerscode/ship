package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"shipit/internal/changelog"
	"shipit/internal/git"
	"shipit/internal/support/logger"
	"shipit/internal/support/prompt"
	"shipit/internal/version"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// changelogCmd represents the changelog command
var changelogCmd = &cobra.Command{
	Use:   "changelog",
	Short: "Generate or update CHANGELOG.md based on conventional commits",
	Long: `Generate or update CHANGELOG.md using conventional commit messages.
Follows the Keep a Changelog format (https://keepachangelog.com).

The changelog includes these categories:
- Added - New features (feat: commits)
- Changed - Changes in existing functionality (breaking changes, perf: commits, refactor: commits)
- Deprecated - Soon-to-be removed features
- Removed - Now removed features  
- Fixed - Bug fixes (fix: commits)
- Security - Security improvements (security: commits)

Behavior:
- If CHANGELOG.md doesn't exist, creates a new one with all existing tags
- If CHANGELOG.md exists, adds an entry for the latest tag (between last two tags)
- Only includes user-facing changes (skips docs, test, chore, ci, build, etc.)

Examples:
  # Generate or update changelog
  shipit changelog

  # Preview what would be generated without writing
  shipit changelog --dry-run

  # Generate changelog for a different repository
  shipit changelog --directory /path/to/repo

  # Force regeneration of entire changelog
  shipit changelog --regenerate

  # Specify custom changelog file location
  shipit changelog --output HISTORY.md

Configuration via environment variables:
  SHIPIT_OUTPUT=HISTORY.md      # Custom changelog filename
  SHIPIT_REGENERATE=true        # Force full regeneration
  SHIPIT_DRY_RUN=true          # Preview without writing
  SHIPIT_AUTO_APPROVE=true     # Skip confirmation prompts
  SHIPIT_COMMIT=true           # Automatically commit changelog to git
  
Git commit configuration:
  SHIPIT_GIT_COMMIT_USER_NAME="Bot Name"           # Git commit author name
  SHIPIT_GIT_COMMIT_USER_EMAIL="bot@example.com"  # Git commit author email
  SHIPIT_GIT_COMMIT_MESSAGE="Custom message"      # Git commit message`,
	Run: runChangelog,
}

func init() {
	rootCmd.AddCommand(changelogCmd)

	// Define flags specific to the changelog command
	changelogCmd.Flags().Bool("regenerate", false, "regenerate the entire changelog from all tags")
	changelogCmd.Flags().StringP("output", "o", "CHANGELOG.md", "output file for the changelog")
	changelogCmd.Flags().Bool("commit", false, "automatically commit the changelog file to git")

	// Bind flags to viper for config file and env var support
	viper.BindPFlag("regenerate", changelogCmd.Flags().Lookup("regenerate"))
	viper.BindPFlag("output", changelogCmd.Flags().Lookup("output"))
	viper.BindPFlag("commit", changelogCmd.Flags().Lookup("commit"))

	// Set defaults
	viper.SetDefault("regenerate", false)
	viper.SetDefault("output", "CHANGELOG.md")
	viper.SetDefault("commit", false)

	// Git commit configuration defaults from git package
	defaultGitConfig := git.DefaultCommitConfig()
	viper.SetDefault("git-commit-user-name", defaultGitConfig.UserName)
	viper.SetDefault("git-commit-user-email", defaultGitConfig.UserEmail)
	viper.SetDefault("git-commit-message", defaultGitConfig.Message)
}

func runChangelog(cmd *cobra.Command, args []string) {
	// Get configuration values
	dryRun := viper.GetBool("dry-run")
	regenerate := viper.GetBool("regenerate")
	output := viper.GetString("output")
	directory := viper.GetString("directory")
	autoApprove := viper.GetBool("auto-approve")
	commit := viper.GetBool("commit")

	// Git commit configuration
	gitUserName := viper.GetString("git-commit-user-name")
	gitUserEmail := viper.GetString("git-commit-user-email")
	gitCommitMessage := viper.GetString("git-commit-message")

	logger.Info("Starting changelog generation", "directory", directory, "output", output, "dry-run", dryRun, "commit", commit)

	// Initialize git repository
	repo := git.NewRepository(directory)

	// Check if we have any tags
	tags, err := repo.GetAllTags()
	if err != nil {
		logger.Error("Failed to get repository tags", "error", err)
		os.Exit(1)
	}

	if len(tags) == 0 {
		logger.Warn("No tags found in repository. Create some tags first using 'shipit bump'")
		return
	}

	logger.Info("Found tags", "count", len(tags))

	// Initialize changelog generator
	generator := changelog.NewGenerator(repo)

	// Determine output file path
	outputPath := filepath.Join(directory, output)
	changelogExists := changelog.FileExists(outputPath)

	var entries []changelog.ChangelogEntry
	var operation string

	if !changelogExists || regenerate {
		// Generate full changelog
		operation = "create"
		if regenerate {
			operation = "regenerate"
		}

		logger.Info("Generating full changelog", "operation", operation)
		entries, err = generator.GenerateForAllTags()
		if err != nil {
			logger.Error("Failed to generate changelog for all tags", "error", err)
			os.Exit(1)
		}
	} else {
		// Update existing changelog with latest tag
		operation = "update"
		if len(tags) < 2 {
			logger.Warn("Need at least 2 tags to update changelog. Use --regenerate to create full changelog.")
			return
		}

		logger.Info("Updating changelog with latest tag")
		// For update operations, we'll handle the actual update after confirmation
		// Just set entries to empty for now - the real update happens later
		entries = []changelog.ChangelogEntry{}
	}

	// Show preview
	if dryRun {
		var content string
		if operation == "update" {
			// Generate the latest entry for preview
			latestEntry, err := generator.GenerateForLatestTag()
			if err != nil {
				logger.Error("Failed to generate latest entry for preview", "error", err)
				os.Exit(1)
			}
			// For update operations, show preview of what the updated file would look like
			content, err = previewUpdatedChangelog(outputPath, *latestEntry)
			if err != nil {
				logger.Error("Failed to generate preview", "error", err)
				os.Exit(1)
			}
		} else {
			// For create/regenerate operations, show the generated content
			content = changelog.FormatMarkdown(entries)
		}
		logger.Info("Dry run - showing generated content:")
		fmt.Println("\n" + strings.Repeat("=", 50))
		fmt.Println(content)
		fmt.Println(strings.Repeat("=", 50))
		logger.Success("Dry run complete - no files written")
		return
	}

	// Confirm before writing
	var confirmDetails []string
	confirmDetails = append(confirmDetails, fmt.Sprintf("%s %s", strings.Title(operation), outputPath))
	if operation == "update" {
		confirmDetails = append(confirmDetails, fmt.Sprintf("Add entry for version %s", tags[len(tags)-1].StringWithPrefix()))
	} else {
		confirmDetails = append(confirmDetails, fmt.Sprintf("Include %d version entries", len(entries)))
	}

	if !prompt.ConfirmWithDetails("Ready to generate changelog", confirmDetails, autoApprove) {
		logger.Info("Changelog generation cancelled by user")
		return
	}

	// Write changelog file
	if operation == "update" {
		// For update operations, generate the latest entry and update the file
		logger.Info("Writing changelog", "file", outputPath)
		latestEntry, err := generator.GenerateForLatestTag()
		if err != nil {
			logger.Error("Failed to generate changelog for latest tag", "error", err)
			os.Exit(1)
		}

		_, err = updateExistingChangelog(outputPath, *latestEntry)
		if err != nil {
			logger.Error("Failed to update existing changelog", "error", err)
			os.Exit(1)
		}
		logger.Success("Changelog updated successfully", "file", outputPath)
	} else {
		// For create/regenerate operations, write the generated entries
		logger.Info("Writing changelog", "file", outputPath)
		if err := changelog.WriteChangelog(outputPath, entries); err != nil {
			logger.Error("Failed to write changelog file", "file", outputPath, "error", err)
			os.Exit(1)
		}
		logger.Success("Changelog generated successfully", "file", outputPath, "entries", len(entries))
	}

	// Commit the changelog file if requested
	if commit && !dryRun {
		logger.Info("Committing changelog to git", "file", output, "user", gitUserName, "email", gitUserEmail)
		if err := commitChangelog(repo, output, gitUserName, gitUserEmail, gitCommitMessage); err != nil {
			logger.Error("Failed to commit changelog", "error", err)
			os.Exit(1)
		}
		logger.Success("Changelog committed successfully")
	}
}

// updateExistingChangelog reads existing changelog and prepends new entry
func updateExistingChangelog(path string, newEntry changelog.ChangelogEntry) ([]changelog.ChangelogEntry, error) {
	// Read existing changelog content
	existingContent, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read existing changelog: %w", err)
	}

	// Check if this version already exists
	newVersionStr := fmt.Sprintf("## [%s]", newEntry.Version.String())
	if strings.Contains(string(existingContent), newVersionStr) {
		return []changelog.ChangelogEntry{}, fmt.Errorf("version %s already exists in changelog", newEntry.Version.String())
	}

	// Generate new entry markdown
	newEntryMarkdown := changelog.FormatMarkdown([]changelog.ChangelogEntry{newEntry})

	// Extract just the entry part (without the header)
	newEntryLines := strings.Split(newEntryMarkdown, "\n")
	var entryContent []string
	inEntry := false

	for _, line := range newEntryLines {
		if strings.HasPrefix(line, "## [") {
			inEntry = true
		}
		if inEntry && line != "" {
			entryContent = append(entryContent, line)
		}
	}

	// Find where to insert the new entry in existing content
	existingLines := strings.Split(string(existingContent), "\n")
	var result []string
	inserted := false

	for _, line := range existingLines {
		if !inserted && strings.HasPrefix(line, "## [") {
			// Insert new entry before the first existing version entry
			result = append(result, entryContent...)
			result = append(result, "")
			inserted = true
		}
		result = append(result, line)
	}

	// If no existing entries found, append at the end
	if !inserted {
		result = append(result, "")
		result = append(result, entryContent...)
	}

	// Write the updated content back to file
	updatedContent := strings.Join(result, "\n")
	if err := os.WriteFile(path, []byte(updatedContent), 0644); err != nil {
		return nil, fmt.Errorf("failed to write updated changelog: %w", err)
	}

	// Return empty slice since we've already written the file
	// This signals to the caller that no further writing is needed
	return []changelog.ChangelogEntry{}, nil
}

// parseExistingChangelog parses an existing changelog and extracts version entries
func parseExistingChangelog(content string) ([]changelog.ChangelogEntry, error) {
	// For now, we'll implement a simple approach that preserves the existing content
	// by reading it as raw markdown and converting back to entries
	// This is a simplified implementation - in production, you might want a more robust parser

	lines := strings.Split(content, "\n")
	var entries []changelog.ChangelogEntry
	var currentEntry *changelog.ChangelogEntry
	var currentSection string

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Check for version header (## [version] - date)
		if strings.HasPrefix(line, "## [") && strings.Contains(line, "] - ") {
			// Save previous entry if exists
			if currentEntry != nil {
				entries = append(entries, *currentEntry)
			}

			// Parse version from header
			versionMatch := regexp.MustCompile(`## \[([^\]]+)\] - (.+)`).FindStringSubmatch(line)
			if len(versionMatch) >= 3 {
				versionStr := versionMatch[1]
				date := versionMatch[2]

				// Parse version
				if version, err := version.Parse(versionStr); err == nil {
					currentEntry = &changelog.ChangelogEntry{
						Version: version,
						Date:    date,
					}
				}
			}
			continue
		}

		// Check for section headers
		if strings.HasPrefix(line, "### ") {
			currentSection = strings.TrimPrefix(line, "### ")
			continue
		}

		// Check for commit entries (- description ([hash](...)))
		if strings.HasPrefix(line, "- ") && currentEntry != nil {
			// Parse commit from line
			commit := parseCommitFromLine(line)
			if commit != nil {
				// Add to appropriate section
				switch currentSection {
				case "Added":
					currentEntry.Added = append(currentEntry.Added, *commit)
				case "Changed":
					currentEntry.Changed = append(currentEntry.Changed, *commit)
				case "Fixed":
					currentEntry.Fixed = append(currentEntry.Fixed, *commit)
				case "Security":
					currentEntry.Security = append(currentEntry.Security, *commit)
				case "Deprecated":
					currentEntry.Deprecated = append(currentEntry.Deprecated, *commit)
				case "Removed":
					currentEntry.Removed = append(currentEntry.Removed, *commit)
				}
			}
		}
	}

	// Add the last entry
	if currentEntry != nil {
		entries = append(entries, *currentEntry)
	}

	return entries, nil
}

// parseCommitFromLine parses a commit entry from a changelog line
func parseCommitFromLine(line string) *git.ConventionalCommit {
	// Simple regex to extract commit info from changelog line
	// Format: - **scope**: description ([hash](#/hash))
	commitRegex := regexp.MustCompile(`^- (?:\*\*([^*]+)\*\*: )?(.+?) \(([a-f0-9]{8})[^)]*\)`)
	matches := commitRegex.FindStringSubmatch(line)

	if len(matches) >= 4 {
		return &git.ConventionalCommit{
			Scope:       matches[1],
			Description: matches[2],
			Hash:        matches[3],
		}
	}

	return nil
}

// previewUpdatedChangelog generates a preview of what the updated changelog would look like
func previewUpdatedChangelog(path string, newEntry changelog.ChangelogEntry) (string, error) {
	// Read existing changelog content
	existingContent, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read existing changelog: %w", err)
	}

	// Check if this version already exists
	newVersionStr := fmt.Sprintf("## [%s]", newEntry.Version.String())
	if strings.Contains(string(existingContent), newVersionStr) {
		return "", fmt.Errorf("version %s already exists in changelog", newEntry.Version.String())
	}

	// Generate new entry markdown
	newEntryMarkdown := changelog.FormatMarkdown([]changelog.ChangelogEntry{newEntry})

	// Extract just the entry part (without the header)
	newEntryLines := strings.Split(newEntryMarkdown, "\n")
	var entryContent []string
	inEntry := false

	for _, line := range newEntryLines {
		if strings.HasPrefix(line, "## [") {
			inEntry = true
		}
		if inEntry && line != "" {
			entryContent = append(entryContent, line)
		}
	}

	// Find where to insert the new entry in existing content
	existingLines := strings.Split(string(existingContent), "\n")
	var result []string
	inserted := false

	for _, line := range existingLines {
		if !inserted && strings.HasPrefix(line, "## [") {
			// Insert new entry before the first existing version entry
			result = append(result, entryContent...)
			result = append(result, "")
			inserted = true
		}
		result = append(result, line)
	}

	// If no existing entries found, append at the end
	if !inserted {
		result = append(result, "")
		result = append(result, entryContent...)
	}

	return strings.Join(result, "\n"), nil
}

// commitChangelog commits the changelog file to git with the specified configuration
func commitChangelog(repo *git.Repository, filename, userName, userEmail, message string) error {
	// Configure git user for this commit
	if err := repo.SetUserConfig(userName, userEmail); err != nil {
		return fmt.Errorf("failed to set git user config: %w", err)
	}

	// Add the changelog file to git
	if err := repo.AddFile(filename); err != nil {
		return fmt.Errorf("failed to add changelog file to git: %w", err)
	}

	// Commit the file
	if err := repo.Commit(message); err != nil {
		return fmt.Errorf("failed to commit changelog: %w", err)
	}

	return nil
}
