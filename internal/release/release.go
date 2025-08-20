package release

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"shipit/internal/changelog"
	"shipit/internal/git"
	"shipit/internal/support/logger"
	"shipit/internal/version"
)

// ReleaseOptions contains all the options for a release
type ReleaseOptions struct {
	Directory    string
	Push         bool
	ForceBump    bool
	BumpType     string
	Output       string
	Regenerate   bool
	Commit       bool
	AutoApprove  bool
	DryRun       bool
	GitUserName  string
	GitUserEmail string
	GitMessage   string
}

// ReleaseResult contains the result of a release operation
type ReleaseResult struct {
	CurrentVersion   *version.Version
	NewVersion       *version.Version
	ChangelogPath    string
	TagCreated       bool
	ChangelogUpdated bool
}

// ExecuteRelease performs a complete release workflow
func ExecuteRelease(opts ReleaseOptions) (*ReleaseResult, error) {
	repo := git.NewRepository(opts.Directory)

	// Step 1: Determine the new version
	currentVersion, newVersion, err := calculateNewVersion(repo, opts.ForceBump, opts.BumpType)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate new version: %w", err)
	}

	// Check if there are any changes to release
	if newVersion == nil || newVersion.String() == currentVersion.String() {
		logger.Warn("No changes found since last tag", "current-version", currentVersion.StringWithPrefix())
		if !opts.ForceBump {
			logger.Info("Use --force-bump to create a release anyway")
			return &ReleaseResult{
				CurrentVersion: currentVersion,
				NewVersion:     currentVersion,
			}, nil
		}
		// If force bump is enabled, calculate the forced version
		newVersion = calculateForcedBump(currentVersion, opts.BumpType)
		logger.Info("Forced version bump", "type", opts.BumpType, "new-version", newVersion.StringWithPrefix())
	}

	result := &ReleaseResult{
		CurrentVersion: currentVersion,
		NewVersion:     newVersion,
		ChangelogPath:  filepath.Join(opts.Directory, opts.Output),
	}

	if opts.DryRun {
		return result, nil
	}

	// Step 2: Update changelog with the new version
	if err := updateChangelogForVersion(repo, newVersion, opts); err != nil {
		return result, fmt.Errorf("failed to update changelog: %w", err)
	}
	result.ChangelogUpdated = true

	// Step 3: Create the version tag
	if err := createVersionTag(repo, newVersion, opts.Push); err != nil {
		return result, fmt.Errorf("failed to create version tag: %w", err)
	}
	result.TagCreated = true

	return result, nil
}

// calculateNewVersion determines what the new version should be
func calculateNewVersion(repo *git.Repository, forceBump bool, bumpType string) (*version.Version, *version.Version, error) {
	// Get current version
	currentVersion, err := repo.GetLatestTag()
	if err != nil {
		logger.Warn("No existing version tags found, starting from v0.0.0", "error", err)
		currentVersion = version.New(0, 0, 0)
	}

	var newVersion *version.Version

	if forceBump {
		// Force specific bump type
		newVersion = calculateForcedBump(currentVersion, bumpType)
		logger.Info("Forced version bump", "type", bumpType)
	} else {
		// Analyze conventional commits
		newVersion = calculateAutomaticBump(repo, currentVersion)
	}

	return currentVersion, newVersion, nil
}

// calculateForcedBump creates a new version with the specified bump type
func calculateForcedBump(currentVersion *version.Version, bumpType string) *version.Version {
	switch bumpType {
	case "major":
		return currentVersion.Bump(version.BumpMajor)
	case "minor":
		return currentVersion.Bump(version.BumpMinor)
	case "patch":
		return currentVersion.Bump(version.BumpPatch)
	default:
		logger.Error("Invalid bump type. Must be one of: major, minor, patch", "provided", bumpType)
		return nil
	}
}

// calculateAutomaticBump analyzes commits to determine the appropriate bump type
func calculateAutomaticBump(repo *git.Repository, currentVersion *version.Version) *version.Version {
	logger.Debug("Analyzing commits for automatic bump type determination")

	// Get commits since last tag
	var commits []git.Commit
	var err error

	if currentVersion.Major == 0 && currentVersion.Minor == 0 && currentVersion.Patch == 0 {
		// No previous tags, get all commits
		commits, err = repo.GetCommitsSinceTag("")
	} else {
		// Get commits since last tag
		commits, err = repo.GetCommitsSinceTag(currentVersion.StringWithPrefix())
	}

	if err != nil {
		logger.Error("Failed to get commits", "error", err)
		return nil
	}

	if len(commits) == 0 {
		logger.Warn("No new commits found since last tag")
		return nil
	}

	logger.Info("Analyzing commits", "count", len(commits))

	// Parse conventional commits
	var conventionalCommits []git.ConventionalCommit
	for _, commit := range commits {
		conventionalCommit := git.ParseConventionalCommit(commit)
		conventionalCommits = append(conventionalCommits, *conventionalCommit)

		logger.Debug("Parsed commit",
			"hash", commit.Hash[:8],
			"type", conventionalCommit.Type,
			"breaking", conventionalCommit.Breaking,
			"message", commit.Message)
	}

	// Determine bump type
	bumpType := git.DetermineBumpType(conventionalCommits)
	logger.Info("Determined bump type", "type", bumpType)

	return currentVersion.Bump(bumpType)
}

