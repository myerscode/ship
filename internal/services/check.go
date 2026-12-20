package services

import (
	"fmt"
	"strings"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/support/config"
)

// CheckResult holds the three-way classification of commits.
type CheckResult struct {
	Wanted     []CheckedCommit // type in resolved mapping
	Ignored    []CheckedCommit // valid conventional commit, type not in mapping
	Violations []CheckedCommit // not a conventional commit
}

// CheckedCommit represents a commit that has been classified.
type CheckedCommit struct {
	Hash    string
	Message string
	Type    string // parsed type (empty for violations)
	Reason  string // explanation for ignored/violation
}

// ClassifyCommits classifies commits into wanted, ignored, and violations
// based on the resolved type mapping.
func ClassifyCommits(commits []git.Commit, mapping config.TypeMapping) CheckResult {
	var result CheckResult

	for _, commit := range commits {
		parsed := git.ParseConventionalCommit(commit)

		hash := commit.ShortHash()

		parsed.Type = strings.ToLower(parsed.Type)

		if !parsed.Valid && (strings.HasPrefix(commit.Message, `Revert "`) || strings.HasPrefix(commit.Message, `Reapply "`)) {
			// git's own revert and reapply subjects are not convention violations.
			result.Ignored = append(result.Ignored, CheckedCommit{
				Hash:    hash,
				Message: commit.Message,
				Type:    "revert",
				Reason:  "git revert commit",
			})
		} else if !parsed.Valid {
			result.Violations = append(result.Violations, CheckedCommit{
				Hash:    hash,
				Message: commit.Message,
				Reason:  "not a conventional commit",
			})
		} else if _, ok := mapping[parsed.Type]; ok {
			result.Wanted = append(result.Wanted, CheckedCommit{
				Hash:    hash,
				Message: commit.Message,
				Type:    parsed.Type,
			})
		} else {
			result.Ignored = append(result.Ignored, CheckedCommit{
				Hash:    hash,
				Message: commit.Message,
				Type:    parsed.Type,
				Reason:  fmt.Sprintf("type %q not in changelog mapping", parsed.Type),
			})
		}
	}

	return result
}
