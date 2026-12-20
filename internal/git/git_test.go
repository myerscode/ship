package git

import (
	"os/exec"
	"testing"

	"github.com/myerscode/ship/internal/version"

	"github.com/purpleclay/gitz/gittest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetLatestTag(t *testing.T) {
	t.Run("no tags", func(t *testing.T) {
		gittest.InitRepository(t)
		_, err := NewService(Config{Path: "."}).GetLatestTag()
		assert.ErrorIs(t, err, ErrNoTags)
	})

	t.Run("with semantic version tags", func(t *testing.T) {
		gittest.InitRepository(t)
		gittest.Tag(t, "v1.0.0")
		commitFile(t, "file1.txt", "feat: add new feature")
		gittest.Tag(t, "v1.1.0")
		commitFile(t, "file2.txt", "fix: bug fix")
		gittest.Tag(t, "v1.1.1")

		latestTag, err := NewService(Config{Path: "."}).GetLatestTag()
		require.NoError(t, err)
		assert.Equal(t, "1.1.1", latestTag.String())
	})

	t.Run("with mixed tag formats", func(t *testing.T) {
		gittest.InitRepository(t)
		gittest.Tag(t, "v2.0.0")
		commitFile(t, "file3.txt", "feat: another feature")
		gittest.Tag(t, "release-2.1.0") // not a semantic version, ignored
		commitFile(t, "file4.txt", "fix: another fix")
		gittest.Tag(t, "v2.1.1")

		latestTag, err := NewService(Config{Path: "."}).GetLatestTag()
		require.NoError(t, err)
		assert.Equal(t, "2.1.1", latestTag.String())
	})
}

func TestGetCommitsSinceTag(t *testing.T) {
	t.Run("commits since tag", func(t *testing.T) {
		gittest.InitRepository(t)
		gittest.Tag(t, "v1.0.0")
		commitFile(t, "file1.txt", "feat: add feature")
		commitFile(t, "file2.txt", "fix: bug fix")

		commits, err := NewService(Config{Path: "."}).GetCommitsSinceTag("v1.0.0")
		require.NoError(t, err)
		assert.Equal(t, []string{"fix: bug fix", "feat: add feature"}, messages(commits))
	})

	t.Run("no commits since tag", func(t *testing.T) {
		gittest.InitRepository(t)
		gittest.Tag(t, "v1.1.0")

		commits, err := NewService(Config{Path: "."}).GetCommitsSinceTag("v1.1.0")
		require.NoError(t, err)
		assert.Empty(t, commits)
	})

	t.Run("all commits when no tag specified", func(t *testing.T) {
		gittest.InitRepository(t)
		commitFile(t, "file1.txt", "feat: Rupert first")

		commits, err := NewService(Config{Path: "."}).GetCommitsSinceTag("")
		require.NoError(t, err)
		require.NotEmpty(t, commits)
		assert.Equal(t, "feat: Rupert first", commits[0].Message)
	})
}

func TestGetCommitsSinceTag_PipeInMessage(t *testing.T) {
	gittest.InitRepository(t)

	gittest.Tag(t, "v1.0.0")
	gittest.WriteFile(t, "pipe.txt", "content", 0644)
	gittest.StageFile(t, "pipe.txt")
	gittest.Commit(t, "feat: add A | B support")

	svc := NewService(Config{Path: "."})
	commits, err := svc.GetCommitsSinceTag("v1.0.0")
	require.NoError(t, err)
	assert.Equal(t, []string{"feat: add A | B support"}, messages(commits))
}

func TestCreateTag(t *testing.T) {
	gittest.InitRepository(t)
	svc := NewService(Config{Path: "."})

	require.NoError(t, svc.CreateTag("v1.0.0", "Release version 1.0.0"))

	tags, err := svc.GetAllTags()
	require.NoError(t, err)
	assert.Equal(t, []string{"1.0.0"}, versionStrings(tags))
}

