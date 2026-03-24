package release

import (
	"fmt"

	"ship/internal/git"
	"ship/internal/services"
	"ship/internal/support/logger"
	"ship/internal/version"
)

// ReleaseOptions contains all the options for a release operation
type ReleaseOptions struct {
	Directory     string
	Push          bool
	ForceBump     bool
	BumpType      string
	CustomVersion string
	Output        string
	Regenerate    bool
	Commit        bool
	AutoApprove   bool
	DryRun        bool
	GitUserName   string
	GitUserEmail  string
	GitMessage    string
	ReleaseCommit bool
	SigningKey    string
}

// ReleaseResult contains the results of a release operation
type ReleaseResult struct {
	CurrentVersion   *version.Version
	NewVersion       *version.Version
	ChangelogPath    string
	ChangelogUpdated bool
	TagCreated       bool
}

// ExecuteRelease performs a complete release operation
func ExecuteRelease(opts ReleaseOptions) (*ReleaseResult, error) {
	// Initialize services
	gitSvc := git.NewService(git.Config{
		Path:       opts.Directory,
		SigningKey: opts.SigningKey,
	})
	versionService := services.NewVersionService(gitSvc)
	changelogService := services.NewChangelogService(gitSvc)
	confirmationService := services.NewConfirmationService()

	// Get current version
	currentVersion, err := gitSvc.GetCurrentVersion()
	if err != nil {
		return nil, err
	}

	// Determine new version
	newVersion := versionService.CalculateNewVersion(currentVersion, opts.ForceBump, opts.BumpType, opts.CustomVersion)

	result := &ReleaseResult{
		CurrentVersion: currentVersion,
		NewVersion:     newVersion,
		ChangelogPath:  opts.Output,
	}

	// If this is a dry run, return early (even if no changes)
	if opts.DryRun {
		return result, nil
	}

	// For actual release, fail if no changes and not force-bump
	if newVersion == nil {
		return nil, fmt.Errorf("no changes found since last tag. Use --force-bump to create a release anyway")
	}

	// Check if repository is clean
	if err := gitSvc.ValidateClean(); err != nil {
		return nil, err
	}

	// Confirm the release action (release always commits changelog)
	if !confirmationService.ConfirmReleaseAction(
		currentVersion.VersionString(),
		newVersion.VersionString(),
		opts.Push,
		true, // Always commit in release
		opts.Output,
		opts.ReleaseCommit,
		opts.AutoApprove,
	) {
		return result, nil
	}

	// Update changelog for the new version
	operation, err := changelogService.DetermineOperation(opts.Output, opts.Regenerate)
	if err != nil {
		return nil, err
	}

	if err := changelogService.ExecuteOperationForUpcomingVersion(operation, newVersion); err != nil {
		return nil, err
	}
	result.ChangelogUpdated = true

	// Always commit the changelog in release mode
	changelogCommitMessage := fmt.Sprintf("chore: update changelog for %s", newVersion.StringWithPrefix()) // keep prefix for creation
	logger.Info("Committing changelog", "file", opts.Output)
	if err := gitSvc.CommitFile(opts.Output, opts.GitUserName, opts.GitUserEmail, changelogCommitMessage); err != nil {
		return nil, err
	}

	if opts.ReleaseCommit {
		// Create an empty release commit and tag it
		releaseCommitMessage := fmt.Sprintf("%s release", newVersion.StringWithPrefix()) // keep prefix for creation
		if opts.GitMessage != "" {
			releaseCommitMessage = opts.GitMessage
		}

		logger.Info("Creating release commit", "message", releaseCommitMessage)
		if err := gitSvc.CommitEmptyWithUser(opts.GitUserName, opts.GitUserEmail, releaseCommitMessage); err != nil {
			return nil, err
		}

		// Create the tag on the release commit
		logger.Info("Creating tag", "tag", newVersion.StringWithPrefix())
		if err := gitSvc.CreateVersionTag(newVersion); err != nil {
			return nil, err
		}
	} else {
		// Tag the changelog commit directly
		logger.Info("Creating tag on changelog commit", "tag", newVersion.StringWithPrefix())
		if err := gitSvc.CreateVersionTag(newVersion); err != nil {
			return nil, err
		}
	}
	result.TagCreated = true

	// Push the tag if requested
	if opts.Push {
		if err := gitSvc.PushVersionTag(newVersion); err != nil {
			return nil, err
		}
	}

	return result, nil
}
