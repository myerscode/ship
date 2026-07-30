package git

import (
	"os/exec"
	"testing"

	"ship/internal/version"

	"github.com/purpleclay/gitz/gittest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewService(t *testing.T) {
	svc := NewService(Config{Path: "/test/path"})
	assert.Equal(t, "/test/path", svc.config.Path)
}

func TestGetLatestTag(t *testing.T) {
	gittest.InitRepository(t)

	t.Run("no tags", func(t *testing.T) {
		svc := NewService(Config{Path: "."})
		_, err := svc.GetLatestTag()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "no tags found")
	})

	t.Run("with semantic version tags", func(t *testing.T) {
		gittest.Tag(t, "v1.0.0")
		gittest.WriteFile(t, "file1.txt", "content1", 0644)
		gittest.StageFile(t, "file1.txt")
		gittest.Commit(t, "feat: add new feature")
		gittest.Tag(t, "v1.1.0")
		gittest.WriteFile(t, "file2.txt", "content2", 0644)
		gittest.StageFile(t, "file2.txt")
		gittest.Commit(t, "fix: bug fix")
		gittest.Tag(t, "v1.1.1")

		svc := NewService(Config{Path: "."})
		latestTag, err := svc.GetLatestTag()
		require.NoError(t, err)
		assert.Equal(t, "1.1.1", latestTag.VersionString())
	})

	t.Run("with mixed tag formats", func(t *testing.T) {
		gittest.Tag(t, "v2.0.0")
		gittest.WriteFile(t, "file3.txt", "content3", 0644)
		gittest.StageFile(t, "file3.txt")
		gittest.Commit(t, "feat: another feature")
		gittest.Tag(t, "release-2.1.0") // Invalid semver format
		gittest.WriteFile(t, "file4.txt", "content4", 0644)
		gittest.StageFile(t, "file4.txt")
		gittest.Commit(t, "fix: another fix")
		gittest.Tag(t, "v2.1.1")

		svc := NewService(Config{Path: "."})
		latestTag, err := svc.GetLatestTag()
		require.NoError(t, err)
		assert.Equal(t, "2.1.1", latestTag.VersionString())
	})
}

