package services

import (
	"testing"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/support/config"

	"github.com/stretchr/testify/assert"
)

// subjects returns the subject of each classified commit, in order.
func subjects(cs []CheckedCommit) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.Message
	}
	return out
}

func TestClassifyCommits_AllWanted(t *testing.T) {
	mapping := config.TypeMapping{"feat": "New Features", "fix": "Bug Fixes"}
	commits := []git.Commit{
		{Hash: "aabbccdd11223344", Message: "feat: add login"},
		{Hash: "1122334455667788", Message: "fix: resolve crash"},
	}

	result := ClassifyCommits(commits, mapping)

	assert.Equal(t, []string{"feat: add login", "fix: resolve crash"}, subjects(result.Wanted))
	assert.Empty(t, result.Ignored)
	assert.Empty(t, result.Violations)
}

func TestClassifyCommits_Violations(t *testing.T) {
	mapping := config.TypeMapping{"feat": "New Features"}
	commits := []git.Commit{
		{Hash: "aabbccdd11223344", Message: "Update README"},
		{Hash: "1122334455667788", Message: "WIP"},
	}

	result := ClassifyCommits(commits, mapping)

	assert.Empty(t, result.Wanted)
	assert.Empty(t, result.Ignored)
	assert.Equal(t, []string{"Update README", "WIP"}, subjects(result.Violations))
	assert.Equal(t, "not a conventional commit", result.Violations[0].Reason)
}

func TestClassifyCommits_Ignored(t *testing.T) {
	mapping := config.TypeMapping{"feat": "New Features"}
	commits := []git.Commit{
		{Hash: "aabbccdd11223344", Message: "chore: update deps"},
	}

	result := ClassifyCommits(commits, mapping)

	assert.Empty(t, result.Wanted)
	assert.Equal(t, []string{"chore: update deps"}, subjects(result.Ignored))
	assert.Equal(t, "chore", result.Ignored[0].Type)
	assert.Contains(t, result.Ignored[0].Reason, "not in changelog mapping")
	assert.Empty(t, result.Violations)
}

func TestClassifyCommits_MixedCategories(t *testing.T) {
	mapping := config.TypeMapping{"feat": "New Features", "fix": "Bug Fixes"}
	commits := []git.Commit{
		{Hash: "aaaa111122223333", Message: "feat: new feature"},
		{Hash: "bbbb111122223333", Message: "chore: tidy up"},
		{Hash: "cccc111122223333", Message: "random message"},
	}

	result := ClassifyCommits(commits, mapping)

	assert.Equal(t, []string{"feat: new feature"}, subjects(result.Wanted))
	assert.Equal(t, []string{"chore: tidy up"}, subjects(result.Ignored))
	assert.Equal(t, []string{"random message"}, subjects(result.Violations))
}

func TestClassifyCommits_TruncatesLongHashes(t *testing.T) {
	mapping := config.TypeMapping{"feat": "New Features"}
	commits := []git.Commit{
		{Hash: "aabbccddeeff00112233445566778899", Message: "feat: something"},
	}

	result := ClassifyCommits(commits, mapping)

	assert.Equal(t, "aabbccdd", result.Wanted[0].Hash)
}

func TestClassifyCommits_ShortHashPreserved(t *testing.T) {
	mapping := config.TypeMapping{"feat": "New Features"}
	commits := []git.Commit{
		{Hash: "abc1234", Message: "feat: short hash"},
	}

	result := ClassifyCommits(commits, mapping)

	assert.Equal(t, "abc1234", result.Wanted[0].Hash)
}

func TestClassifyCommits_ExplicitOtherTypeIsNotViolation(t *testing.T) {
	mapping := config.TypeMapping{"other": "Other Changes"}
	commits := []git.Commit{
		{Hash: "aabbccdd11223344", Message: "other: tweak by Rupert"},
		{Hash: "1122334455667788", Message: "Update README"},
	}

	result := ClassifyCommits(commits, mapping)

	assert.Equal(t, []string{"other: tweak by Rupert"}, subjects(result.Wanted))
	assert.Equal(t, "other", result.Wanted[0].Type)
	assert.Equal(t, []string{"Update README"}, subjects(result.Violations))
}

// gitRevertBody is the line git writes into the body of every revert commit.
const gitRevertBody = "This reverts commit 0123456789abcdef0123456789abcdef01234567."

func TestClassifyCommits_FabricatedRevertIsAViolation(t *testing.T) {
	commits := []git.Commit{
		{Hash: "aabbccdd11223344", Message: `Revert "fabricated by Gerald"`},
		{Hash: "1122334455667788", Message: `Reapply "fabricated by Rupert"`, Body: "This reverts commit nothex."},
	}

	result := ClassifyCommits(commits, config.TypeMapping{"feat": "New Features"})

	assert.Empty(t, result.Ignored)
	assert.Equal(t, []string{`Revert "fabricated by Gerald"`, `Reapply "fabricated by Rupert"`}, subjects(result.Violations))
}

func TestClassifyCommits_RevertIsNotViolationAndTypesIgnoreCase(t *testing.T) {
	mapping := config.TypeMapping{"feat": "New Features"}
	commits := []git.Commit{
		{Hash: "aabbccdd11223344", Message: `Revert "feat: Rupert's login"`, Body: gitRevertBody},
		{Hash: "1122334455667788", Message: "Feat: add login"},
	}

	result := ClassifyCommits(commits, mapping)

	assert.Empty(t, result.Violations)
	assert.Equal(t, []string{"Feat: add login"}, subjects(result.Wanted))
	assert.Equal(t, []string{`Revert "feat: Rupert's login"`}, subjects(result.Ignored))
}

func TestClassifyCommits_ReapplyIsIgnoredLikeRevert(t *testing.T) {
	commits := []git.Commit{{Hash: "aabbccdd11223344", Message: `Reapply "feat: Gerald's login"`, Body: gitRevertBody}}

	result := ClassifyCommits(commits, config.TypeMapping{"feat": "New Features"})

	assert.Empty(t, result.Violations)
	assert.Equal(t, []string{`Reapply "feat: Gerald's login"`}, subjects(result.Ignored))
	assert.Equal(t, "revert", result.Ignored[0].Type)
}
