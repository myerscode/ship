package git

import (
	"os/exec"
	"testing"

	"github.com/myerscode/ship/internal/version"

	"github.com/purpleclay/gitz/gittest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseConventionalCommit_BreakingFooters(t *testing.T) {
	tests := []struct {
		name     string
		commit   Commit
		breaking bool
	}{
		{"footer in body", Commit{Message: "fix: tiny", Body: "BREAKING CHANGE: api removed"}, true},
		{"hyphenated token", Commit{Message: "fix: tiny", Body: "Explain things.\n\nBREAKING-CHANGE: api removed"}, true},
		{"footer after other footer", Commit{Message: "fix: tiny", Body: "Refs: #3\nBREAKING CHANGE: gone"}, true},
		{"bang in subject", Commit{Message: "fix!: tiny"}, true},
		{"mention mid-line is not a footer", Commit{Message: "fix: tiny", Body: "this is not a BREAKING CHANGE: really"}, false},
		{"plain body", Commit{Message: "fix: tiny", Body: "Rupert asked for this."}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.breaking, ParseConventionalCommit(tt.commit).Breaking)
		})
	}
}

func TestParseConventionalCommit_SplitsBodyAndFooter(t *testing.T) {
	got := ParseConventionalCommit(Commit{
		Message: "feat: thing",
		Body:    "First paragraph.\n\nSecond paragraph.\n\nRefs: #4\nReviewed-by: Gerald",
	})
	assert.Equal(t, "First paragraph.\n\nSecond paragraph.", got.Body)
	assert.Equal(t, "Refs: #4\nReviewed-by: Gerald", got.Footer)
}

func TestBreakingChangeFooterBumpsMajor(t *testing.T) {
	gittest.InitRepository(t)
	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: first")
	gittest.Tag(t, "1.0.0")
	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	require.NoError(t, exec.Command("git", "commit", "-m", "fix: tiny", "-m", "BREAKING CHANGE: api removed by Arthur").Run())

	svc := NewService(Config{Path: "."})
	commits, err := svc.GetCommitsSinceTag("1.0.0")
	require.NoError(t, err)
	require.Equal(t, []string{"fix: tiny"}, messages(commits))

	parsed := ParseConventionalCommit(commits[0])
	assert.True(t, parsed.Breaking)
	assert.Equal(t, version.BumpMajor, DetermineBumpType([]ConventionalCommit{*parsed}, []string{}, []string{"feat"}))
}

func TestCommit_LeavesOtherStagedFilesAlone(t *testing.T) {
	gittest.InitRepository(t)
	svc := NewService(Config{Path: "."})

	gittest.WriteFile(t, "unrelated.txt", "Gerald's work", 0644)
	gittest.StageFile(t, "unrelated.txt")
	gittest.WriteFile(t, "CHANGELOG.md", "# Changes", 0644)

	require.NoError(t, svc.Commit("CHANGELOG.md", "Rupert", "rupert@example.com", "docs: changelog"))

	out, err := exec.Command("git", "show", "--name-only", "--format=", "HEAD").Output()
	require.NoError(t, err)
	assert.Equal(t, "CHANGELOG.md\n", string(out))

	staged, err := exec.Command("git", "diff", "--cached", "--name-only").Output()
	require.NoError(t, err)
	assert.Equal(t, "unrelated.txt\n", string(staged))
}

func TestAddFile_OptionLikeName(t *testing.T) {
	gittest.InitRepository(t)
	gittest.WriteFile(t, "--output=evil", "x", 0644)

	require.NoError(t, NewService(Config{Path: "."}).AddFile("--output=evil"))

	staged, err := exec.Command("git", "diff", "--cached", "--name-only").Output()
	require.NoError(t, err)
	assert.Equal(t, "--output=evil\n", string(staged))
}

func TestGetLatestTag_PrefersFinalOverPreRelease(t *testing.T) {
	gittest.InitRepository(t)
	gittest.Tag(t, "1.0.0")
	gittest.Tag(t, "1.0.1-rc.2")
	gittest.Tag(t, "1.0.1-rc.10")

	svc := NewService(Config{Path: "."})
	latest, err := svc.GetLatestTag()
	require.NoError(t, err)
	assert.Equal(t, "1.0.1-rc.10", latest.String())

	gittest.Tag(t, "1.0.1")
	latest, err = svc.GetLatestTag()
	require.NoError(t, err)
	assert.Equal(t, "1.0.1", latest.String())
}