// updateChangelogForVersion updates the changelog with an entry for the specified version
func updateChangelogForVersion(repo *git.Repository, newVersion *version.Version, opts ReleaseOptions) error {
	generator := changelog.NewGenerator(repo)
	outputPath := filepath.Join(opts.Directory, opts.Output)

	if opts.Regenerate || !changelog.FileExists(outputPath) {
		// Generate full changelog including the new version
		entries, err := generator.GenerateForAllTags()
		if err != nil {
			return fmt.Errorf("failed to generate full changelog: %w", err)
		}

		// Add entry for the new version (commits since last tag)
		newEntry, err := generateEntryForVersion(repo, newVersion)
		if err != nil {
			return fmt.Errorf("failed to generate entry for new version: %w", err)
		}

		// Insert the new entry at the beginning
		if newEntry != nil {
			entries = append([]changelog.ChangelogEntry{*newEntry}, entries...)
		}

		// Write the complete changelog
		if err := changelog.WriteChangelog(outputPath, entries); err != nil {
			return fmt.Errorf("failed to write changelog: %w", err)
		}
	} else {
		// Update existing changelog with new version entry
		newEntry, err := generateEntryForVersion(repo, newVersion)
		if err != nil {
			return fmt.Errorf("failed to generate entry for new version: %w", err)
		}

		if newEntry != nil {
			if err := updateExistingChangelog(outputPath, *newEntry); err != nil {
				return fmt.Errorf("failed to update existing changelog: %w", err)
			}
		}
	}

	// Commit the changelog if requested
	if opts.Commit {
		if err := commitChangelog(repo, opts.Output, opts.GitUserName, opts.GitUserEmail, opts.GitMessage); err != nil {
			return fmt.Errorf("failed to commit changelog: %w", err)
		}
		logger.Info("Changelog committed to git", "file", opts.Output)
	}

	return nil
}

// generateEntryForVersion creates a changelog entry for the specified version
func generateEntryForVersion(repo *git.Repository, newVersion *version.Version) (*changelog.ChangelogEntry, error) {
	// Get the current latest tag to determine what commits to include
	currentVersion, err := repo.GetLatestTag()
	if err != nil {
		// No existing tags, include all commits
		currentVersion = version.New(0, 0, 0)
	}

	// Get commits since the current version
	var commits []git.Commit
	if currentVersion.Major == 0 && currentVersion.Minor == 0 && currentVersion.Patch == 0 {
		commits, err = repo.GetCommitsSinceTag("")
	} else {
		commits, err = repo.GetCommitsSinceTag(currentVersion.StringWithPrefix())
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get commits since %s: %w", currentVersion.StringWithPrefix(), err)
	}

	if len(commits) == 0 {
		// No new commits, no entry needed
		return nil, nil
	}

	// Parse conventional commits
	var conventionalCommits []git.ConventionalCommit
	for _, commit := range commits {
		conventionalCommit := git.ParseConventionalCommit(commit)
		conventionalCommits = append(conventionalCommits, *conventionalCommit)
	}

	// Create the changelog entry
	entry := changelog.ChangelogEntry{
		Version: newVersion,
		Date:    time.Now().Format("January 2, 2006"),
	}

	// Categorize commits
	for _, commit := range conventionalCommits {
		switch {
		case commit.Breaking:
			entry.Changed = append(entry.Changed, commit)
		case commit.Type == "feat":
			entry.Added = append(entry.Added, commit)
		case commit.Type == "fix":
			entry.Fixed = append(entry.Fixed, commit)
		case commit.Type == "perf":
			entry.Changed = append(entry.Changed, commit)
		case commit.Type == "security":
			entry.Security = append(entry.Security, commit)
		case commit.Type == "refactor":
			entry.Changed = append(entry.Changed, commit)
		default:
			// Skip non-user-facing changes (docs, chore, etc.)
			continue
		}
	}

	return &entry, nil
}

// createVersionTag creates and optionally pushes a version tag
func createVersionTag(repo *git.Repository, newVersion *version.Version, push bool) error {
	tagName := newVersion.StringWithPrefix()
	message := fmt.Sprintf("Release %s", tagName)

	// Create tag
	if err := repo.CreateTag(tagName, message); err != nil {
		return fmt.Errorf("failed to create tag %s: %w", tagName, err)
	}

	// Push tag if requested
	if push {
		if err := repo.PushTag(tagName); err != nil {
			return fmt.Errorf("failed to push tag %s: %w", tagName, err)
		}
		logger.Info("Tag pushed to remote", "tag", tagName)
	}

	return nil
}

// updateExistingChangelog reads existing changelog and prepends new entry
func updateExistingChangelog(path string, newEntry changelog.ChangelogEntry) error {
	// Read existing changelog content
	existingContent, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read existing changelog: %w", err)
	}

	// Check if this version already exists
	newVersionStr := fmt.Sprintf("## [%s]", newEntry.Version.String())
	if strings.Contains(string(existingContent), newVersionStr) {
		return fmt.Errorf("version %s already exists in changelog", newEntry.Version.String())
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
		return fmt.Errorf("failed to write updated changelog: %w", err)
	}

	return nil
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
