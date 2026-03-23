package services

import (
	"fmt"

	"ship/internal/git"
	"ship/internal/support/logger"
	"ship/internal/version"
)

// RepositoryService provides common repository operations
type RepositoryService struct {
	repo *git.Repository
}

// NewRepositoryService creates a new repository service
func NewRepositoryService(directory string, signingKey string) *RepositoryService {
	repo := git.NewRepository(directory)
	repo.SigningKey = signingKey
	return &RepositoryService{
		repo: repo,
	}
}

// Repository returns the underlying git repository
func (rs *RepositoryService) Repository() *git.Repository {
	return rs.repo
}

// ValidateClean checks if the repository is in a clean state
func (rs *RepositoryService) ValidateClean() error {
	clean, err := rs.repo.IsClean()
	if err != nil {
		return fmt.Errorf("failed to check repository status: %w", err)
	}
	if !clean {
		return fmt.Errorf("repository has uncommitted changes. Please commit or stash changes before proceeding")
	}
	return nil
}

// GetCurrentVersion gets the current version from the latest tag
func (rs *RepositoryService) GetCurrentVersion() (*version.Version, error) {
	currentVersion, err := rs.repo.GetLatestTag()
	if err != nil {
		logger.Warn("No existing version tags found, starting from v0.0.0", "error", err)
		return version.New(0, 0, 0), nil
	}
	logger.Debug("Current version", "version", currentVersion.VersionString())
	return currentVersion, nil
}

// GetAllTags gets all tags from the repository
func (rs *RepositoryService) GetAllTags() ([]*version.Version, error) {
	tags, err := rs.repo.GetAllTags()
	if err != nil {
		return nil, fmt.Errorf("failed to get repository tags: %w", err)
	}

	if len(tags) == 0 {
		return nil, fmt.Errorf("no tags found in repository. Create some tags first using 'shipit bump'")
	}

	logger.Debug("Found tags", "count", len(tags))
	return tags, nil
}

// CreateTag creates a new version tag
func (rs *RepositoryService) CreateTag(newVersion *version.Version) error {
	tagName := newVersion.StringWithPrefix() // keep prefix for creation
	message := fmt.Sprintf("Release %s", tagName)

	if err := rs.repo.CreateTag(tagName, message); err != nil {
		return fmt.Errorf("failed to create tag %s: %w", tagName, err)
	}

	return nil
}

// PushTag pushes a tag to the remote repository
func (rs *RepositoryService) PushTag(newVersion *version.Version) error {
	tagName := newVersion.StringWithPrefix() // keep prefix for creation

	if err := rs.repo.PushTag(tagName); err != nil {
		return fmt.Errorf("failed to push tag %s: %w", tagName, err)
	}

	logger.Debug("Tag pushed to remote", "tag", tagName)
	return nil
}

// CommitFile commits a file to git with the specified configuration
func (rs *RepositoryService) CommitFile(filename, userName, userEmail, message string) error {
	// Configure git user for this commit
	if err := rs.repo.SetUserConfig(userName, userEmail); err != nil {
		return fmt.Errorf("failed to set git user config: %w", err)
	}

	// Add the file to git
	if err := rs.repo.AddFile(filename); err != nil {
		return fmt.Errorf("failed to add file to git: %w", err)
	}

	// Commit the file
	if err := rs.repo.Commit(message); err != nil {
		return fmt.Errorf("failed to commit file: %w", err)
	}

	return nil
}

// CommitEmpty creates an empty commit with the specified configuration
func (rs *RepositoryService) CommitEmpty(userName, userEmail, message string) error {
	// Configure git user for this commit
	if err := rs.repo.SetUserConfig(userName, userEmail); err != nil {
		return fmt.Errorf("failed to set git user config: %w", err)
	}

	// Create empty commit
	if err := rs.repo.CommitEmpty(message); err != nil {
		return fmt.Errorf("failed to create empty commit: %w", err)
	}

	return nil
}

// TagCommitInfo represents commit information for a tag
type TagCommitInfo struct {
	Hash   string
	Author string
}

// GetTagCommitInfo gets commit information for a specific tag
func (rs *RepositoryService) GetTagCommitInfo(tagName string) (*git.Commit, error) {
	commit, err := rs.repo.GetTagCommitInfo(tagName)
	if err != nil {
		return nil, fmt.Errorf("failed to get commit info for tag %s: %w", tagName, err)
	}
	return commit, nil
}
