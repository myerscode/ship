package git

import (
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
		expected string
	}{
		{
			name: "breaking change - major bump",
			commits: []ConventionalCommit{
				{Type: "feat", Breaking: true},
				{Type: "fix"},
			},
			expected: version.BumpMajor,
		},
		{
			name: "feature - minor bump",
			commits: []ConventionalCommit{
				{Type: "feat"},
				{Type: "fix"},
			},
			expected: version.BumpMinor,
		},
		{
			name: "only fixes - patch bump",
			commits: []ConventionalCommit{
				{Type: "fix"},
				{Type: "perf"},
			},
			expected: version.BumpPatch,
		},
		{
			name: "no conventional commits - patch bump",
			commits: []ConventionalCommit{
				{Type: "other"},
				{Type: "docs"},
			},
			expected: version.BumpPatch,
		},
		{
			name:     "empty commits - patch bump",
			commits:  []ConventionalCommit{},
			expected: version.BumpPatch,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DetermineBumpType(tt.commits)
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
