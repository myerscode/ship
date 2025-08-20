package changelog

import (
	"fmt"
	"time"

	"shipit/internal/git"
	"shipit/internal/version"
)

// ChangelogEntry represents a single changelog entry
type ChangelogEntry struct {
	Version    *version.Version
	Date       string
	Added      []git.ConventionalCommit // New features
	Changed    []git.ConventionalCommit // Changes in existing functionality (including breaking changes)
	Deprecated []git.ConventionalCommit // Soon-to-be removed features
	Removed    []git.ConventionalCommit // Now removed features
	Fixed      []git.ConventionalCommit // Bug fixes
	Security   []git.ConventionalCommit // Security improvements
}

// Generator handles changelog generation
type Generator struct {
	repo *git.Repository
}

// NewGenerator creates a new changelog generator
func NewGenerator(repo *git.Repository) *Generator {
	return &Generator{repo: repo}
}

// GenerateForAllTags generates changelog entries for all tags in reverse chronological order (newest first)
func (g *Generator) GenerateForAllTags() ([]ChangelogEntry, error) {
	tags, err := g.repo.GetAllTags()
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %w", err)
	}

	if len(tags) == 0 {
		return []ChangelogEntry{}, nil
	}

	var entries []ChangelogEntry

	// Generate entry for each tag, processing in reverse order (newest first)
	for i := len(tags) - 1; i >= 0; i-- {
		tag := tags[i]
		var previousTag string

		// For the first (oldest) tag, get all commits from beginning
		// For subsequent tags, get commits since the previous tag
		if i > 0 {
			previousTag = tags[i-1].StringWithPrefix()
		}

		entry, err := g.generateEntryForTag(tag, previousTag)
		if err != nil {
			return nil, fmt.Errorf("failed to generate entry for tag %s: %w", tag.StringWithPrefix(), err)
		}

		// Only add entry if it has commits
		if g.hasCommits(entry) {
			entries = append(entries, entry)
		}
	}

	return entries, nil
}

// GenerateForLatestTag generates changelog entry for the latest tag
func (g *Generator) GenerateForLatestTag() (*ChangelogEntry, error) {
	tags, err := g.repo.GetAllTags()
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %w", err)
	}

	if len(tags) < 2 {
		return nil, fmt.Errorf("need at least 2 tags to generate changelog for latest")
	}

	// Get the latest tag and the one before it
	latestTag := tags[len(tags)-1]
	previousTag := tags[len(tags)-2]

	entry, err := g.generateEntryForTag(latestTag, previousTag.StringWithPrefix())
	if err != nil {
		return nil, fmt.Errorf("failed to generate entry for latest tag: %w", err)
	}

	return &entry, nil
}

// GenerateForUpcomingVersion generates changelog entry for an upcoming version based on commits since the latest tag
func (g *Generator) GenerateForUpcomingVersion(upcomingVersion *version.Version) (*ChangelogEntry, error) {
	tags, err := g.repo.GetAllTags()
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %w", err)
	}

	var previousTag string
	if len(tags) > 0 {
		// Get commits since the latest tag
		latestTag := tags[len(tags)-1]
		previousTag = latestTag.StringWithPrefix()
	}
	// If no tags exist, previousTag remains empty and we'll get all commits

	// Get commits since the latest tag (or all commits if no tags)
	var commits []git.Commit
	if previousTag == "" {
		// No existing tags, get all commits
		commits, err = g.repo.GetCommitsSinceTag("")
	} else {
		// Get commits since the latest tag
		commits, err = g.repo.GetCommitsSinceTag(previousTag)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get commits since latest tag: %w", err)
	}

	// Parse conventional commits
	var conventionalCommits []git.ConventionalCommit
	for _, commit := range commits {
		conventionalCommit := git.ParseConventionalCommit(commit)
		conventionalCommits = append(conventionalCommits, *conventionalCommit)
	}

	// Categorize commits
	entry := ChangelogEntry{
		Version: upcomingVersion,
		Date:    time.Now().Format("January 2, 2006"),
	}

	for _, commit := range conventionalCommits {
		switch {
		case commit.Breaking:
			entry.Changed = append(entry.Changed, commit)
		case commit.Type == "feat":
			entry.Added = append(entry.Added, commit)
		case commit.Type == "fix":
			entry.Fixed = append(entry.Fixed, commit)
		case commit.Type == "perf":
			// Performance improvements are typically "Changed"
			entry.Changed = append(entry.Changed, commit)
		case commit.Type == "security":
			entry.Security = append(entry.Security, commit)
		case commit.Type == "refactor":
			// Refactoring is typically "Changed" if it affects user-facing behavior
			entry.Changed = append(entry.Changed, commit)
		default:
			// Skip non-user-facing changes (docs, test, chore, ci, build, etc.)
			continue
		}
	}

	return &entry, nil
}

// generateEntryForTag generates a changelog entry for a specific tag
func (g *Generator) generateEntryForTag(tag *version.Version, previousTag string) (ChangelogEntry, error) {
	var commits []git.Commit
	var err error

	if previousTag == "" {
		// For the first tag, get all commits up to this tag
		commits, err = g.repo.GetCommitsUpToTag(tag.StringWithPrefix())
	} else {
		// For subsequent tags, get commits between previous tag and current tag
		commits, err = g.repo.GetCommitsBetweenTags(previousTag, tag.StringWithPrefix())
	}

	if err != nil {
		return ChangelogEntry{}, fmt.Errorf("failed to get commits for tag %s: %w", tag.StringWithPrefix(), err)
	}

	// Parse conventional commits
	var conventionalCommits []git.ConventionalCommit
	for _, commit := range commits {
		conventionalCommit := git.ParseConventionalCommit(commit)
		conventionalCommits = append(conventionalCommits, *conventionalCommit)
	}

	// Categorize commits
	entry := ChangelogEntry{
		Version: tag,
		Date:    time.Now().Format("January 2, 2006"),
	}

	for _, commit := range conventionalCommits {
		switch {
		case commit.Breaking:
			entry.Changed = append(entry.Changed, commit)
		case commit.Type == "feat":
			entry.Added = append(entry.Added, commit)
		case commit.Type == "fix":
			entry.Fixed = append(entry.Fixed, commit)
		case commit.Type == "perf":
			// Performance improvements are typically "Changed"
			entry.Changed = append(entry.Changed, commit)
		case commit.Type == "security":
			entry.Security = append(entry.Security, commit)
		case commit.Type == "refactor":
			// Refactoring is typically "Changed" if it affects user-facing behavior
			entry.Changed = append(entry.Changed, commit)
		default:
			// Skip non-user-facing changes (docs, test, chore, ci, build, etc.)
			continue
		}
	}

	return entry, nil
}

// hasCommits checks if a changelog entry has any commits
func (g *Generator) hasCommits(entry ChangelogEntry) bool {
	return len(entry.Added) > 0 || len(entry.Changed) > 0 || len(entry.Fixed) > 0 ||
		len(entry.Security) > 0 || len(entry.Deprecated) > 0 || len(entry.Removed) > 0
}
