package release

import (
	"shipit/internal/services"
	"shipit/internal/version"
)

// ReleaseOptions contains all the options for a release operation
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
	repoService := services.NewRepositoryService(opts.Directory)
	versionService := services.NewVersionService(repoService.Repository())
	changelogService := services.NewChangelogService(repoService.Repository())
	confirmationService := services.NewConfirmationService()

	// Get current version
	currentVersion, err := repoService.GetCurrentVersion()
	if err != nil {
		return nil, err
	}

	// Determine new version
	newVersion := versionService.CalculateNewVersion(currentVersion, opts.ForceBump, opts.BumpType)
	if newVersion == nil {
		return nil, err
	}

	result := &ReleaseResult{
		CurrentVersion: currentVersion,
		NewVersion:     newVersion,
		ChangelogPath:  opts.Output,
	}

	// If this is a dry run, return early
	if opts.DryRun {
		return result, nil
	}

	// Check if repository is clean
	if err := repoService.ValidateClean(); err != nil {
		return nil, err
	}

	// Confirm the release action
	if !confirmationService.ConfirmReleaseAction(
		currentVersion.StringWithPrefix(),
		newVersion.StringWithPrefix(),
		opts.Push,
		opts.Commit,
		opts.Output,
		opts.AutoApprove,
	) {
		return result, nil
	}

	// Update changelog first
	operation, err := changelogService.DetermineOperation(opts.Output, opts.Regenerate)
	if err != nil {
		return nil, err
	}

	if err := changelogService.ExecuteOperation(operation); err != nil {
		return nil, err
	}
	result.ChangelogUpdated = true

	// Commit changelog if requested
	if opts.Commit {
		if err := repoService.CommitFile(opts.Output, opts.GitUserName, opts.GitUserEmail, opts.GitMessage); err != nil {
			return nil, err
		}
	}

	// Create the tag
	if err := repoService.CreateTag(newVersion); err != nil {
		return nil, err
	}
	result.TagCreated = true

	// Push the tag if requested
	if opts.Push {
		if err := repoService.PushTag(newVersion); err != nil {
			return nil, err
		}
	}

	return result, nil
}
