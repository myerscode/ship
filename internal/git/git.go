package git

import (
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strings"

	"ship/internal/version"
)

// CommitConfig represents git commit configuration
type CommitConfig struct {
	UserName   string
	UserEmail  string
	Message    string
	SigningKey string
}

// DefaultCommitConfig returns the default git commit configuration
func DefaultCommitConfig() CommitConfig {
	return CommitConfig{
		UserName:   "Ship Bot",
		UserEmail:  "ship@localhost",
		Message:    "docs: update CHANGELOG.md",
		SigningKey: "",
	}
}

// Repository represents a git repository
type Repository struct {
	Path       string
	SigningKey string
}

// Commit represents a git commit
type Commit struct {
	Hash        string
	Message     string
	Author      string
	AuthorEmail string
	Date        string
}

// ConventionalCommit represents a parsed conventional commit
type ConventionalCommit struct {
	Type        string
	Scope       string
	Description string
	Body        string
	Footer      string
	Breaking    bool
	Hash        string
	Author      string
	AuthorEmail string
	Date        string
}

var (
	// Conventional commit regex pattern
	conventionalCommitRegex = regexp.MustCompile(`^(\w+)(?:\(([^)]+)\))?(!)?:\s*(.+)(?:\n\n([\s\S]*?))?(?:\n\n([\s\S]+))?$`)
)

// NewRepository creates a new Repository instance
func NewRepository(path string) *Repository {
	return &Repository{Path: path}
}

// GetLatestTag returns the latest semantic version tag
func (r *Repository) GetLatestTag() (*version.Version, error) {
	cmd := exec.Command("git", "-C", r.Path, "tag", "-l", "--sort=-version:refname")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %w", err)
	}

	tags := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(tags) == 0 || tags[0] == "" {
		return nil, fmt.Errorf("no tags found")
	}

	// Find the first valid semantic version tag
	for _, tag := range tags {
		if version.IsValid(tag) {
			return version.Parse(tag)
		}
	}

	return nil, fmt.Errorf("no valid semantic version tags found")
}

// GetCommitsSinceTag returns commits since the specified tag
func (r *Repository) GetCommitsSinceTag(tag string) ([]Commit, error) {
	var cmd *exec.Cmd
	if tag == "" {
		// Get all commits if no tag specified
		cmd = exec.Command("git", "-C", r.Path, "log", "--pretty=format:%H|%s|%an|%ae|%ad", "--date=short")
	} else {
		// Get commits since tag
		cmd = exec.Command("git", "-C", r.Path, "log", fmt.Sprintf("%s..HEAD", tag), "--pretty=format:%H|%s|%an|%ae|%ad", "--date=short")
	}

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get commits: %w", err)
	}

	if strings.TrimSpace(string(output)) == "" {
		return []Commit{}, nil
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	commits := make([]Commit, 0, len(lines))

	for _, line := range lines {
		parts := strings.Split(line, "|")
		if len(parts) >= 5 {
			commits = append(commits, Commit{
				Hash:        parts[0],
				Message:     parts[1],
				Author:      parts[2],
				AuthorEmail: parts[3],
				Date:        parts[4],
			})
		}
	}

	return commits, nil
}

// CreateTag creates a new git tag
func (r *Repository) CreateTag(tagName, message string) error {
	args := []string{"-C", r.Path, "tag", "-a", tagName, "-m", message}
	if r.SigningKey != "" {
		args = append(args, "-u", r.SigningKey)
	}
	cmd := exec.Command("git", args...)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create tag %s: %w", tagName, err)
	}
	return nil
}

// PushTag pushes a tag to the remote repository
func (r *Repository) PushTag(tagName string) error {
	cmd := exec.Command("git", "-C", r.Path, "push", "origin", tagName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to push tag %s: %w", tagName, err)
	}
	return nil
}

