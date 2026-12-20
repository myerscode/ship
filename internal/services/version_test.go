package services

import (
	"fmt"
	"testing"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/version"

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

// preReleaseBump tags tag, adds one commit per message and returns the bump of the tag's version.
func preReleaseBump(t *testing.T, tag string, force bool, bumpType string, messages ...string) (*version.Version, error) {
	t.Helper()
	vs, _ := newTestVersionService(t)
	gittest.Tag(t, "v"+tag)
	for i, msg := range messages {
		name := fmt.Sprintf("f%d.txt", i)
		gittest.WriteFile(t, name, "content", 0644)
		gittest.StageFile(t, name)
		gittest.Commit(t, msg)
	}
	current, err := version.Parse(tag)
	require.NoError(t, err)
	return vs.CalculateNewVersion(current, force, bumpType, "")
}

func TestCalculateNewVersion_PreReleaseGraduation(t *testing.T) {
	tests := []struct {
		name     string
		tag      string
		force    bool
		bumpType string
		commits  []string
		want     string
	}{
		{"rc and fix", "2.0.0-rc.1", false, "", []string{"fix: Rupert fix"}, "2.0.0"},
		{"X.0.0 rc and feat", "2.0.0-rc.1", false, "", []string{"feat: Gerald feature"}, "2.0.0"},
		{"rc and breaking", "2.0.0-rc.1", false, "", []string{"feat!: Arthur breaks"}, "3.0.0"},
		{"rc with no new commits", "2.0.0-rc.1", false, "", nil, "2.0.0"},
		{"forced patch", "2.0.0-rc.1", true, "patch", nil, "2.0.0"},
		{"X.Y.0 rc and feat", "1.2.0-rc.1", false, "", []string{"feat: Gerald feature"}, "1.2.0"},
		{"X.Y.Z rc and feat", "1.2.3-rc.1", false, "", []string{"feat: Gerald feature"}, "1.3.0"},
		{"stable and fix", "1.2.3", false, "", []string{"fix: Rupert fix"}, "1.2.4"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := preReleaseBump(t, tt.tag, tt.force, tt.bumpType, tt.commits...)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.String())
		})
	}
}

func TestCalculateNewVersion_ForcedBumpFromPreRelease(t *testing.T) {
	tests := []struct {
		current, bumpType, want string
	}{
		{"1.2.0-rc.1", "patch", "1.2.0"},
		{"1.2.0-rc.1", "minor", "1.2.0"},
		{"1.2.0-rc.1", "major", "2.0.0"},
		{"2.0.0-rc.1", "major", "2.0.0"},
		{"2.0.0-rc.1", "minor", "2.0.0"},
		{"1.2.3-beta.2", "patch", "1.2.3"},
		{"1.2.3-beta.2", "minor", "1.3.0"},
		{"1.2.3-beta.2", "major", "2.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.current+" "+tt.bumpType, func(t *testing.T) {
			current, err := version.Parse(tt.current)
			require.NoError(t, err)

			got, err := NewVersionService(nil).CalculateNewVersion(current, true, tt.bumpType, "")

			require.NoError(t, err)
			assert.Equal(t, tt.want, got.String())
		})
	}
}
