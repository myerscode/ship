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
	conventionalCommitRegex = regexp.MustCompile(`^(\w+)(?:\(([^)]+)\))?(!)?: +(\S.*?)\s*$`)

	// A footer line per the Conventional Commits spec: "<token>: <value>" or "<token> #<value>",
	// e.g. "Refs: #1", "Closes #2", "BREAKING CHANGE: x". Submatch 1 is the token.
	footerLineRegex = regexp.MustCompile(`^(BREAKING[ -]CHANGE|[A-Za-z][A-Za-z0-9-]*)(?:: | #)`)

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
		case isFooterParagraph(last):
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

// knownFooterTokens are the plain single-word tokens accepted in "Token: value" form. Any other
// plain word ("Note:", "Example:") starts prose, not a footer; hyphenated tokens such as
// Co-authored-by and Signed-off-by are always trailers.
var knownFooterTokens = map[string]bool{
	"close": true, "closes": true, "cc": true, "fix": true, "fixes": true, "implements": true,
	"issue": true, "issues": true, "ref": true, "refs": true, "related": true, "resolve": true,
	"resolves": true, "see": true, "ticket": true,
}

// isFooterLine reports whether line is a footer trailer line.
func isFooterLine(line string) bool {
	m := footerLineRegex.FindStringSubmatch(line)
	if m == nil {
		return false
	}
	token := m[1]
	if strings.HasPrefix(line, token+" #") || breakingLineRegex.MatchString(line) {
		return true
	}
	return strings.Contains(token, "-") || knownFooterTokens[strings.ToLower(token)]
}

// isFooterParagraph reports whether every line of p is a trailer or an indented continuation
// of one, as git interpret-trailers requires. A paragraph of prose that merely starts with
// something token-like ("Note: ...") stays in the body.
//
// A BREAKING CHANGE line only counts inside such a trailing block: written straight after prose
// without a blank line it is part of the prose (the specification's footer rule, kept strict
// on purpose so ordinary sentences are not promoted to breaking changes).
func isFooterParagraph(p string) bool {
	trailer := false
	for _, line := range strings.Split(p, "\n") {
		switch {
		case isFooterLine(line):
			trailer = true
		case trailer && (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")):
		default:
			return false
		}
	}
	return trailer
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