func TestGetCommitsSinceTag(t *testing.T) {
	gittest.InitRepository(t)

	t.Run("commits since tag", func(t *testing.T) {
		gittest.Tag(t, "v1.0.0")
		gittest.WriteFile(t, "file1.txt", "content1", 0644)
		gittest.StageFile(t, "file1.txt")
		gittest.Commit(t, "feat: add feature")
		gittest.WriteFile(t, "file2.txt", "content2", 0644)
		gittest.StageFile(t, "file2.txt")
		gittest.Commit(t, "fix: bug fix")

		svc := NewService(Config{Path: "."})
		commits, err := svc.GetCommitsSinceTag("v1.0.0")
		require.NoError(t, err)
		assert.Len(t, commits, 2)
		assert.Equal(t, "fix: bug fix", commits[0].Message)
		assert.Equal(t, "feat: add feature", commits[1].Message)
	})

	t.Run("no commits since tag", func(t *testing.T) {
		gittest.Tag(t, "v1.1.0")

		svc := NewService(Config{Path: "."})
		commits, err := svc.GetCommitsSinceTag("v1.1.0")
		require.NoError(t, err)
		assert.Len(t, commits, 0)
	})

	t.Run("all commits when no tag specified", func(t *testing.T) {
		svc := NewService(Config{Path: "."})
		commits, err := svc.GetCommitsSinceTag("")
		require.NoError(t, err)
		assert.Greater(t, len(commits), 0)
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
	require.Len(t, commits, 1)
	assert.Equal(t, "feat: add A | B support", commits[0].Message)
}

func TestCreateAndPushTag(t *testing.T) {
	gittest.InitRepository(t)

	t.Run("create tag", func(t *testing.T) {
		svc := NewService(Config{Path: "."})
		err := svc.CreateTag("v1.0.0", "Release version 1.0.0")
		assert.NoError(t, err)

		// Verify tag was created
		tags, err := svc.GetAllTags()
		require.NoError(t, err)
		assert.Len(t, tags, 1)
		assert.Equal(t, "1.0.0", tags[0].VersionString())
	})
}

func TestGetCurrentBranch(t *testing.T) {
	gittest.InitRepository(t)

	svc := NewService(Config{Path: "."})
	branch, err := svc.GetCurrentBranch()
	require.NoError(t, err)
	// Default branch is usually "main" or "master"
	assert.Contains(t, []string{"main", "master"}, branch)
}

func TestIsClean(t *testing.T) {
	gittest.InitRepository(t)

	t.Run("clean repository", func(t *testing.T) {
		svc := NewService(Config{Path: "."})
		clean, err := svc.IsClean()
		require.NoError(t, err)
		assert.True(t, clean)
	})

	t.Run("dirty repository", func(t *testing.T) {
		gittest.WriteFile(t, "untracked.txt", "content", 0644)

		svc := NewService(Config{Path: "."})
		clean, err := svc.IsClean()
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
		patch    []string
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
			patch:    []string{"fix", "perf"},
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
			patch:    []string{"fix", "perf"},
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
			patch:    []string{"fix", "perf"},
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
			patch:    []string{"fix", "perf"},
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
			patch:    []string{"fix", "perf"},
			expected: version.BumpPatch,
		},
		{
			name:     "empty commits - patch bump",
			commits:  []ConventionalCommit{},
			major:    []string{},
			minor:    []string{"feat"},
			patch:    []string{"fix", "perf"},
			expected: version.BumpPatch,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DetermineBumpType(tt.commits, tt.major, tt.minor, tt.patch)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetAllTags(t *testing.T) {
	gittest.InitRepository(t)

	t.Run("no tags", func(t *testing.T) {
		svc := NewService(Config{Path: "."})
		tags, err := svc.GetAllTags()
		require.NoError(t, err)
		assert.Len(t, tags, 0)
	})

	t.Run("multiple tags sorted", func(t *testing.T) {
		gittest.Tag(t, "v1.0.0")
		gittest.WriteFile(t, "file1.txt", "content1", 0644)
		gittest.StageFile(t, "file1.txt")
		gittest.Commit(t, "feat: feature")
		gittest.Tag(t, "v2.0.0")
		gittest.WriteFile(t, "file2.txt", "content2", 0644)
		gittest.StageFile(t, "file2.txt")
		gittest.Commit(t, "fix: fix")
		gittest.Tag(t, "v1.1.0")
		gittest.Tag(t, "invalid-tag") // Should be ignored

		svc := NewService(Config{Path: "."})
		tags, err := svc.GetAllTags()
		require.NoError(t, err)
		assert.Len(t, tags, 3)

		// Should be sorted in ascending order
		assert.Equal(t, "1.0.0", tags[0].VersionString())
		assert.Equal(t, "1.1.0", tags[1].VersionString())
		assert.Equal(t, "2.0.0", tags[2].VersionString())
	})
}

func TestValidateClean(t *testing.T) {
	gittest.InitRepository(t)

	t.Run("clean repo returns nil", func(t *testing.T) {
		svc := NewService(Config{Path: "."})
		err := svc.ValidateClean()
		assert.NoError(t, err)
	})

	t.Run("dirty repo returns error", func(t *testing.T) {
		gittest.WriteFile(t, "dirty.txt", "content", 0644)

		svc := NewService(Config{Path: "."})
		err := svc.ValidateClean()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "uncommitted changes")
	})
}

func TestGetCurrentVersion(t *testing.T) {
	gittest.InitRepository(t)

	t.Run("no tags returns 0.0.0", func(t *testing.T) {
		svc := NewService(Config{Path: "."})
		v, err := svc.GetCurrentVersion()
		require.NoError(t, err)
		assert.Equal(t, "0.0.0", v.VersionString())
	})

	t.Run("with tags returns latest", func(t *testing.T) {
		gittest.Tag(t, "v1.0.0")
		gittest.WriteFile(t, "f.txt", "c", 0644)
		gittest.StageFile(t, "f.txt")
		gittest.Commit(t, "feat: something")
		gittest.Tag(t, "v1.2.0")

		svc := NewService(Config{Path: "."})
		v, err := svc.GetCurrentVersion()
		require.NoError(t, err)
		assert.Equal(t, "1.2.0", v.VersionString())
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
	assert.Len(t, tags, 1)
	assert.Equal(t, "2.3.4", tags[0].VersionString())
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
	assert.Greater(t, len(commits), 0)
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
	assert.Greater(t, len(commits), 0)
	assert.Equal(t, "chore: empty commit", commits[0].Message)
}

func TestGetCommitsSinceVersion(t *testing.T) {
	gittest.InitRepository(t)

	t.Run("zero version returns all commits", func(t *testing.T) {
		svc := NewService(Config{Path: "."})
		v := version.New(0, 0, 0)
		commits, err := svc.GetCommitsSinceVersion(v)
		require.NoError(t, err)
		assert.Greater(t, len(commits), 0)
	})

	t.Run("returns commits since tagged version", func(t *testing.T) {
		gittest.Tag(t, "v1.0.0")
		gittest.WriteFile(t, "a.txt", "a", 0644)
		gittest.StageFile(t, "a.txt")
		gittest.Commit(t, "feat: new thing")

		svc := NewService(Config{Path: "."})
		v := version.New(1, 0, 0)
		commits, err := svc.GetCommitsSinceVersion(v)
		require.NoError(t, err)
		assert.Len(t, commits, 1)
		assert.Equal(t, "feat: new thing", commits[0].Message)
	})
}

func TestGetTagCommitInfo(t *testing.T) {
	gittest.InitRepository(t)

	gittest.Tag(t, "v1.0.0")

	svc := NewService(Config{Path: "."})
	commit, err := svc.GetTagCommitInfo("v1.0.0")
	require.NoError(t, err)
	assert.NotEmpty(t, commit.Hash)
	assert.NotEmpty(t, commit.Author)
	assert.NotEmpty(t, commit.Date)
}

func TestGetVersionTagCommitInfo(t *testing.T) {
	gittest.InitRepository(t)

	// Create tag with v prefix
	gittest.Tag(t, "v3.0.0")

	svc := NewService(Config{Path: "."})

	// GetVersionTagCommitInfo should find it even though version string is "3.0.0" (no v)
	v := version.New(3, 0, 0)
	commit, err := svc.GetVersionTagCommitInfo(v)
	require.NoError(t, err)
	assert.NotEmpty(t, commit.Hash)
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
	assert.Len(t, commits, 1)
	assert.Equal(t, "feat: between commit", commits[0].Message)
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
	assert.Greater(t, len(commits), 0)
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
	assert.Greater(t, len(commits), 0)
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
	assert.Len(t, commits, 1)
	assert.Equal(t, "feat: between commit", commits[0].Message)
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
	assert.Len(t, commits, 1)
	assert.Equal(t, "feat: mixed commit", commits[0].Message)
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
	gittest.InitRepository(t)

	t.Run("no tags returns nil", func(t *testing.T) {
		svc := NewService(Config{Path: "."})
		infos, err := svc.GetTagHistory()
		require.NoError(t, err)
		assert.Nil(t, infos)
	})

	t.Run("returns tags latest first with metadata", func(t *testing.T) {
		gittest.Tag(t, "v1.0.0")
		gittest.WriteFile(t, "h.txt", "h", 0644)
		gittest.StageFile(t, "h.txt")
		gittest.Commit(t, "feat: second")
		gittest.Tag(t, "v2.0.0")

		svc := NewService(Config{Path: "."})
		infos, err := svc.GetTagHistory()
		require.NoError(t, err)
		require.Len(t, infos, 2)

		// Latest first
		assert.Equal(t, "2.0.0", infos[0].Tag)
		assert.Equal(t, "1.0.0", infos[1].Tag)

		// Metadata populated
		assert.NotEmpty(t, infos[0].Committer)
		assert.NotEmpty(t, infos[0].Hash)
		assert.NotEmpty(t, infos[0].Date)
		assert.Len(t, infos[0].Hash, 8)
	})
}