// GetCurrentBranch returns the current git branch
func (r *Repository) GetCurrentBranch() (string, error) {
	cmd := exec.Command("git", "-C", r.Path, "branch", "--show-current")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// IsClean returns true if the repository has no uncommitted changes
func (r *Repository) IsClean() (bool, error) {
	cmd := exec.Command("git", "-C", r.Path, "status", "--porcelain")
	output, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("failed to check repository status: %w", err)
	}
	return strings.TrimSpace(string(output)) == "", nil
}

// ParseConventionalCommit parses a commit message into a ConventionalCommit
func ParseConventionalCommit(commit Commit) *ConventionalCommit {
	matches := conventionalCommitRegex.FindStringSubmatch(commit.Message)
	if matches == nil {
		// Not a conventional commit, return basic structure
		return &ConventionalCommit{
			Type:        "other",
			Description: commit.Message,
			Hash:        commit.Hash,
			Author:      commit.Author,
			AuthorEmail: commit.AuthorEmail,
			Date:        commit.Date,
		}
	}

	conventionalCommit := &ConventionalCommit{
		Type:        matches[1],
		Scope:       matches[2],
		Breaking:    matches[3] == "!",
		Description: matches[4],
		Hash:        commit.Hash,
		Author:      commit.Author,
		AuthorEmail: commit.AuthorEmail,
		Date:        commit.Date,
	}

	if len(matches) > 5 && matches[5] != "" {
		conventionalCommit.Body = matches[5]
	}

	if len(matches) > 6 && matches[6] != "" {
		conventionalCommit.Footer = matches[6]
		// Check for BREAKING CHANGE in footer
		if strings.Contains(strings.ToUpper(conventionalCommit.Footer), "BREAKING CHANGE") {
			conventionalCommit.Breaking = true
		}
	}

	return conventionalCommit
}

// DetermineBumpType determines the version bump type based on conventional commits
func DetermineBumpType(commits []ConventionalCommit) string {
	hasMajor := false
	hasMinor := false
	hasPatch := false

	for _, commit := range commits {
		if commit.Breaking {
			hasMajor = true
			continue
		}

		switch commit.Type {
		case "feat":
			hasMinor = true
		case "fix":
			hasPatch = true
		case "perf":
			// Performance improvements are typically patches
			hasPatch = true
		}
	}

	if hasMajor {
		return version.BumpMajor
	}
	if hasMinor {
		return version.BumpMinor
	}
	if hasPatch {
		return version.BumpPatch
	}

	// Default to patch if no conventional commits found
	return version.BumpPatch
}

// GetAllTags returns all tags sorted by version
func (r *Repository) GetAllTags() ([]*version.Version, error) {
	cmd := exec.Command("git", "-C", r.Path, "tag", "-l")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %w", err)
	}

	tagStrings := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(tagStrings) == 0 || tagStrings[0] == "" {
		return []*version.Version{}, nil
	}

	var versions []*version.Version
	for _, tagStr := range tagStrings {
		if version.IsValid(tagStr) {
			v, err := version.Parse(tagStr)
			if err == nil {
				versions = append(versions, v)
			}
		}
	}

	// Sort versions
	sort.Slice(versions, func(i, j int) bool {
		return versions[i].IsLessThan(versions[j])
	})

	return versions, nil
}

// GetCommitsUpToTag returns all commits up to the specified tag
func (r *Repository) GetCommitsUpToTag(tag string) ([]Commit, error) {
	cmd := exec.Command("git", "-C", r.Path, "log", tag, "--pretty=format:%H|%s|%an|%ae|%ad", "--date=short")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get commits up to tag %s: %w", tag, err)
	}

	if strings.TrimSpace(string(output)) == "" {
		return []Commit{}, nil
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	commits := make([]Commit, 0, len(lines))

	for _, line := range lines {
		parts := strings.Split(line, "|")
		if len(parts) >= 5 {
			commits = append(commits, Commit{
				Hash:        parts[0],
				Message:     parts[1],
				Author:      parts[2],
				AuthorEmail: parts[3],
				Date:        parts[4],
			})
		}
	}

	return commits, nil
}