func TestGetAllTags_DedupesPrefixedAndUnprefixed(t *testing.T) {
	gittest.InitRepository(t)
	gittest.Tag(t, "v1.0.0")
	gittest.Tag(t, "1.0.0")
	gittest.Tag(t, "v1.1.0")

	tags, err := NewService(Config{Path: "."}).GetAllTags()
	require.NoError(t, err)
	assert.Equal(t, []string{"1.0.0", "1.1.0"}, versionStrings(tags))
}

func TestGetCurrentVersion_ReturnsGitErrors(t *testing.T) {
	dir := t.TempDir() // not a git repository

	_, err := NewService(Config{Path: dir}).GetCurrentVersion()
	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrNoTags)
}

func TestGetCurrentVersion_NoSemverTagsIsZero(t *testing.T) {
	gittest.InitRepository(t)
	gittest.Tag(t, "release-arthur")

	v, err := NewService(Config{Path: "."}).GetCurrentVersion()
	require.NoError(t, err)
	assert.Equal(t, "0.0.0", v.String())
}

func TestGetLatestTag_OnlyReachableFromHead(t *testing.T) {
	gittest.InitRepository(t)
	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: first")
	gittest.Tag(t, "1.0.0")
	require.NoError(t, exec.Command("git", "checkout", "-q", "-b", "next").Run())
	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "feat: Gerald feature")
	gittest.Tag(t, "2.0.0")
	require.NoError(t, exec.Command("git", "checkout", "-q", "-b", "hotfix", "1.0.0").Run())

	svc := NewService(Config{Path: "."})
	latest, err := svc.GetLatestTag()
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", latest.String())

	all, err := svc.GetAllTags()
	require.NoError(t, err)
	assert.Equal(t, []string{"1.0.0", "2.0.0"}, versionStrings(all), "listing all tags is not limited by ancestry")
}

func TestGetLatestTag_EmptyRepoHasNoTags(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, exec.Command("git", "-C", dir, "init", "-q").Run())

	_, err := NewService(Config{Path: dir}).GetLatestTag()
	assert.ErrorIs(t, err, ErrNoTags)
}

func TestGetTagHistory_AnnotatedAndLightweight(t *testing.T) {
	gittest.InitRepository(t)
	gittest.Tag(t, "v1.0.0")
	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: second")
	gittest.TagAnnotated(t, "2.0.0", "Release by Rupert")
	gittest.Tag(t, "not-a-version")

	infos, err := NewService(Config{Path: "."}).GetTagHistory()
	require.NoError(t, err)
	assert.Equal(t, []string{"2.0.0", "v1.0.0"}, tagNamesOf(infos))

	head, err := exec.Command("git", "rev-parse", "HEAD").Output()
	require.NoError(t, err)
	assert.Equal(t, "2.0.0", infos[0].Tag)
	assert.Equal(t, string(head)[:8], infos[0].Hash, "annotated tags show the commit, not the tag object")
	assert.NotEmpty(t, infos[0].Author)
	assert.Equal(t, "v1.0.0", infos[1].Tag, "real tag name is kept")
	assert.NotEmpty(t, infos[1].Author)
}

func TestResolveVersionTag_SeesTagsCreatedByService(t *testing.T) {
	gittest.InitRepository(t)
	gittest.Tag(t, "1.0.0")
	svc := NewService(Config{Path: "."})

	_, err := svc.resolveVersionTag(version.New(1, 1, 0))
	require.Error(t, err)

	require.NoError(t, svc.CreateVersionTag(version.New(1, 1, 0)))
	tag, err := svc.resolveVersionTag(version.New(1, 1, 0))
	require.NoError(t, err)
	assert.Equal(t, "v1.1.0", tag)
}

func TestCommit_ShortHash(t *testing.T) {
	assert.Equal(t, "aabbccdd", Commit{Hash: "aabbccdd11223344"}.ShortHash())
	assert.Equal(t, "abc", Commit{Hash: "abc"}.ShortHash())
}

func TestValidateSigningKey(t *testing.T) {
	for _, ok := range []string{"", "ABCD1234", "rupert_k@example.com", "<arthur@example.com>", "~/.ssh/id_ed25519.pub", "/home/rupert/.ssh/key.pub", "ABCD1234!", "ssh-ed25519 AAAAC3Nz Gerald", `C:\Users\rupert\.ssh\id_ed25519.pub`} {
		assert.NoError(t, ValidateSigningKey(ok), ok)
	}
	for _, bad := range []string{"-bad", "--flag", "a;b", "$(evil)", "a|b", "a\nb"} {
		assert.Error(t, ValidateSigningKey(bad), bad)
	}
}
