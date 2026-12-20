package services

import (
	"fmt"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/support/config"
	"github.com/myerscode/ship/internal/support/logger"
	"github.com/myerscode/ship/internal/version"
)

// VersionService provides version calculation operations
type VersionService struct {
	git *git.Service
}

// NewVersionService creates a new version service
func NewVersionService(gitSvc *git.Service) *VersionService {
	return &VersionService{git: gitSvc}
}

// CalculateNewVersion determines what the new version should be.
// Returns an error with a user-facing message describing why the version
// could not be determined, allowing callers to fail fast with clear feedback.
func (vs *VersionService) CalculateNewVersion(currentVersion *version.Version, forceBump bool, bumpType string, customVersion string) (*version.Version, error) {
	if forceBump {
		return vs.calculateForcedBump(currentVersion, bumpType, customVersion)
	}
	return vs.calculateAutomaticBump(currentVersion)
}

// calculateForcedBump creates a new version with the specified bump type or custom version
func (vs *VersionService) calculateForcedBump(currentVersion *version.Version, bumpType string, customVersion string) (*version.Version, error) {
	// If custom version is specified, use it
	if customVersion != "" {
		logger.Info("Using custom version", "version", customVersion)

		newVersion, err := version.Parse(customVersion)
		if err != nil {
			return nil, fmt.Errorf("invalid custom version %q: must be valid semantic version (e.g., 2025.1.0): %w", customVersion, err)
		}

		if !newVersion.IsGreaterThan(currentVersion) {
			return nil, fmt.Errorf("custom version %s must be greater than current version %s", customVersion, currentVersion.String())
		}

		return newVersion, nil
	}

	// Otherwise use bump type
	logger.Info("Forced version bump", "type", bumpType)

	switch bumpType {
	case "major":
		return currentVersion.Bump(version.BumpMajor), nil
	case "minor":
		return currentVersion.Bump(version.BumpMinor), nil
	case "patch":
		// A patch step from a pre-release is its graduation (2.0.0-rc.1 -> 2.0.0), not 2.0.1.
		if currentVersion.PreRelease != "" {
			return graduate(currentVersion), nil
		}
		return currentVersion.Bump(version.BumpPatch), nil
	default:
		return nil, fmt.Errorf("invalid bump type %q: must be one of major, minor, patch", bumpType)
	}
}

// calculateAutomaticBump analyzes commits to determine the appropriate bump type
func (vs *VersionService) calculateAutomaticBump(currentVersion *version.Version) (*version.Version, error) {
	logger.Debug("Analyzing commits for automatic bump type determination")

	commits, err := vs.git.GetCommitsSinceVersion(currentVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to get commits since %s: %w", currentVersion.String(), err)
	}

	if len(commits) == 0 {
		// Nothing new since a pre-release: promote it to its final.
		if currentVersion.PreRelease != "" {
			return graduate(currentVersion), nil
		}
		return nil, fmt.Errorf("no new commits found since %s", currentVersion.String())
	}

	logger.Debug("Analyzing commits", "count", len(commits))

	// Parse conventional commits
	var conventionalCommits []git.ConventionalCommit
	for _, commit := range commits {
		conventionalCommit := git.ParseConventionalCommit(commit)
		conventionalCommits = append(conventionalCommits, *conventionalCommit)

		logger.Debug("Parsed commit",
			"hash", commit.ShortHash(),
			"type", conventionalCommit.Type,
			"breaking", conventionalCommit.Breaking,
			"message", commit.Message)
	}

	bumpCfg := config.BumpTypes()
	bumpType := git.DetermineBumpType(conventionalCommits, bumpCfg.Major, bumpCfg.Minor, bumpCfg.Patch)
	logger.Debug("Determined bump type", "type", bumpType)

	// A pre-release already carries a bump (2.0.0-rc.1 is a major, 1.2.0-rc.1 a minor): a
	// change no bigger than that graduates it to its final. A breaking change still bumps major.
	if currentVersion.PreRelease != "" && bumpType != version.BumpMajor && bumpRank(bumpType) <= impliedRank(currentVersion) {
		return graduate(currentVersion), nil
	}

	return currentVersion.Bump(bumpType), nil
}

// HasChangesSinceTag checks if there are any commits since the given version.
func (vs *VersionService) HasChangesSinceTag(currentVersion *version.Version) (bool, error) {
	commits, err := vs.git.GetCommitsSinceVersion(currentVersion)
	if err != nil {
		return false, err
	}
	return len(commits) > 0, nil
}

// graduate returns the final release of a pre-release version.
func graduate(v *version.Version) *version.Version {
	return &version.Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch}
}

func bumpRank(bumpType string) int {
	switch bumpType {
	case version.BumpMajor:
		return 3
	case version.BumpMinor:
		return 2
	}
	return 1
}

// impliedRank is the bump level a version's core already represents: X.0.0 a major,
// X.Y.0 a minor, X.Y.Z a patch.
func impliedRank(v *version.Version) int {
	switch {
	case v.Minor == 0 && v.Patch == 0:
		return 3
	case v.Patch == 0:
		return 2
	}
	return 1
}
