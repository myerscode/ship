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
	// Format: <type>(<scope>)!: <description>\n\n<body>\n\n<footer>
	//
	//   (\w+)              — type (e.g. feat, fix, chore)
	//   (?:\(([^)]+)\))?   — optional scope in parentheses (e.g. (auth))
	//   (!)?               — optional breaking change indicator
	//   :\s*(.+)           — colon separator followed by the description
	//   (?:\n\n([\s\S]*?))? — optional body (first paragraph after blank line)
	//   (?:\n\n([\s\S]+))? — optional footer (second paragraph, e.g. BREAKING CHANGE: ...)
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
// and the configured bump mapping.
func DetermineBumpType(commits []ConventionalCommit, major, minor, patch []string) string {
	hasMajor := false
	hasMinor := false
	hasPatch := false

	majorSet := make(map[string]bool, len(major))
	for _, t := range major {
		majorSet[t] = true
	}
	minorSet := make(map[string]bool, len(minor))
	for _, t := range minor {
		minorSet[t] = true
	}
	patchSet := make(map[string]bool, len(patch))
	for _, t := range patch {
		patchSet[t] = true
	}

	for _, commit := range commits {
		if commit.Breaking {
			hasMajor = true
			continue
		}

		if majorSet[commit.Type] {
			hasMajor = true
		} else if minorSet[commit.Type] {
			hasMinor = true
		} else if patchSet[commit.Type] {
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
