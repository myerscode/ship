package changelog

import (
	"testing"

	"ship/internal/git"
	"ship/internal/version"

	"github.com/purpleclay/gitz/gittest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestGenerator(t *testing.T) *Generator {
	t.Helper()
	gittest.InitRepository(t)
	svc := git.NewService(git.Config{Path: "."})
	return NewGenerator(svc)
}

func TestNewGenerator(t *testing.T) {
	svc := git.NewService(git.Config{Path: "/test/path"})
	generator := NewGenerator(svc)

	assert.NotNil(t, generator)
	assert.Equal(t, svc, generator.git)
}

func TestGenerateForAllTags_NoTags(t *testing.T) {
	gen := newTestGenerator(t)
	entries, err := gen.GenerateForAllTags()
	require.NoError(t, err)
	assert.Len(t, entries, 0)
}

func TestGenerateForAllTags_SingleTag(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: initial feature")
	gittest.Tag(t, "v1.0.0")

	entries, err := gen.GenerateForAllTags()
	require.NoError(t, err)
	assert.Len(t, entries, 1)
	assert.Equal(t, "1.0.0", entries[0].Version.VersionString())
	assert.Len(t, entries[0].Added, 1)
}

func TestGenerateForAllTags_MultipleTags(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: first feature")
	gittest.Tag(t, "v1.0.0")

	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "fix: a bug fix")
	gittest.Tag(t, "v1.0.1")

	entries, err := gen.GenerateForAllTags()
	require.NoError(t, err)
	assert.Len(t, entries, 2)
	// Newest first
	assert.Equal(t, "1.0.1", entries[0].Version.VersionString())
	assert.Len(t, entries[0].Fixed, 1)
	assert.Equal(t, "1.0.0", entries[1].Version.VersionString())
	assert.Len(t, entries[1].Added, 1)
}

func TestGenerateForLatestTag_NeedsTwoTags(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: something")
	gittest.Tag(t, "v1.0.0")

	_, err := gen.GenerateForLatestTag()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "need at least 2 tags")
}

func TestGenerateForLatestTag_Success(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: first")
	gittest.Tag(t, "v1.0.0")

	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "fix: second")
	gittest.Tag(t, "v1.0.1")

	entry, err := gen.GenerateForLatestTag()
	require.NoError(t, err)
	assert.Equal(t, "1.0.1", entry.Version.VersionString())
	assert.Len(t, entry.Fixed, 1)
}

func TestGenerateForUpcomingVersion(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: tagged feature")
	gittest.Tag(t, "v1.0.0")

	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "feat: upcoming feature")
	gittest.WriteFile(t, "c.txt", "c", 0644)
	gittest.StageFile(t, "c.txt")
	gittest.Commit(t, "fix: upcoming fix")

	upcoming := version.New(1, 1, 0)
	entry, err := gen.GenerateForUpcomingVersion(upcoming)
	require.NoError(t, err)
	assert.Equal(t, "1.1.0", entry.Version.VersionString())
	assert.Len(t, entry.Added, 1)
	assert.Len(t, entry.Fixed, 1)
}

func TestGenerateForUpcomingVersion_NoTags(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: first ever")

	upcoming := version.New(1, 0, 0)
	entry, err := gen.GenerateForUpcomingVersion(upcoming)
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", entry.Version.VersionString())
	assert.Len(t, entry.Added, 1)
}

func TestCommitCategorization(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: a feature")
	gittest.Tag(t, "v1.0.0")

	// Add various commit types
	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "feat!: breaking change")
	gittest.WriteFile(t, "c.txt", "c", 0644)
	gittest.StageFile(t, "c.txt")
	gittest.Commit(t, "perf: speed improvement")
	gittest.WriteFile(t, "d.txt", "d", 0644)
	gittest.StageFile(t, "d.txt")
	gittest.Commit(t, "refactor: restructure code")
	gittest.WriteFile(t, "e.txt", "e", 0644)
	gittest.StageFile(t, "e.txt")
	gittest.Commit(t, "security: fix vulnerability")
	gittest.WriteFile(t, "f.txt", "f", 0644)
	gittest.StageFile(t, "f.txt")
	gittest.Commit(t, "docs: update readme")
	gittest.WriteFile(t, "g.txt", "g", 0644)
	gittest.StageFile(t, "g.txt")
	gittest.Commit(t, "fix: a bug")

	upcoming := version.New(2, 0, 0)
	entry, err := gen.GenerateForUpcomingVersion(upcoming)
	require.NoError(t, err)

	// Breaking -> Changed, perf -> Changed, refactor -> Changed
	assert.Len(t, entry.Changed, 3)
	// security -> Security
	assert.Len(t, entry.Security, 1)
	// fix -> Fixed
	assert.Len(t, entry.Fixed, 1)
	// docs should be skipped
	assert.Len(t, entry.Added, 0)
}

func TestHasCommits(t *testing.T) {
	gen := newTestGenerator(t)

	empty := ChangelogEntry{Version: version.New(1, 0, 0)}
	assert.False(t, gen.hasCommits(empty))

	withAdded := ChangelogEntry{
		Version: version.New(1, 0, 0),
		Added:   []git.ConventionalCommit{{Type: "feat"}},
	}
	assert.True(t, gen.hasCommits(withAdded))

	withFixed := ChangelogEntry{
		Version: version.New(1, 0, 0),
		Fixed:   []git.ConventionalCommit{{Type: "fix"}},
	}
	assert.True(t, gen.hasCommits(withFixed))
}

func TestGenerateForAllTags_MixedPrefixes(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: first feature")
	gittest.Tag(t, "1.0.0") // no v prefix

	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "fix: a bug fix")
	gittest.Tag(t, "v1.0.1") // with v prefix

	entries, err := gen.GenerateForAllTags()
	require.NoError(t, err)
	assert.Len(t, entries, 2)
	// Newest first, both show without v prefix
	assert.Equal(t, "1.0.1", entries[0].Version.VersionString())
	assert.Equal(t, "1.0.0", entries[1].Version.VersionString())
}

func TestCategoriseCommits(t *testing.T) {
	v := version.New(1, 0, 0)

	commits := []git.ConventionalCommit{
		{Type: "feat", Description: "new feature"},
		{Type: "fix", Description: "bug fix"},
		{Type: "perf", Description: "speed up"},
		{Type: "refactor", Description: "restructure"},
		{Type: "security", Description: "patch vuln"},
		{Type: "feat", Breaking: true, Description: "breaking"},
		{Type: "docs", Description: "update readme"},
		{Type: "chore", Description: "update deps"},
		{Type: "test", Description: "add tests"},
		{Type: "ci", Description: "update pipeline"},
	}

	entry := categoriseCommits(v, commits)

	assert.Equal(t, v, entry.Version)
	assert.NotEmpty(t, entry.Date)

	// feat -> Added (only the non-breaking one)
	assert.Len(t, entry.Added, 1)
	assert.Equal(t, "new feature", entry.Added[0].Description)

	// breaking + perf + refactor -> Changed
	assert.Len(t, entry.Changed, 3)

	// fix -> Fixed
	assert.Len(t, entry.Fixed, 1)

	// security -> Security
	assert.Len(t, entry.Security, 1)

	// docs, chore, test, ci -> skipped
	assert.Len(t, entry.Deprecated, 0)
	assert.Len(t, entry.Removed, 0)
}
