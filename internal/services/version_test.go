package services

import (
	"testing"

	"ship/internal/git"
	"ship/internal/version"

	"github.com/purpleclay/gitz/gittest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestVersionService(t *testing.T) (*VersionService, *git.Service) {
	t.Helper()
	gittest.InitRepository(t)
	svc := git.NewService(git.Config{Path: "."})
	return NewVersionService(svc), svc
}

func TestCalculateNewVersion_ForcedPatch(t *testing.T) {
	vs, _ := newTestVersionService(t)
	current := version.New(1, 0, 0)
	result := vs.CalculateNewVersion(current, true, "patch", "")
	require.NotNil(t, result)
	assert.Equal(t, "1.0.1", result.VersionString())
}

func TestCalculateNewVersion_ForcedMinor(t *testing.T) {
	vs, _ := newTestVersionService(t)
	current := version.New(1, 0, 0)
	result := vs.CalculateNewVersion(current, true, "minor", "")
	require.NotNil(t, result)
	assert.Equal(t, "1.1.0", result.VersionString())
}

func TestCalculateNewVersion_ForcedMajor(t *testing.T) {
	vs, _ := newTestVersionService(t)
	current := version.New(1, 0, 0)
	result := vs.CalculateNewVersion(current, true, "major", "")
	require.NotNil(t, result)
	assert.Equal(t, "2.0.0", result.VersionString())
}

func TestCalculateNewVersion_ForcedInvalidType(t *testing.T) {
	vs, _ := newTestVersionService(t)
	current := version.New(1, 0, 0)
	result := vs.CalculateNewVersion(current, true, "invalid", "")
	assert.Nil(t, result)
}

func TestCalculateNewVersion_CustomVersion(t *testing.T) {
	vs, _ := newTestVersionService(t)
	current := version.New(1, 0, 0)
	result := vs.CalculateNewVersion(current, true, "", "2.0.0")
	require.NotNil(t, result)
	assert.Equal(t, "2.0.0", result.VersionString())
}

func TestCalculateNewVersion_CustomVersionInvalid(t *testing.T) {
	vs, _ := newTestVersionService(t)
	current := version.New(1, 0, 0)
	result := vs.CalculateNewVersion(current, true, "", "not-a-version")
	assert.Nil(t, result)
}

func TestCalculateNewVersion_CustomVersionNotGreater(t *testing.T) {
	vs, _ := newTestVersionService(t)
	current := version.New(2, 0, 0)
	result := vs.CalculateNewVersion(current, true, "", "1.0.0")
	assert.Nil(t, result)
}

func TestCalculateNewVersion_AutomaticBump(t *testing.T) {
	vs, _ := newTestVersionService(t)

	// Tag current version, then add a feat commit
	gittest.Tag(t, "v1.0.0")
	gittest.WriteFile(t, "f.txt", "content", 0644)
	gittest.StageFile(t, "f.txt")
	gittest.Commit(t, "feat: new feature")

	current := version.New(1, 0, 0)
	result := vs.CalculateNewVersion(current, false, "", "")
	require.NotNil(t, result)
	assert.Equal(t, "1.1.0", result.VersionString())
}

func TestCalculateNewVersion_AutomaticNoCommits(t *testing.T) {
	vs, _ := newTestVersionService(t)

	gittest.Tag(t, "v1.0.0")

	current := version.New(1, 0, 0)
	result := vs.CalculateNewVersion(current, false, "", "")
	assert.Nil(t, result)
}

func TestHasChangesSinceTag(t *testing.T) {
	vs, _ := newTestVersionService(t)

	gittest.Tag(t, "v1.0.0")

	t.Run("no changes", func(t *testing.T) {
		has, err := vs.HasChangesSinceTag(version.New(1, 0, 0))
		require.NoError(t, err)
		assert.False(t, has)
	})

	t.Run("with changes", func(t *testing.T) {
		gittest.WriteFile(t, "x.txt", "x", 0644)
		gittest.StageFile(t, "x.txt")
		gittest.Commit(t, "fix: something")

		has, err := vs.HasChangesSinceTag(version.New(1, 0, 0))
		require.NoError(t, err)
		assert.True(t, has)
	})
}
