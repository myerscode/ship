package release

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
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
	AllowShallow  bool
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
	ChangelogUpdated bool // false for a dry run or a cancelled release
	TagCreated       bool // false for a dry run or a cancelled release
	Cancelled        bool // the user declined the confirmation; nothing was changed
}

// Deps holds the service dependencies required by ExecuteRelease. They are the concrete
// services (not interfaces), so tests exercise a real repository rather than fakes.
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

		AllowShallow: opts.AllowShallow,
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

	// git add refuses an ignored file, so the release could never commit it: stop before writing.
	if ignored, err := gitSvc.IsIgnored(opts.Changelog.Output); err != nil {
		return nil, err
	} else if ignored {
		return nil, fmt.Errorf("%s is ignored by git, so ship cannot commit it: choose another --output or remove it from your ignore rules", opts.Changelog.Output)
	}

	newVersion, versionErr := versionService.CalculateNewVersion(currentVersion, opts.Bump.Force, opts.Bump.Type, opts.Bump.CustomVersion)

	if gitSvc.IsDetachedHead() {
		logger.Warn(git.DetachedHeadWarning)
	}

	result := &ReleaseResult{
		CurrentVersion: currentVersion,
		NewVersion:     newVersion,
		ChangelogPath:  opts.Changelog.Output,
	}

	// A dry run fails the way the real release would, including "no new commits".
	if opts.DryRun {
		if versionErr != nil {
			return nil, versionErr
		}
		if err := gitSvc.EnsureTagFree(newVersion); err != nil {
			return nil, err
		}
		// Same check as a real release so CI previews fail the way the release would.
		if err := gitSvc.ValidateClean(); err != nil {
			return nil, err
		}
		// Render the changelog too, so template errors fail the dry run like the real run.
		previewPath := opts.Changelog.Output
		if !filepath.IsAbs(previewPath) {
			previewPath = filepath.Join(opts.Directory, previewPath)
		}
		operation, err := changelogService.DetermineOperation(previewPath, opts.Changelog.Regenerate)
		if err != nil {
			return nil, err
		}
		if _, err := changelogService.GeneratePreview(operation, newVersion, opts.Changelog.Template); err != nil {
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

	snapshot, err := gitSvc.SnapshotFile(opts.Changelog.Output)
	if err != nil {
		return nil, err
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
		if rerr := snapshot.Restore(); rerr != nil {
			return nil, fmt.Errorf("%w\n%s was written but could not be restored (%v); restore it by hand before retrying", err, opts.Changelog.Output, rerr)
		}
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
				"to finish by hand, run these commands:\n  %s\n  %s", err,
				commitHint(releaseCommitMessage, opts.Git), tagHint(tagName, opts.Git))
		}

		logger.Info("Creating tag", "tag", tagName)
	} else {
		logger.Info("Creating tag on changelog commit", "tag", tagName)
	}
	if err := gitSvc.CreateVersionTag(newVersion); err != nil {
		return nil, fmt.Errorf("changelog was committed but tag %s was not created: %w\n"+
			"to finish by hand, run:\n  %s", tagName, err, tagHint(tagName, opts.Git))
	}
	result.TagCreated = true

	if opts.Push {
		logger.Info("Pushing tag only (the branch is not pushed)", "tag", tagName)
		if err := gitSvc.PushVersionTag(newVersion); err != nil {
			return nil, fmt.Errorf("tag %s was created locally but pushing it failed: %w\n"+
				"to finish by hand, run:\n  git push origin %s", tagName, err, shellQuote(tagName))
		}
	}

	return result, nil
}

// identityArgs are the -c overrides ship passes to git so the hint commits and tags as ship does.
func identityArgs(id GitIdentity) []string {
	var args []string
	if id.UserName != "" {
		args = append(args, "-c", "user.name="+id.UserName)
	}
	if id.UserEmail != "" {
		args = append(args, "-c", "user.email="+id.UserEmail)
	}
	return args
}

// gitHint renders a git command line with every argument shell-quoted.
func gitHint(args ...string) string {
	quoted := []string{"git"}
	for _, a := range args {
		quoted = append(quoted, shellQuote(a))
	}
	return strings.Join(quoted, " ")
}

// tagHint is the command that creates the same annotated (and, with a key, signed) tag ship
// creates, with the same identity and signature-format overrides (see git.Service.CreateTag).
func tagHint(tagName string, id GitIdentity) string {
	args := append(git.SigningFormatArgs(id.SigningKey), identityArgs(id)...)
	args = append(args, "tag", "-a", tagName, "-m", "Release "+tagName)
	if id.SigningKey != "" {
		args = append(args, "-u", id.SigningKey)
	}
	return gitHint(args...)
}

// commitHint is the command that creates the empty release commit, with the same overrides
// ship passes (see git.Service.commitWithUser).
func commitHint(message string, id GitIdentity) string {
	args := identityArgs(id)
	if id.SigningKey != "" {
		args = append(args, git.SigningFormatArgs(id.SigningKey)...)
		args = append(args, "-c", "user.signingkey="+id.SigningKey)
	}
	args = append(args, "commit", "-m", message, "--allow-empty")
	if id.SigningKey != "" {
		args = append(args, "-S")
	}
	return gitHint(args...)
}

var shellSafe = regexp.MustCompile(`^[A-Za-z0-9._/@:+=%-]+$`)

// shellQuote quotes s for a POSIX shell, leaving plain words as they are.
func shellQuote(s string) string {
	if shellSafe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