// GetCommitsBetweenTags returns commits between two tags (exclusive of fromTag, inclusive of toTag)
func (r *Repository) GetCommitsBetweenTags(fromTag, toTag string) ([]Commit, error) {
	cmd := exec.Command("git", "-C", r.Path, "log", fmt.Sprintf("%s..%s", fromTag, toTag), "--pretty=format:%H|%s|%an|%ae|%ad", "--date=short")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get commits between tags %s and %s: %w", fromTag, toTag, err)
	}

	if strings.TrimSpace(string(output)) == "" {
		return []Commit{}, nil
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	commits := make([]Commit, 0, len(lines))

	for _, line := range lines {
		parts := strings.Split(line, "|")
		if len(parts) >= 5 {
			commits = append(commits, Commit{
				Hash:        parts[0],
				Message:     parts[1],
				Author:      parts[2],
				AuthorEmail: parts[3],
				Date:        parts[4],
			})
		}
	}

	return commits, nil
}

// SetUserConfig sets the git user name, email, and optional signing key for commits
func (r *Repository) SetUserConfig(name, email string) error {
	// Set user name
	cmd := exec.Command("git", "-C", r.Path, "config", "user.name", name)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set git user name: %w", err)
	}

	// Set user email
	cmd = exec.Command("git", "-C", r.Path, "config", "user.email", email)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set git user email: %w", err)
	}

	// Set signing key if provided
	if r.SigningKey != "" {
		cmd = exec.Command("git", "-C", r.Path, "config", "user.signingkey", r.SigningKey)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to set git signing key: %w", err)
		}
	}

	return nil
}

// AddFile adds a file to the git staging area
func (r *Repository) AddFile(filename string) error {
	cmd := exec.Command("git", "-C", r.Path, "add", filename)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to add file %s: %w", filename, err)
	}
	return nil
}

// Commit creates a git commit with the specified message
func (r *Repository) Commit(message string) error {
	args := []string{"-C", r.Path, "commit", "-m", message}
	if r.SigningKey != "" {
		args = append(args, "-S")
	}
	cmd := exec.Command("git", args...)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to commit: %w", err)
	}
	return nil
}

// CommitEmpty creates an empty git commit with the specified message
func (r *Repository) CommitEmpty(message string) error {
	args := []string{"-C", r.Path, "commit", "--allow-empty", "-m", message}
	if r.SigningKey != "" {
		args = append(args, "-S")
	}
	cmd := exec.Command("git", args...)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create empty commit: %w", err)
	}
	return nil
}

// GetTagCommitInfo returns commit information for a specific tag
func (r *Repository) GetTagCommitInfo(tagName string) (*Commit, error) {

	// First, resolve the tag to a commit hash (works for both annotated and lightweight tags)
	revCmd := exec.Command("git", "-C", r.Path, "rev-list", "-n", "1", tagName)
	revOut, revErr := revCmd.Output()
	if revErr != nil {
		return nil, fmt.Errorf("failed to resolve tag %s to commit: %w", tagName, revErr)
	}
	commitHash := strings.TrimSpace(string(revOut))
	if commitHash == "" {
		return nil, fmt.Errorf("tag %s does not exist or has no commit", tagName)
	}

	// Now get commit info for that hash
	infoCmd := exec.Command("git", "-C", r.Path, "log", "-1", "--pretty=format:%H|%s|%an|%ae|%ad", "--date=format:%d %B %Y at %H:%M:%S", commitHash)
	infoOut, infoErr := infoCmd.Output()
	if infoErr != nil {
		return nil, fmt.Errorf("failed to get commit info for tag %s (commit %s): %w", tagName, commitHash, infoErr)
	}
	line := strings.TrimSpace(string(infoOut))
	if line == "" {
		return nil, fmt.Errorf("no commit info found for tag %s (commit %s)", tagName, commitHash)
	}
	parts := strings.Split(line, "|")
	if len(parts) < 5 {
		return nil, fmt.Errorf("invalid commit format for tag %s (commit %s)", tagName, commitHash)
	}
	return &Commit{
		Hash:        parts[0],
		Message:     parts[1],
		Author:      parts[2],
		AuthorEmail: parts[3],
		Date:        parts[4],
	}, nil
}
