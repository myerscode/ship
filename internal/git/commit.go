package git

import (
	"regexp"
	"strings"

	"github.com/myerscode/ship/internal/version"
)

// Commit represents a git commit
type Commit struct {
	Hash        string
	Message     string // subject line
	Body        string // everything after the subject, including footers
	Author      string
	AuthorEmail string
	Date        string
}

// ShortHash returns the first 8 characters of the commit hash.
func (c Commit) ShortHash() string { return shortHash(c.Hash) }

// ShortHash returns the first 8 characters of the commit hash.
func (c ConventionalCommit) ShortHash() string { return shortHash(c.Hash) }

func shortHash(h string) string {
	if len(h) > 8 {
		return h[:8]
	}
	return h
}

// ConventionalCommit represents a parsed conventional commit
type ConventionalCommit struct {
	Type        string
	Scope       string
	Description string
	Body        string
	Footer      string
	Breaking    bool
	Valid       bool // true when the subject matched the conventional commit format
	Hash        string
	Link        string // link target of the commit reference in a parsed changelog; empty for generated commits
	Author      string
	AuthorEmail string
	Date        string
}

var (
	// Conventional commit subject: <type>(<scope>)!: <description>
	conventionalCommitRegex = regexp.MustCompile(`^(\w+)(?:\(([^)]+)\))?(!)?:\s*(.+)$`)

	// A footer token per the Conventional Commits spec, e.g. "Refs: #1", "Closes #2", "BREAKING CHANGE: x".
	footerLineRegex = regexp.MustCompile(`^(?:BREAKING[ -]CHANGE|[A-Za-z][A-Za-z0-9-]*)(?:: | #)`)

	// A paragraph made only of dashes, as GitHub writes between squashed commits and trailers.
	separatorRegex = regexp.MustCompile(`^-{3,}$`)

	// A footer line that starts with the breaking change token.
	breakingLineRegex = regexp.MustCompile(`^BREAKING[ -]CHANGE: `)
)

// ParseConventionalCommit parses a commit into a ConventionalCommit.
// The subject comes from commit.Message (any text after its first line is treated
// as body); commit.Body supplies the body and footers.
func ParseConventionalCommit(commit Commit) *ConventionalCommit {
	subject, rest, _ := strings.Cut(commit.Message, "\n")
	body := strings.TrimSpace(strings.TrimSpace(rest) + "\n" + strings.TrimSpace(commit.Body))

	matches := conventionalCommitRegex.FindStringSubmatch(subject)
	if matches == nil {
		return &ConventionalCommit{
			Type:        "other",
			Description: subject,
			Hash:        commit.Hash,
			Author:      commit.Author,
			AuthorEmail: commit.AuthorEmail,
			Date:        commit.Date,
		}
	}

	cc := &ConventionalCommit{
		Type:        matches[1],
		Scope:       matches[2],
		Breaking:    matches[3] == "!",
		Valid:       true,
		Description: matches[4],
		Hash:        commit.Hash,
		Author:      commit.Author,
		AuthorEmail: commit.AuthorEmail,
		Date:        commit.Date,
	}

	// The trailing run of footer paragraphs is the footer block (trailers such as Co-authored-by
	// may follow BREAKING CHANGE); a breaking change token only counts there, not in prose.
	paragraphs := strings.Split(body, "\n\n")
	var footer []string
scan:
	for len(paragraphs) > 0 && body != "" {
		last := paragraphs[len(paragraphs)-1]
		switch {
		case footerLineRegex.MatchString(last):
			footer = append([]string{strings.TrimSpace(last)}, footer...)
		case len(footer) > 0 && separatorRegex.MatchString(strings.TrimSpace(last)):
			// GitHub squash bodies put "---------" before the trailers.
		default:
			break scan
		}
		paragraphs = paragraphs[:len(paragraphs)-1]
	}
	cc.Footer = strings.Join(footer, "\n\n")
	for _, line := range strings.Split(cc.Footer, "\n") {
		if breakingLineRegex.MatchString(line) {
			cc.Breaking = true
		}
	}
	cc.Body = strings.TrimSpace(strings.Join(paragraphs, "\n\n"))

	return cc
}

// DetermineBumpType determines the version bump type based on conventional commits
// and the configured bump mapping.
func DetermineBumpType(commits []ConventionalCommit, major, minor, patch []string) string {
	hasMajor := false
	hasMinor := false
	hasPatch := false

	majorSet := make(map[string]bool, len(major))
	for _, t := range major {
		majorSet[strings.ToLower(t)] = true
	}
	minorSet := make(map[string]bool, len(minor))
	for _, t := range minor {
		minorSet[strings.ToLower(t)] = true
	}
	patchSet := make(map[string]bool, len(patch))
	for _, t := range patch {
		patchSet[strings.ToLower(t)] = true
	}

	for _, commit := range commits {
		commitType := strings.ToLower(commit.Type)
		if commit.Breaking {
			hasMajor = true
			continue
		}

		if majorSet[commitType] {
			hasMajor = true
		} else if minorSet[commitType] {
			hasMinor = true
		} else if patchSet[commitType] {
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