func TestPushTag_ReachesTheRemote(t *testing.T) {
	gittest.InitRepository(t) // its origin is a bare repository
	svc := NewService(Config{Path: "."})
	require.NoError(t, svc.CreateTag("v1.0.0", "Release version 1.0.0"))

	require.NoError(t, svc.PushTag("v1.0.0"))

	remote, err := exec.Command("git", "ls-remote", "--tags", "origin").Output()
	require.NoError(t, err)
	assert.Contains(t, string(remote), "refs/tags/v1.0.0")
}

func TestIsClean(t *testing.T) {
	t.Run("clean repository", func(t *testing.T) {
		gittest.InitRepository(t)
		clean, err := NewService(Config{Path: "."}).IsClean()
		require.NoError(t, err)
		assert.True(t, clean)
	})

	t.Run("dirty repository", func(t *testing.T) {
		gittest.InitRepository(t)
		gittest.WriteFile(t, "untracked.txt", "content", 0644)

		clean, err := NewService(Config{Path: "."}).IsClean()
		require.NoError(t, err)
		assert.False(t, clean)
	})
}

func TestParseConventionalCommit(t *testing.T) {
	tests := []struct {
		name     string
		commit   Commit
		expected *ConventionalCommit
	}{
		{
			name: "basic feat commit",
			commit: Commit{
				Hash:    "abc123",
				Message: "feat: add new feature",
				Author:  "John Doe",
				Date:    "2023-01-01",
			},
			expected: &ConventionalCommit{
				Type:        "feat",
				Valid:       true,
				Description: "add new feature",
				Hash:        "abc123",
				Author:      "John Doe",
				Date:        "2023-01-01",
			},
		},
		{
			name: "fix commit with scope",
			commit: Commit{
				Hash:    "def456",
				Message: "fix(auth): resolve login issue",
				Author:  "Jane Smith",
				Date:    "2023-01-02",
			},
			expected: &ConventionalCommit{
				Type:        "fix",
				Valid:       true,
				Scope:       "auth",
				Description: "resolve login issue",
				Hash:        "def456",
				Author:      "Jane Smith",
				Date:        "2023-01-02",
			},
		},
		{
			name: "breaking change with exclamation",
			commit: Commit{
				Hash:    "ghi789",
				Message: "feat!: remove deprecated API",
				Author:  "Bob Wilson",
				Date:    "2023-01-03",
			},
			expected: &ConventionalCommit{
				Type:        "feat",
				Valid:       true,
				Description: "remove deprecated API",
				Breaking:    true,
				Hash:        "ghi789",
				Author:      "Bob Wilson",
				Date:        "2023-01-03",
			},
		},
		{
			name: "commit with body and footer",
			commit: Commit{
				Hash:    "jkl012",
				Message: "feat: add user authentication\n\nImplement JWT-based authentication system\n\nBREAKING CHANGE: API endpoints now require authentication",
				Author:  "Alice Brown",
				Date:    "2023-01-04",
			},
			expected: &ConventionalCommit{
				Type:        "feat",
				Valid:       true,
				Description: "add user authentication",
				Body:        "Implement JWT-based authentication system",
				Footer:      "BREAKING CHANGE: API endpoints now require authentication",
				Breaking:    true,
				Hash:        "jkl012",
				Author:      "Alice Brown",
				Date:        "2023-01-04",
			},
		},
		{
			name: "non-conventional commit",
			commit: Commit{
				Hash:    "mno345",
				Message: "Update README",
				Author:  "Charlie Davis",
				Date:    "2023-01-05",
			},
			expected: &ConventionalCommit{
				Type:        "other",
				Description: "Update README",
				Hash:        "mno345",
				Author:      "Charlie Davis",
				Date:        "2023-01-05",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ParseConventionalCommit(tt.commit)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDetermineBumpType(t *testing.T) {
	tests := []struct {
		name     string
		commits  []ConventionalCommit
		major    []string
		minor    []string
		expected string
	}{
		{
			name: "breaking change - major bump",
			commits: []ConventionalCommit{
				{Type: "feat", Breaking: true},
				{Type: "fix"},
			},
			major:    []string{},
			minor:    []string{"feat"},
			expected: version.BumpMajor,
		},
		{
			name: "configured major type - major bump",
			commits: []ConventionalCommit{
				{Type: "breaking"},
				{Type: "fix"},
			},
			major:    []string{"breaking"},
			minor:    []string{"feat"},
			expected: version.BumpMajor,
		},
		{
			name: "feature - minor bump",
			commits: []ConventionalCommit{
				{Type: "feat"},
				{Type: "fix"},
			},
			major:    []string{},
			minor:    []string{"feat"},
			expected: version.BumpMinor,
		},
		{
			name: "only fixes - patch bump",
			commits: []ConventionalCommit{
				{Type: "fix"},
				{Type: "perf"},
			},
			major:    []string{},
			minor:    []string{"feat"},
			expected: version.BumpPatch,
		},
		{
			name: "no conventional commits - patch bump",
			commits: []ConventionalCommit{
				{Type: "other"},
				{Type: "docs"},
			},
			major:    []string{},
			minor:    []string{"feat"},
			expected: version.BumpPatch,
		},
		{
			name:     "empty commits - patch bump",
			commits:  []ConventionalCommit{},
			major:    []string{},
			minor:    []string{"feat"},
			expected: version.BumpPatch,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DetermineBumpType(tt.commits, tt.major, tt.minor)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetAllTags(t *testing.T) {
	t.Run("no tags", func(t *testing.T) {
		gittest.InitRepository(t)
		tags, err := NewService(Config{Path: "."}).GetAllTags()
		require.NoError(t, err)
		assert.Empty(t, tags)
	})

	t.Run("multiple tags sorted", func(t *testing.T) {
		gittest.InitRepository(t)
		gittest.Tag(t, "v1.0.0")
		commitFile(t, "file1.txt", "feat: feature")
		gittest.Tag(t, "v2.0.0")
		commitFile(t, "file2.txt", "fix: fix")
		gittest.Tag(t, "v1.1.0")
		gittest.Tag(t, "invalid-tag") // ignored

		tags, err := NewService(Config{Path: "."}).GetAllTags()
		require.NoError(t, err)
		assert.Equal(t, []string{"1.0.0", "1.1.0", "2.0.0"}, versionStrings(tags))
	})
}

func TestValidateClean(t *testing.T) {
	t.Run("clean repo returns nil", func(t *testing.T) {
		gittest.InitRepository(t)
		assert.NoError(t, NewService(Config{Path: "."}).ValidateClean())
	})

	t.Run("dirty repo returns error", func(t *testing.T) {
		gittest.InitRepository(t)
		gittest.WriteFile(t, "dirty.txt", "content", 0644)

		err := NewService(Config{Path: "."}).ValidateClean()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "uncommitted changes")
	})
}

func TestGetCurrentVersion(t *testing.T) {
	t.Run("no tags returns 0.0.0", func(t *testing.T) {
		gittest.InitRepository(t)
		v, err := NewService(Config{Path: "."}).GetCurrentVersion()
		require.NoError(t, err)
		assert.Equal(t, "0.0.0", v.String())
	})

	t.Run("with tags returns latest", func(t *testing.T) {
		gittest.InitRepository(t)
		gittest.Tag(t, "v1.0.0")
		commitFile(t, "f.txt", "feat: something")
		gittest.Tag(t, "v1.2.0")

		v, err := NewService(Config{Path: "."}).GetCurrentVersion()
		require.NoError(t, err)
		assert.Equal(t, "1.2.0", v.String())
	})
}

func TestCreateVersionTag(t *testing.T) {
	gittest.InitRepository(t)

	svc := NewService(Config{Path: "."})
	v := version.New(2, 3, 4)
	err := svc.CreateVersionTag(v)
	require.NoError(t, err)

	// Verify tag was created with v prefix
	tags, err := svc.GetAllTags()
	require.NoError(t, err)
	assert.Equal(t, []string{"2.3.4"}, versionStrings(tags))
}

func TestCommitFile(t *testing.T) {
	gittest.InitRepository(t)

	svc := NewService(Config{Path: "."})

	// Record original git config values
	origName, _ := exec.Command("git", "config", "user.name").Output()
	origEmail, _ := exec.Command("git", "config", "user.email").Output()

	// Create a file and commit it via Commit
	gittest.WriteFile(t, "newfile.txt", "hello", 0644)
	err := svc.Commit("newfile.txt", "Test User", "test@example.com", "chore: add newfile")
	require.NoError(t, err)

	// Repo should be clean after commit
	clean, err := svc.IsClean()
	require.NoError(t, err)
	assert.True(t, clean)

	// Verify local git config was NOT mutated
	afterName, _ := exec.Command("git", "config", "user.name").Output()
	afterEmail, _ := exec.Command("git", "config", "user.email").Output()
	assert.Equal(t, string(origName), string(afterName), "git user.name should not be mutated")
	assert.Equal(t, string(origEmail), string(afterEmail), "git user.email should not be mutated")
}

func TestCommitFile_UsesProvidedAuthor(t *testing.T) {
	gittest.InitRepository(t)

	svc := NewService(Config{Path: "."})

	gittest.WriteFile(t, "authored.txt", "content", 0644)
	err := svc.Commit("authored.txt", "Custom Author", "custom@example.com", "chore: authored commit")
	require.NoError(t, err)

	// Verify the commit used the provided author
	commits, err := svc.GetCommitsSinceTag("")
	require.NoError(t, err)
	require.NotEmpty(t, commits)
	assert.Equal(t, "Custom Author", commits[0].Author)
	assert.Equal(t, "custom@example.com", commits[0].AuthorEmail)
}

func TestCommitEmptyWithUser(t *testing.T) {
	gittest.InitRepository(t)

	svc := NewService(Config{Path: "."})
	err := svc.CommitEmpty("Test User", "test@example.com", "chore: empty commit")
	require.NoError(t, err)

	// Verify the commit exists by checking log
	commits, err := svc.GetCommitsSinceTag("")
	require.NoError(t, err)
	require.NotEmpty(t, commits)
	assert.Equal(t, "chore: empty commit", commits[0].Message)
}

func TestGetCommitsSinceVersion(t *testing.T) {
	t.Run("zero version returns all commits", func(t *testing.T) {
		gittest.InitRepository(t)
		commitFile(t, "a.txt", "feat: Arthur start")

		commits, err := NewService(Config{Path: "."}).GetCommitsSinceVersion(version.New(0, 0, 0))
		require.NoError(t, err)
		require.NotEmpty(t, commits)
		assert.Equal(t, "feat: Arthur start", commits[0].Message)
	})

	t.Run("returns commits since tagged version", func(t *testing.T) {
		gittest.InitRepository(t)
		gittest.Tag(t, "v1.0.0")
		commitFile(t, "a.txt", "feat: new thing")

		commits, err := NewService(Config{Path: "."}).GetCommitsSinceVersion(version.New(1, 0, 0))
		require.NoError(t, err)
		assert.Equal(t, []string{"feat: new thing"}, messages(commits))
	})
}

func TestGetCommitsBetweenTags(t *testing.T) {
	gittest.InitRepository(t)

	gittest.Tag(t, "v1.0.0")
	gittest.WriteFile(t, "b1.txt", "b1", 0644)
	gittest.StageFile(t, "b1.txt")
	gittest.Commit(t, "feat: between commit")
	gittest.Tag(t, "v2.0.0")

	svc := NewService(Config{Path: "."})
	commits, err := svc.GetCommitsBetweenTags("v1.0.0", "v2.0.0")
	require.NoError(t, err)
	assert.Equal(t, []string{"feat: between commit"}, messages(commits))
}

func TestGetCommitsUpToTag(t *testing.T) {
	gittest.InitRepository(t)

	gittest.WriteFile(t, "c1.txt", "c1", 0644)
	gittest.StageFile(t, "c1.txt")
	gittest.Commit(t, "feat: first")
	gittest.Tag(t, "v1.0.0")

	svc := NewService(Config{Path: "."})
	commits, err := svc.GetCommitsUpToTag("v1.0.0")
	require.NoError(t, err)
	require.NotEmpty(t, commits)
	assert.Equal(t, "feat: first", commits[0].Message)
}

func TestGetCommitsUpToVersion(t *testing.T) {
	gittest.InitRepository(t)

	gittest.WriteFile(t, "c1.txt", "c1", 0644)
	gittest.StageFile(t, "c1.txt")
	gittest.Commit(t, "feat: first")
	gittest.Tag(t, "v1.0.0")

	svc := NewService(Config{Path: "."})
	v := version.New(1, 0, 0)
	commits, err := svc.GetCommitsUpToVersion(v)
	require.NoError(t, err)
	require.NotEmpty(t, commits)
	assert.Equal(t, "feat: first", commits[0].Message)
}

func TestGetCommitsBetweenVersions(t *testing.T) {
	gittest.InitRepository(t)

	gittest.Tag(t, "v1.0.0")
	gittest.WriteFile(t, "b1.txt", "b1", 0644)
	gittest.StageFile(t, "b1.txt")
	gittest.Commit(t, "feat: between commit")
	gittest.Tag(t, "v2.0.0")

	svc := NewService(Config{Path: "."})
	from := version.New(1, 0, 0)
	to := version.New(2, 0, 0)
	commits, err := svc.GetCommitsBetweenVersions(from, to)
	require.NoError(t, err)
	assert.Equal(t, []string{"feat: between commit"}, messages(commits))
}

func TestGetCommitsBetweenVersions_MixedPrefixes(t *testing.T) {
	gittest.InitRepository(t)

	// Tag without v prefix
	gittest.Tag(t, "1.0.0")
	gittest.WriteFile(t, "m1.txt", "m1", 0644)
	gittest.StageFile(t, "m1.txt")
	gittest.Commit(t, "feat: mixed commit")
	// Tag with v prefix
	gittest.Tag(t, "v2.0.0")

	svc := NewService(Config{Path: "."})
	from := version.New(1, 0, 0)
	to := version.New(2, 0, 0)
	commits, err := svc.GetCommitsBetweenVersions(from, to)
	require.NoError(t, err)
	assert.Equal(t, []string{"feat: mixed commit"}, messages(commits))
}

func TestResolveVersionTag(t *testing.T) {
	gittest.InitRepository(t)

	gittest.Tag(t, "1.0.0")
	gittest.WriteFile(t, "r.txt", "r", 0644)
	gittest.StageFile(t, "r.txt")
	gittest.Commit(t, "feat: something")
	gittest.Tag(t, "v2.0.0")

	svc := NewService(Config{Path: "."})

	t.Run("resolves tag without v prefix", func(t *testing.T) {
		tag, err := svc.resolveVersionTag(version.New(1, 0, 0))
		require.NoError(t, err)
		assert.Equal(t, "1.0.0", tag)
	})

	t.Run("resolves tag with v prefix", func(t *testing.T) {
		tag, err := svc.resolveVersionTag(version.New(2, 0, 0))
		require.NoError(t, err)
		assert.Equal(t, "v2.0.0", tag)
	})

	t.Run("returns error for missing version", func(t *testing.T) {
		_, err := svc.resolveVersionTag(version.New(9, 9, 9))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "tag not found")
	})
}

func TestGetTagHistory(t *testing.T) {
	t.Run("no tags returns nil", func(t *testing.T) {
		gittest.InitRepository(t)
		infos, err := NewService(Config{Path: "."}).GetTagHistory()
		require.NoError(t, err)
		assert.Nil(t, infos)
	})

	t.Run("returns tags latest first with metadata", func(t *testing.T) {
		gittest.InitRepository(t)
		gittest.Tag(t, "v1.0.0")
		commitFile(t, "h.txt", "feat: second")
		gittest.Tag(t, "v2.0.0")
		head, err := exec.Command("git", "rev-parse", "HEAD").Output()
		require.NoError(t, err)

		infos, err := NewService(Config{Path: "."}).GetTagHistory()
		require.NoError(t, err)
		assert.Equal(t, []string{"v2.0.0", "v1.0.0"}, tagNamesOf(infos))
		assert.Equal(t, string(head)[:8], infos[0].Hash)
		assert.Regexp(t, `^\d{2} [A-Z][a-z]+ \d{4} at \d{2}:\d{2}:\d{2}$`, infos[0].Date)
	})
}
