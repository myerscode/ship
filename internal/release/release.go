package release

import (
	"fmt"
	"path/filepath"
	"text/template"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/services"
	"github.com/myerscode/ship/internal/support/config"
	"github.com/myerscode/ship/internal/support/logger"
	"github.com/myerscode/ship/internal/support/prompt"
	"github.com/myerscode/ship/internal/version"
)

// GitIdentity holds the git user configuration for commits and tags.
type GitIdentity struct {
	UserName   string
	UserEmail  string
	SigningKey string
}

// BumpOpts holds version-bump-related options.
type BumpOpts struct {
	Force         bool
	Type          string
	CustomVersion string
}

// ChangelogOpts holds changelog-related options.
type ChangelogOpts struct {
	Output     string
	Regenerate bool
	GitMessage string
	Template   *template.Template // nil uses the default template
}

// ReleaseOptions contains all the options for a release operation.
type ReleaseOptions struct {
	Directory     string
	Push          bool
	AutoApprove   bool
	DryRun        bool
	ReleaseCommit bool
	Git           GitIdentity
	Bump          BumpOpts
	Changelog     ChangelogOpts
}

// ReleaseResult contains the results of a release operation
type ReleaseResult struct {
	CurrentVersion   *version.Version
	NewVersion       *version.Version
	ChangelogPath    string
	ChangelogUpdated bool
	TagCreated       bool
	Cancelled        bool // the user declined the confirmation; nothing was changed
}

// Deps holds the service dependencies required by ExecuteRelease.
// Constructing this explicitly allows callers to substitute fakes for testing.
type Deps struct {
	Git              *git.Service
	VersionService   *services.VersionService
	ChangelogService *services.ChangelogService
}

// NewDeps creates the default production dependencies from the given options.
func NewDeps(opts ReleaseOptions) *Deps {
	gitSvc := git.NewService(git.Config{
		Path:       opts.Directory,
		SigningKey: opts.Git.SigningKey,
		UserName:   opts.Git.UserName,
		UserEmail:  opts.Git.UserEmail,
	})
	return &Deps{
		Git:              gitSvc,
		VersionService:   services.NewVersionService(gitSvc),
		ChangelogService: services.NewChangelogService(gitSvc, config.ChangelogTypes()),
	}
}

