package services

import (
	"ship/internal/git"
	"ship/internal/support/logger"
	"ship/internal/version"
	"strings"
)

// VersionService provides version calculation operations
type VersionService struct {
	repo *git.Repository
}

// NewVersionService creates a new version service
func NewVersionService(repo *git.Repository) *VersionService {
	return &VersionService{repo: repo}
}

// CalculateNewVersion determines what the new version should be
func (vs *VersionService) CalculateNewVersion(currentVersion *version.Version, forceBump bool, bumpType string) *version.Version {
	if forceBump {
		return vs.calculateForcedBump(currentVersion, bumpType)
	}
	return vs.calculateAutomaticBump(currentVersion)
}

// calculateForcedBump creates a new version with the specified bump type
func (vs *VersionService) calculateForcedBump(currentVersion *version.Version, bumpType string) *version.Version {
	logger.Info("Forced version bump", "type", bumpType)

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
func (vs *VersionService) calculateAutomaticBump(currentVersion *version.Version) *version.Version {
	logger.Debug("Analyzing commits for automatic bump type determination")

	// Get commits since last tag
	var commits []git.Commit
	var err error

	if currentVersion.Major == 0 && currentVersion.Minor == 0 && currentVersion.Patch == 0 {
		// No previous tags, get all commits
		commits, err = vs.repo.GetCommitsSinceTag("")
	} else {
		// Get commits since last tag
		tag := currentVersion.VersionString()
		commits, err = vs.repo.GetCommitsSinceTag(tag)
		if err != nil && !strings.HasPrefix(tag, "v") {
			commits, err = vs.repo.GetCommitsSinceTag("v" + tag)
		}
	}

	if err != nil {
		logger.Error("Failed to get commits", "error", err)
		return nil
	}

	if len(commits) == 0 {
		logger.Warn("No new commits found since last tag")
		return nil
	}

	logger.Debug("Analyzing commits", "count", len(commits))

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
	logger.Debug("Determined bump type", "type", bumpType)

	return currentVersion.Bump(bumpType)
}

// HasChangesSinceTag checks if there are any commits since the given version
func (vs *VersionService) HasChangesSinceTag(currentVersion *version.Version) (bool, error) {
	var commits []git.Commit
	var err error

	if currentVersion.Major == 0 && currentVersion.Minor == 0 && currentVersion.Patch == 0 {
		// No previous tags, get all commits
		commits, err = vs.repo.GetCommitsSinceTag("")
	} else {
		// Get commits since last tag
		tag := currentVersion.VersionString()
		commits, err = vs.repo.GetCommitsSinceTag(tag)
		if err != nil && !strings.HasPrefix(tag, "v") {
			commits, err = vs.repo.GetCommitsSinceTag("v" + tag)
		}
	}

	if err != nil {
		return false, err
	}

	return len(commits) > 0, nil
}
