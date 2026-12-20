package git

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetReachableTags_SkipsTagsOnUnmergedBranches(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "tag", "v1.0.0")
	run(t, dir, "checkout", "-q", "-b", "gerald")
	run(t, dir, "commit", "-q", "--allow-empty", "-m", "feat: Gerald")
	run(t, dir, "tag", "v1.5.0")
	run(t, dir, "checkout", "-q", "main")
	run(t, dir, "commit", "-q", "--allow-empty", "-m", "fix: Rupert")
	run(t, dir, "tag", "v1.0.1")
	run(t, dir, "tag", "1.0.1") // same version as v1.0.1

	svc := NewService(Config{Path: dir})
	reachable, err := svc.GetReachableTags()
	require.NoError(t, err)
	var got []string
	for _, v := range reachable {
		got = append(got, v.String())
	}
	assert.Equal(t, []string{"1.0.0", "1.0.1"}, got)

	all, err := svc.GetAllTags()
	require.NoError(t, err)
	assert.Equal(t, []string{"1.0.0", "1.0.1", "1.5.0"}, versionStrings(all))
}

func TestGetReachableTags_EmptyRepositoryHasNone(t *testing.T) {
	dir := t.TempDir()
	initMain(t, dir)
	reachable, err := NewService(Config{Path: dir}).GetReachableTags()
	require.NoError(t, err)
	assert.Empty(t, reachable)
}
