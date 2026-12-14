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
	result, err := vs.CalculateNewVersion(current, true, "patch", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "1.0.1", result.String())
}

func TestCalculateNewVersion_ForcedMinor(t *testing.T) {
	vs, _ := newTestVersionService(t)
	current := version.New(1, 0, 0)
	result, err := vs.CalculateNewVersion(current, true, "minor", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "1.1.0", result.String())
}

func TestCalculateNewVersion_ForcedMajor(t *testing.T) {
	vs, _ := newTestVersionService(t)
	current := version.New(1, 0, 0)
	result, err := vs.CalculateNewVersion(current, true, "major", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "2.0.0", result.String())
}

func TestCalculateNewVersion_ForcedInvalidType(t *testing.T) {
	vs, _ := newTestVersionService(t)
	current := version.New(1, 0, 0)
	result, err := vs.CalculateNewVersion(current, true, "invalid", "")
	assert.Nil(t, result)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid bump type")
	assert.Contains(t, err.Error(), "invalid")
}

func TestCalculateNewVersion_CustomVersion(t *testing.T) {
	vs, _ := newTestVersionService(t)
	current := version.New(1, 0, 0)
	result, err := vs.CalculateNewVersion(current, true, "", "2.0.0")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "2.0.0", result.String())
}

func TestCalculateNewVersion_CustomVersionInvalid(t *testing.T) {
	vs, _ := newTestVersionService(t)
	current := version.New(1, 0, 0)
	result, err := vs.CalculateNewVersion(current, true, "", "not-a-version")
	assert.Nil(t, result)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid custom version")
}

func TestCalculateNewVersion_CustomVersionNotGreater(t *testing.T) {
	vs, _ := newTestVersionService(t)
	current := version.New(2, 0, 0)
	result, err := vs.CalculateNewVersion(current, true, "", "1.0.0")
	assert.Nil(t, result)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "must be greater than")
}

func TestCalculateNewVersion_AutomaticBump(t *testing.T) {
	vs, _ := newTestVersionService(t)

	// Tag current version, then add a feat commit
	gittest.Tag(t, "v1.0.0")
	gittest.WriteFile(t, "f.txt", "content", 0644)
	gittest.StageFile(t, "f.txt")
	gittest.Commit(t, "feat: new feature")

	current := version.New(1, 0, 0)
	result, err := vs.CalculateNewVersion(current, false, "", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "1.1.0", result.String())
}

func TestCalculateNewVersion_AutomaticNoCommits(t *testing.T) {
	vs, _ := newTestVersionService(t)

	gittest.Tag(t, "v1.0.0")

	current := version.New(1, 0, 0)
	result, err := vs.CalculateNewVersion(current, false, "", "")
	assert.Nil(t, result)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no new commits found")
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

func TestCalculateNewVersion_AutomaticPatchFromPreReleaseGraduates(t *testing.T) {
	vs, _ := newTestVersionService(t)
	gittest.Tag(t, "v2.0.0-rc.1")
	gittest.WriteFile(t, "f.txt", "content", 0644)
	gittest.StageFile(t, "f.txt")
	gittest.Commit(t, "fix: Rupert fix")

	current, err := version.Parse("2.0.0-rc.1")
	require.NoError(t, err)
	result, err := vs.CalculateNewVersion(current, false, "", "")
	require.NoError(t, err)
	assert.Equal(t, "2.0.0", result.String())

	forced, err := vs.CalculateNewVersion(current, true, "patch", "")
	require.NoError(t, err)
	assert.Equal(t, "2.0.1", forced.String(), "an explicit patch bump is unchanged")
}