// ExecuteRelease performs a complete release operation using the provided dependencies.
func ExecuteRelease(opts ReleaseOptions, deps *Deps) (*ReleaseResult, error) {
	gitSvc := deps.Git
	versionService := deps.VersionService
	changelogService := deps.ChangelogService

	currentVersion, err := gitSvc.GetCurrentVersion()
	if err != nil {
		return nil, err
	}

	newVersion, versionErr := versionService.CalculateNewVersion(currentVersion, opts.Bump.Force, opts.Bump.Type, opts.Bump.CustomVersion)

	result := &ReleaseResult{
		CurrentVersion: currentVersion,
		NewVersion:     newVersion,
		ChangelogPath:  opts.Changelog.Output,
	}

	// A dry run previews even when there is nothing to release, but still
	// reports real failures (e.g. an invalid --type).
	if opts.DryRun {
		if versionErr != nil && !(!opts.Bump.Force && noNewCommits(versionService, currentVersion)) {
			return nil, versionErr
		}
		if newVersion != nil {
			if err := gitSvc.EnsureTagFree(newVersion); err != nil {
				return nil, err
			}
		}
		// Same check as a real release so CI previews fail the way the release would.
		if err := gitSvc.ValidateClean(); err != nil {
			return nil, err
		}
		return result, nil
	}

	// For actual release, fail if version calculation failed
	if versionErr != nil {
		return nil, versionErr
	}

	if err := gitSvc.EnsureTagFree(newVersion); err != nil {
		return nil, err
	}

	if err := gitSvc.ValidateClean(); err != nil {
		return nil, err
	}

	var releaseDetails []string
	releaseDetails = append(releaseDetails, fmt.Sprintf("Bump version: %s → %s", currentVersion.String(), newVersion.String()))
	releaseDetails = append(releaseDetails, fmt.Sprintf("Update changelog: %s", opts.Changelog.Output))
	releaseDetails = append(releaseDetails, "Commit changelog to git")
	if opts.ReleaseCommit {
		releaseDetails = append(releaseDetails, "Create empty release commit")
		releaseDetails = append(releaseDetails, fmt.Sprintf("Tag release commit: %s", newVersion.StringWithPrefix()))
	} else {
		releaseDetails = append(releaseDetails, fmt.Sprintf("Tag changelog commit: %s", newVersion.StringWithPrefix()))
	}
	if opts.Push {
		releaseDetails = append(releaseDetails, "Push tag to remote (the branch is not pushed)")
	}
	confirmed, err := prompt.ConfirmWithDetails("Ready to create release", releaseDetails, opts.AutoApprove)
	if err != nil {
		return nil, err
	}
	if !confirmed {
		result.Cancelled = true
		return result, nil
	}

	// The changelog lives in the repository, not the cwd; git receives the path as given (relative to the repo via -C).
	changelogPath := opts.Changelog.Output
	if !filepath.IsAbs(changelogPath) {
		changelogPath = filepath.Join(opts.Directory, changelogPath)
	}

	operation, err := changelogService.DetermineOperation(changelogPath, opts.Changelog.Regenerate)
	if err != nil {
		return nil, err
	}

	if err := changelogService.ExecuteOperation(operation, newVersion, opts.Changelog.Template); err != nil {
		return nil, err
	}
	result.ChangelogUpdated = true

	changelogCommitMessage := fmt.Sprintf("chore: update changelog for %s", newVersion.StringWithPrefix())
	logger.Info("Committing changelog", "file", opts.Changelog.Output)
	if err := gitSvc.Commit(opts.Changelog.Output, opts.Git.UserName, opts.Git.UserEmail, changelogCommitMessage); err != nil {
		// Leave the tree as it was, otherwise the dirty-tree check blocks the next run.
		if rerr := gitSvc.RestoreFile(opts.Changelog.Output); rerr != nil {
			return nil, fmt.Errorf("%w\n%s was written but could not be restored (%v); restore it by hand before retrying", err, opts.Changelog.Output, rerr)
		}
		result.ChangelogUpdated = false
		return nil, fmt.Errorf("%w\n%s was restored to its pre-release state; fix the problem and run the release again", err, opts.Changelog.Output)
	}

	tagName := newVersion.StringWithPrefix()

	if opts.ReleaseCommit {
		releaseCommitMessage := fmt.Sprintf("%s release", tagName)
		if opts.Changelog.GitMessage != "" {
			releaseCommitMessage = opts.Changelog.GitMessage
		}

		logger.Info("Creating release commit", "message", releaseCommitMessage)
		if err := gitSvc.CommitEmpty(opts.Git.UserName, opts.Git.UserEmail, releaseCommitMessage); err != nil {
			return nil, fmt.Errorf("changelog was committed but the release commit failed: %w\n"+
				"to finish by hand, run: git commit --allow-empty -m %q && git tag %s", err, releaseCommitMessage, tagName)
		}

		logger.Info("Creating tag", "tag", tagName)
	} else {
		logger.Info("Creating tag on changelog commit", "tag", tagName)
	}
	if err := gitSvc.CreateVersionTag(newVersion); err != nil {
		return nil, fmt.Errorf("changelog was committed but tag %s was not created: %w\n"+
			"to finish by hand, run: git tag %s", tagName, err, tagName)
	}
	result.TagCreated = true

	if opts.Push {
		logger.Info("Pushing tag only (the branch is not pushed)", "tag", tagName)
		if err := gitSvc.PushVersionTag(newVersion); err != nil {
			return nil, fmt.Errorf("tag %s was created locally but pushing it failed: %w\n"+
				"to finish by hand, run: git push origin %s", tagName, err, tagName)
		}
	}

	return result, nil
}

// noNewCommits reports whether the automatic bump failed only because nothing was committed since the current version.
func noNewCommits(vs *services.VersionService, current *version.Version) bool {
	changed, err := vs.HasChangesSinceTag(current)
	return err == nil && !changed
}
