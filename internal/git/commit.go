package git

import (
	"regexp"
	"strings"

	"ship/internal/version"
)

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

// ParseConventionalCommit parses a commit message into a ConventionalCommit
func ParseConventionalCommit(commit Commit) *ConventionalCommit {
	matches := conventionalCommitRegex.FindStringSubmatch(commit.Message)
	if matches == nil {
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
		case "fix", "perf":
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

	return version.BumpPatch
}
