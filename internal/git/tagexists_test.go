package git

import (
	"os/exec"
	"testing"

	"github.com/myerscode/ship/internal/version"

	"github.com/purpleclay/gitz/gittest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTagExists(t *testing.T) {
	gittest.InitRepository(t)
	gittest.Tag(t, "v1.0.0")
	gittest.Tag(t, "2.0.0")
	svc := NewService(Config{Path: "."})

	for v, want := range map[*version.Version]bool{
		version.New(1, 0, 0): true,
		version.New(2, 0, 0): true,
		version.New(3, 0, 0): false,
	} {
		got, err := svc.TagExists(v)
		require.NoError(t, err)
		assert.Equal(t, want, got, v.String())
	}
}

func TestIsDetachedHead(t *testing.T) {
	gittest.InitRepository(t)
	gittest.WriteFile(t, "Rupert.txt", "r", 0644)
	gittest.StageFile(t, "Rupert.txt")
	gittest.Commit(t, "feat: Rupert")
	svc := NewService(Config{Path: "."})
	assert.False(t, svc.IsDetachedHead())

	require.NoError(t, exec.Command("git", "checkout", "-q", "--detach").Run())

	assert.True(t, svc.IsDetachedHead())
}

func TestEnsureTagFree(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "tag", "v1.0.0")
	svc := NewService(Config{Path: dir})

	err := svc.EnsureTagFree(version.New(1, 0, 0))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "tag v1.0.0 already exists")

	assert.NoError(t, svc.EnsureTagFree(version.New(2, 0, 0)))
}

func TestCreateTag_RefusesTheOtherPrefixForm(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "tag", "1.0.0")

	err := NewService(Config{Path: dir}).CreateTag("v1.0.0", "Release v1.0.0")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "tag 1.0.0 already exists for version 1.0.0")
}
